// Package api .
package api

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/hertz/pkg/protocol/sse"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

// AgentHandler 智能体处理器
type AgentHandler struct {
	serviceManager *service.ServiceManager
}

// NewAgentHandler 创建智能体处理器
func NewAgentHandler(serviceManager *service.ServiceManager) *AgentHandler {
	return &AgentHandler{serviceManager: serviceManager}
}

// ChatV3 ChatV3接口
// @router /v3/chat [POST]
func (ah *AgentHandler) ChatV3(ctx context.Context, c *app.RequestContext) {
	// 绑定请求参数
	var req service.ChatRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// 调用服务层获取流
	stream, err := ah.serviceManager.AgentRunSvc.ChatStream(ctx, &req, c.Query("conversation_id"))
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("failed to invoke agent service: %v", err),
		})
		return
	}
	defer stream.Close()

	c.SetStatusCode(http.StatusOK)
	c.Response.Header.Set("X-Accel-Buffering", "no")

	// 创建scanner读取stream数据
	scanner := bufio.NewScanner(stream)
	// 初始化Hertz SSE写端
	w := sse.NewWriter(c)
	defer log.Printf("[INFO]SSE event completed")
	defer w.Close()

	// 设置SSE event
	event := sse.NewEvent()
	for scanner.Scan() {
		// 客户端退出
		if ctx.Err() != nil {
			log.Println("[INFO]Recieving client disconnected")
			return
		}
		line := strings.TrimSpace(scanner.Text())

		// 空行，事件结束，发送事件
		if line == "" {
			if event.Type != "" || event.Data != nil {
				_ = w.Write(event)
				// 重置event
				event.Reset()
			}
			continue
		}

		// Event & Data
		if strings.HasPrefix(line, "event:") {
			event.Type = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			dataStr := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			event.Data = []byte(dataStr)
		}
	}
}

// CancelChatApi 取消聊天
// @router v3/chat/cancel [POST]
func (ah *AgentHandler) CancelChatApi(ctx context.Context, c *app.RequestContext) {
	// 取消请求
	var req service.CancelChatApiRequest

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	resp, err := ah.serviceManager.AgentRunSvc.CancelChatApi(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}
