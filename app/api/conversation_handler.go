// Package api .
package api

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

// ConversationHandler 会话处理器
type ConversationHandler struct {
	serviceManager *service.ServiceManager
}

// NewConversationHandler 创建会话处理器
func NewConversationHandler(serviceManager *service.ServiceManager) *ConversationHandler {
	return &ConversationHandler{serviceManager: serviceManager}
}

// CreateConversation 创建会话
// @router /api/conversation/create [POST]
func (ch *ConversationHandler) CreateConversation(ctx context.Context, c *app.RequestContext) {
	var req service.CreateConversationRequest

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	resp, err := ch.serviceManager.ConversationSvc.CreateConversation(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}

// ListConversations 列出会话
// @router /v1/conversations [GET]
func (ch *ConversationHandler) ListConversations(ctx context.Context, c *app.RequestContext) {
	// pageNum, _ := strconv.ParseInt(string(c.QueryArgs().Peek("page_num")), 10, 64)
	// // if err != nil || pageNum <= 0 {
	// // 	pageNum = 1 // 默认第一页
	// // }
	// pageSize, _ := strconv.ParseInt(string(c.QueryArgs().Peek("page_size")), 10, 64)
	// // if err != nil || pageSize <= 0 {
	// // 	pageSize = 10 // 默认每页10条
	// // }
	// // if pageSize > 50 {
	// // 	pageSize = 50 // 官方限制最大50条
	// // }
	// botID := string(c.QueryArgs().Peek("bot_id"))
	// sortOrder := string(c.QueryArgs().Peek("sort_order"))
	// // if sortOrder == "" {
	// // 	sortOrder = "DESC" // 官方默认按创建时间倒序
	// // }
	//
	// connectorID := string(c.QueryArgs().Peek("connector_id"))
	//
	// req := &service.ListConversationsRequest{
	// 	PageNum:     pageNum,
	// 	PageSize:    pageSize,
	// 	SortOrder:   sortOrder,
	// 	BotID:       botID,
	// 	ConnectorID: connectorID,
	// }

	var req service.ListConversationsRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	resp, err := ch.serviceManager.ConversationSvc.ListConversations(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}
