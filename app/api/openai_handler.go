// Package api OpenAI兼容API处理器
package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/hertz/pkg/protocol/sse"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

// OpenAIHandler OpenAI兼容处理器
type OpenAIHandler struct {
	openAIService *service.OpenAIService
	converter     *service.CozeEventConverter
	modelName     string
}

// NewOpenAIHandler 创建OpenAI处理器
func NewOpenAIHandler(openAIService *service.OpenAIService) *OpenAIHandler {
	return &OpenAIHandler{
		openAIService: openAIService,
		converter:     service.NewCozeEventConverter(),
	}
}

// SetModel 设置模型名称
func (oh *OpenAIHandler) SetModel(model string) {
	oh.modelName = model
	oh.converter.SetModel(model)
}

// ChatCompletions OpenAI兼容聊天补全接口
// @router /v1/chat/completions [POST]
func (oh *OpenAIHandler) ChatCompletions(ctx context.Context, c *app.RequestContext) {
	// 绑定请求参数
	var req service.OpenAIChatRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// 验证model参数
	if req.Model == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": "model is required",
		})
		return
	}

	// 设置模型名称，用于响应
	oh.SetModel(req.Model)

	// 获取流式响应
	stream, err := oh.openAIService.ChatCompletions(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("failed to invoke chat service: %v", err),
		})
		return
	}
	defer stream.Close()

	// 非流式响应模式
	if !req.Stream {
		oh.handleNonStreamingChat(ctx, c, stream)
		return
	}

	// 流式响应模式
	oh.handleStreamingChat(ctx, c, stream)
}

// handleNonStreamingChat 处理非流式响应
func (oh *OpenAIHandler) handleNonStreamingChat(ctx context.Context, c *app.RequestContext, stream io.ReadCloser) {
	body, err := io.ReadAll(stream)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("failed to read stream: %v", err),
		})
		return
	}

	// 解析Coze SSE事件，收集所有content
	var fullContent strings.Builder
	var chatID string
	var createdAt int64 = time.Now().Unix()

	scanner := bufio.NewScanner(strings.NewReader(string(body)))
	currentEvent := ""
	currentData := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			if currentEvent == "conversation.message.delta" && currentData != "" {
				openAIData, _, _ := oh.converter.ConvertEvent(currentEvent, currentData)
				if openAIData != "" {
					var chunkResp service.OpenAIChatResponse
					if err := json.Unmarshal([]byte(openAIData), &chunkResp); err == nil {
						if len(chunkResp.Choices) > 0 && chunkResp.Choices[0].Delta != nil {
							fullContent.WriteString(chunkResp.Choices[0].Delta.Content)
						}
						if chatID == "" && chunkResp.ID != "" {
							chatID = chunkResp.ID
						}
					}
				}
			}
			currentEvent = ""
			currentData = ""
			continue
		}

		if strings.HasPrefix(line, "event:") {
			currentEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			currentData = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		}
	}

	// 构建非流式响应
	response := service.OpenAIChatResponse{
		ID:      chatID,
		Object:  "chat.completion",
		Created: createdAt,
		Model:   oh.modelName,
		Choices: []service.OpenAIChoice{
			{
				Index: 0,
				Message: &service.OpenAIMessage{
					Role:    "assistant",
					Content: json.RawMessage(fmt.Sprintf(`"%s"`, fullContent.String())),
				},
				FinishReason: "stop",
			},
		},
	}

	c.JSON(http.StatusOK, response)
}

