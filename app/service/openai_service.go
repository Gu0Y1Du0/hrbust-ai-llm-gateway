// Package service OpenAI兼容服务封装
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
)

// OpenAIChatRequest OpenAI兼容聊天请求
type OpenAIChatRequest struct {
	Model    string        `json:"model"`
	Messages []OpenAIMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	User     string        `json:"user,omitempty"`
}

// OpenAIMessage OpenAI消息格式
type OpenAIMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
	Name    string          `json:"name,omitempty"`
}

// OpenAIChatResponse OpenAI聊天响应
type OpenAIChatResponse struct {
	ID      string               `json:"id"`
	Object  string               `json:"object"`
	Created int64                `json:"created"`
	Model   string               `json:"model"`
	Choices []OpenAIChoice       `json:"choices"`
	Usage   *OpenAIUsage         `json:"usage,omitempty"`
}

// OpenAIChoice 选择
type OpenAIChoice struct {
	Index        int              `json:"index"`
	Message      *OpenAIMessage   `json:"message,omitempty"`
	Delta        *OpenAIDelta     `json:"delta,omitempty"`
	FinishReason string           `json:"finish_reason,omitempty"`
}

// OpenAIDelta 流式增量
type OpenAIDelta struct {
	Content string `json:"content,omitempty"`
	Role    string `json:"role,omitempty"`
}

// OpenAIUsage 使用量
type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens       int `json:"total_tokens"`
}

// OpenAIService OpenAI兼容服务
type OpenAIService struct {
	client *core.CozeAPIClient
}

// NewOpenAIService 创建OpenAI服务实例
func NewOpenAIService(client *core.CozeAPIClient) *OpenAIService {
	return &OpenAIService{client: client}
}

// ChatCompletions 聊天补全（OpenAI兼容）
func (os *OpenAIService) ChatCompletions(ctx context.Context, req *OpenAIChatRequest) (io.ReadCloser, error) {
	// 转换OpenAI请求为Coze请求
	cozeReq := os.convertToCozeRequest(req)

	// 调用Coze流式接口
	cozeClient := NewAgentRunService(os.client)
	return cozeClient.ChatStream(ctx, cozeReq, "")
}

// convertToCozeRequest 将OpenAI格式转换为Coze格式
func (os *OpenAIService) convertToCozeRequest(req *OpenAIChatRequest) *ChatRequest {
	// 提取system消息，并将其他消息转换
	var systemContent string
	messages := make([]EnterMessage, 0, len(req.Messages))

	for _, msg := range req.Messages {
		contentType := "text"
		var content string

		// 处理content可能是字符串或数组格式
		rawContent := string(msg.Content)
		rawContent = strings.TrimSpace(rawContent)

		if strings.HasPrefix(rawContent, "[") {
			// 数组格式: [{"type":"text","text":"..."}]
			var contentArray []map[string]interface{}
			if err := json.Unmarshal(msg.Content, &contentArray); err == nil {
				var sb strings.Builder
				for _, item := range contentArray {
					if itemType, ok := item["type"].(string); ok && itemType == "text" {
						if itemText, ok := item["text"].(string); ok {
							sb.WriteString(itemText)
						}
					}
				}
				content = sb.String()
			}
		} else if strings.HasPrefix(rawContent, "\"") {
			// 字符串格式: "你好" -> 提取引号内的内容
			var strContent string
			if err := json.Unmarshal(msg.Content, &strContent); err == nil {
				content = strContent
			}
		} else {
			// 已经是纯字符串
			content = rawContent
		}

		// Coze的additional_messages只支持user和assistant
		// 将system消息的内容合并到第一个user消息中
		if msg.Role == "system" {
			systemContent = content
			continue
		}

		messages = append(messages, EnterMessage{
			Role:        msg.Role,
			Content:     content,
			ContentType: contentType,
		})
	}

	// 如果有system内容且存在user消息，将system内容合并到第一个user消息
	if systemContent != "" && len(messages) > 0 && messages[0].Role == "user" {
		messages[0].Content = systemContent + "\n\n" + messages[0].Content
	}

	// user字段作为user_id
	userID := req.User
	if userID == "" {
		userID = "openai-user"
	}

	return &ChatRequest{
		BotID:              req.Model,
		UserID:             userID,
		AdditionalMessages: messages,
		Stream:             req.Stream,
		AutoSaveHistory:    true,
	}
}

// CozeEventToOpenAI 将Coze SSE事件转换为OpenAI格式
type CozeEventConverter struct {
	modelName string
}

func NewCozeEventConverter() *CozeEventConverter {
	return &CozeEventConverter{}
}

// SetModel 设置模型名称
func (c *CozeEventConverter) SetModel(model string) {
	c.modelName = model
}

// ConvertEvent 转换Coze事件为OpenAI SSE格式
func (c *CozeEventConverter) ConvertEvent(cozeEvent, cozeData string) (openAIData string, isDone bool, err error) {
	switch cozeEvent {
	case "conversation.message.delta":
		// Coze消息增量 -> OpenAI delta
		var msgObj MessageObject
		if err := json.Unmarshal([]byte(cozeData), &msgObj); err != nil {
			return "", false, fmt.Errorf("failed to parse Coze message: %w", err)
		}

		// 如果内容为空，跳过
		if msgObj.Content == "" {
			return "", false, nil
		}

		resp := OpenAIChatResponse{
			ID:      fmt.Sprintf("chatcmpl-%s", msgObj.ChatID),
			Object:  "chat.completion.chunk",
			Created: msgObj.CreatedAt,
			Model:   c.modelName,
			Choices: []OpenAIChoice{
				{
					Index: 0,
					Delta: &OpenAIDelta{
						Content: msgObj.Content,
					},
				},
			},
		}
		data, _ := json.Marshal(resp)
		return string(data), false, nil

	case "conversation.message.completed":
		// 消息完成事件 - 发送带有finish_reason的最终chunk
		var msgObj MessageObject
		if err := json.Unmarshal([]byte(cozeData), &msgObj); err != nil {
			return "", false, fmt.Errorf("failed to parse message completed: %w", err)
		}

		resp := OpenAIChatResponse{
			ID:      fmt.Sprintf("chatcmpl-%s", msgObj.ChatID),
			Object:  "chat.completion.chunk",
			Created: msgObj.CreatedAt,
			Model:   c.modelName,
			Choices: []OpenAIChoice{
				{
					Index: 0,
					Delta:  &OpenAIDelta{},
					FinishReason: "stop",
				},
			},
		}
		data, _ := json.Marshal(resp)
		return string(data), false, nil

	case "conversation.chat.completed":
		// 对话完成，发送DONE
		return "[DONE]", true, nil

	case "error":
		// 错误事件 - 转换为OpenAI格式
		var errObj StreamChatError
		if err := json.Unmarshal([]byte(cozeData), &errObj); err != nil {
			return "", true, nil // 无法解析，直接终止流
		}
		errData, _ := json.Marshal(map[string]interface{}{
			"error": map[string]string{
				"message": errObj.Message,
				"code":    fmt.Sprintf("%d", errObj.Code),
				"type":    "api_error",
			},
		})
		return string(errData), true, nil

	default:
		// 其他事件类型透传或忽略
		return "", false, nil
	}
}