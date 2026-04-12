// Package service .
package service

import (
	"context"
	"fmt"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
)

// ConversationService 会话服务
type ConversationService struct {
	client *core.CozeAPIClient // Coze API客户端
}

// NewConversationService 创建会话服务实例
func NewConversationService(client *core.CozeAPIClient) *ConversationService {
	return &ConversationService{client: client}
}

// CreateConversationRequest 创建会话请求体
type CreateConversationRequest struct {
	BotID  string `json:"bot_id,omitempty"`  // 智能体ID
	UserID string `json:"user_id,omitempty"` // 用户ID
}

// CreateConversationResponse 创建会话响应体
type CreateConversationResponse struct {
	Code    int32        `json:"code"` // 响应码（官方int32）
	Message string       `json:"msg"`  // 响应信息
	Data    Conversation `json:"data"` // 会话详情
}

// Conversation 会话核心结构体
type Conversation struct {
	ID            string `json:"id"`              // 会话ID
	CreatedAt     int64  `json:"created_at"`      // 创建时间戳（毫秒）
	LastSectionID string `json:"last_section_id"` // 最后分区ID
}

// CreateConversation 创建会话
func (cs *ConversationService) CreateConversation(ctx context.Context, req *CreateConversationRequest) (*CreateConversationResponse, error) {
	var resp CreateConversationResponse

	// 发起请求
	_, err := cs.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp).
		SetAuthToken(cs.client.APIKey).
		Post(fmt.Sprintf("%s/v1/conversations/create", cs.client.BaseURL))
	if err != nil {
		return nil, fmt.Errorf("create conversation failed: %w", err)
	}

	return &resp, nil
}

// ListConversationsRequest 列出会话请求
type ListConversationsRequest struct {
	BotID       string `json:"bot_id"`                 // 智能体ID（必填）
	PageNum     int64  `json:"page_num"`               // 页码（从1开始）（可选）
	PageSize    int64  `json:"page_size"`              // 每页数量（可选）
	SortOrder   string `json:"sort_order"`             // 排序方式：ASC/DESC（可选）
	ConnectorID string `json:"connector_id,omitempty"` // 连接器ID（可选）
}

// ListConversationsResponse 列出会话响应
type ListConversationsResponse struct {
	Code    int32                `json:"code"`    // 响应码（0表示呼叫成功，其他值表示呼叫失）
	Message string               `json:"message"` // 响应信息
	Data    ListConversationData `json:"data"`    // 会话列表数据
}

// ListConversationData 列出会话数据结构体
type ListConversationData struct {
	HasMore       bool               `json:"has_more"`      // 是否有更多数据
	Conversations []ConversationData `json:"conversations"` // 会话列表
}

// ConversationData 会话数据结构体
type ConversationData struct {
	ID            string `json:"id"`              // 会话的唯一标识
	CreatedAt     int64  `json:"created_at"`      // 会话创建的时间。格式为10位的Unixtime时间戳，单位为秒
	LastSectionID string `json:"last_section_id"` // 会话中最新的一个上下文片段ID
}

// ListConversations 列出会话
func (cs *ConversationService) ListConversations(ctx context.Context, req *ListConversationsRequest) (*ListConversationsResponse, error) {
	var resp ListConversationsResponse

	// // 校验必填参数
	// if req.BotID == "" {
	// 	return nil, fmt.Errorf("bot_id is required")
	// }

	// 构建查询参数
	queryParams := map[string]string{
		"bot_id": req.BotID, // 必填字段
	}

	// 处理可选的分页参数（设置默认值 + 仅非默认/非0时传递）
	if req.PageNum > 0 {
		queryParams["page_num"] = fmt.Sprintf("%d", req.PageNum)
	}
	if req.PageSize > 0 {
		queryParams["page_size"] = fmt.Sprintf("%d", req.PageSize)
	}
	if req.SortOrder != "" {
		queryParams["sort_order"] = req.SortOrder
	}
	if req.ConnectorID != "" {
		queryParams["connector_id"] = req.ConnectorID
	}

	// 发起API请求
	_, err := cs.client.Client.R().
		SetContext(ctx).
		SetQueryParams(queryParams).
		SetResult(&resp).
		SetAuthToken(cs.client.APIKey).
		Get(fmt.Sprintf("%s/v1/conversations", cs.client.BaseURL))
	if err != nil {
		return nil, fmt.Errorf("list conversations failed: %w", err)
	}

	return &resp, nil
}
