// Package api .
package api

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

// MessageHandler 消息处理器
type MessageHandler struct {
	serviceManager *service.ServiceManager
}

// NewMessageHandler 创建消息处理器
func NewMessageHandler(serviceManager *service.ServiceManager) *MessageHandler {
	return &MessageHandler{serviceManager: serviceManager}
}

// MessageList 获取消息列表
// @router /v1/conversation/message/list [POST]
func (mh *MessageHandler) MessageList(ctx context.Context, c *app.RequestContext) {
	var req service.GetMessageListRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// 从URL参数获取conversation_id
	conversationID := c.Query("conversation_id")
	if conversationID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": "conversation_id is required",
		})
		return
	}

	resp, err := mh.serviceManager.MessageSvc.GetMessageList(ctx, &req, conversationID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}

// ClearConversationApi 清除上下文
// @router /v1/conversations/:conversation_id/clear [POST]
func (mh *MessageHandler) ClearConversationApi(ctx context.Context, c *app.RequestContext) {
	// 从URL参数获取conversation_id
	conversationID := c.Param("conversation_id")
	if conversationID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": "conversation_id is required",
		})
		return
	}

	resp, err := mh.serviceManager.MessageSvc.ClearContext(ctx, conversationID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}