// handleStreamingChat 处理流式响应
func (oh *OpenAIHandler) handleStreamingChat(ctx context.Context, c *app.RequestContext, stream io.ReadCloser) {
	c.SetStatusCode(http.StatusOK)
	c.Response.Header.Set("Content-Type", "text/event-stream")
	c.Response.Header.Set("Cache-Control", "no-cache")
	c.Response.Header.Set("Connection", "keep-alive")
	c.Response.Header.Set("X-Accel-Buffering", "no")

	// 创建scanner读取Coze SSE流
	scanner := bufio.NewScanner(stream)
	w := sse.NewWriter(c)
	defer log.Printf("[INFO] OpenAI SSE event completed")
	defer w.Close()

	currentEvent := ""
	currentData := ""

	// 状态跟踪
	hasSeenFirstDelta := false       // 是否已发送首个content chunk
	pendingFinishReason := false     // 是否有待发送的finish_reason
	pendingChatID := ""              // 待使用的chat_id
	pendingCreatedAt := int64(0)     // 待使用的created_at

	for scanner.Scan() {
		// 客户端断开
		if ctx.Err() != nil {
			log.Println("[INFO] OpenAI client disconnected")
			return
		}

		line := strings.TrimSpace(scanner.Text())

		// 空行，处理事件
		if line == "" {
			if currentEvent == "conversation.message.completed" && currentData != "" {
				// 缓存 message.completed，不立即发送
				var msgObj service.MessageObject
				if err := json.Unmarshal([]byte(currentData), &msgObj); err == nil {
					pendingChatID = msgObj.ChatID
					pendingCreatedAt = msgObj.CreatedAt
					pendingFinishReason = true
				}
			} else if currentEvent == "conversation.message.delta" && currentData != "" {
				var msgObj service.MessageObject
				if err := json.Unmarshal([]byte(currentData), &msgObj); err == nil && msgObj.Content != "" {
					event := sse.NewEvent()
					event.Type = "chat.completion.chunk"

					var resp service.OpenAIChatResponse
					if !hasSeenFirstDelta {
						// 首个content chunk，必须包含role
						hasSeenFirstDelta = true
						resp = service.OpenAIChatResponse{
							ID:      fmt.Sprintf("chatcmpl-%s", msgObj.ChatID),
							Object:  "chat.completion.chunk",
							Created: msgObj.CreatedAt,
							Model:   oh.modelName,
							Choices: []service.OpenAIChoice{
								{
									Index: 0,
									Delta: &service.OpenAIDelta{
										Role:    "assistant",
										Content: msgObj.Content,
									},
								},
							},
						}
					} else {
						// 后续content chunk
						resp = service.OpenAIChatResponse{
							ID:      fmt.Sprintf("chatcmpl-%s", msgObj.ChatID),
							Object:  "chat.completion.chunk",
							Created: msgObj.CreatedAt,
							Model:   oh.modelName,
							Choices: []service.OpenAIChoice{
								{
									Index: 0,
									Delta: &service.OpenAIDelta{
										Content: msgObj.Content,
									},
								},
							},
						}
					}

					data, _ := json.Marshal(resp)
					event.Data = data
					_ = w.Write(event)
				}
			} else if currentEvent == "error" && currentData != "" {
				var errObj service.StreamChatError
				if err := json.Unmarshal([]byte(currentData), &errObj); err == nil {
					event := sse.NewEvent()
					event.Type = "error"
					errData, _ := json.Marshal(map[string]interface{}{
						"error": map[string]string{
							"message": errObj.Message,
							"code":    fmt.Sprintf("%d", errObj.Code),
							"type":    "api_error",
						},
					})
					event.Data = errData
					_ = w.Write(event)
				}
			} else if currentEvent == "conversation.chat.completed" {
				// 对话完成，发送最终的finish_reason
				if pendingFinishReason && pendingChatID != "" {
					event := sse.NewEvent()
					event.Type = "chat.completion.chunk"
					resp := service.OpenAIChatResponse{
						ID:      fmt.Sprintf("chatcmpl-%s", pendingChatID),
						Object:  "chat.completion.chunk",
						Created: pendingCreatedAt,
						Model:   oh.modelName,
						Choices: []service.OpenAIChoice{
							{
								Index:        0,
								Delta:        &service.OpenAIDelta{},
								FinishReason: "stop",
							},
						},
					}
					data, _ := json.Marshal(resp)
					event.Data = data
					_ = w.Write(event)
				}
				return
			}

			currentEvent = ""
			currentData = ""
			continue
		}

		// 解析SSE事件
		if strings.HasPrefix(line, "event:") {
			currentEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			currentData = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		}
	}
}