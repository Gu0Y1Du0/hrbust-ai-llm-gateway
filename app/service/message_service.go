// Package service .
package service

import (
	"context"
	"fmt"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
)

// MessageService 消息服务
type MessageService struct {
	client *core.CozeAPIClient
}

// NewMessageService 创建消息服务
func NewMessageService(client *core.CozeAPIClient) *MessageService {
	return &MessageService{client: client}
}

// GetMessageListRequest 获取消息列表请求
// 对应接口中需要传递的所有参数，均为可选字段
type GetMessageListRequest struct {
	// order: 消息列表排序方式（可选）
	// 可选值：
	//   desc （默认）按创建时间降序排列，最新消息优先
	//   asc  按创建时间升序排列，最早消息优先
	Order string `json:"order,omitempty"`

	// chat_id: 聊天ID（可选）
	// 用于筛选指定Chat ID下的消息列表，对应Chat事件API响应中的data.id字段
	ChatID string `json:"chat_id,omitempty"`

	// before_id: 指定位置之前的消息ID（可选）
	// 用于查看该ID之前的消息，默认值为0（无特定位置）
	// 翻页时需传入返回结果中的first_id
	BeforeID string `json:"before_id,omitempty"`

	// after_id: 指定位置之后的消息ID（可选）
	// 用于查看该ID之后的消息，默认值为0（无特定位置）
	// 倒推分页时需传入返回结果中的last_id
	AfterID string `json:"after_id,omitempty"`

	// limit: 单次查询返回的数据量（可选）
	// 默认值为50，取值范围：1 ~ 50
	Limit int64 `json:"limit,omitempty"`
}

// GetMessageListResponse 获取聊天消息列表的接口响应结构体
type GetMessageListResponse struct {
	// Data: 消息详情列表，OpenMessageApi 结构体数组
	Data []OpenMessageApi `json:"data"`

	// HasMore: 是否还有更多消息未返回
	//    true - 还有更多消息，可继续分页查询
	//    false - 所有消息已返回
	HasMore bool `json:"has_more"`

	// FirstID: 返回消息列表中第一条消息的ID，用于before_id分页
	FirstID string `json:"first_id"`

	// LastID: 返回消息列表中最后一条消息的ID，用于after_id分页
	LastID string `json:"last_id"`

	// Code: 接口状态码
	//    0 - 调用成功
	//    非0 - 调用失败，具体原因参考Msg字段
	Code int64 `json:"code"`

	// Msg: 接口调用结果描述
	// 成功时返回"Success"，失败时返回具体错误信息
	Msg string `json:"msg"`
}

// OpenMessageApi 单条消息的详细信息结构体
type OpenMessageApi struct {
	// ID: 消息唯一标识符
	ID string `json:"id"`

	// ConversationID: 消息所属的对话ID
	ConversationID string `json:"conversation_id"`

	// BotID: 返回该消息的代理ID（仅聊天生成的消息返回该字段）
	BotID string `json:"bot_id,omitempty"`

	// ChatID: 聊天ID（仅聊天生成的消息返回该字段）
	// 不同聊天会生成新的ChatID，同一用户不同次聊天的ChatID不同
	ChatID string `json:"chat_id,omitempty"`

	// MetaData: 创建消息时的额外数据，查询时会原样返回
	MetaData map[string]interface{} `json:"meta_data"`

	// Role: 发送消息的实体角色
	// 可选值：user（用户）、assistant（机器人）
	Role string `json:"role"`

	// Content: 消息内容
	// 支持纯文本、多模态（文本+图片/文件）、卡片等类型
	Content string `json:"content"`

	// ContentType: 消息内容类型
	// 可选值：text（文本）、object_string（多模态）、card（卡片，仅响应返回）
	ContentType string `json:"content_type"`

	// CreatedAt: 消息创建时间，10位Unix时间戳（单位：秒）
	CreatedAt int64 `json:"created_at"`

	// UpdatedAt: 消息更新时间，10位Unix时间戳（单位：秒）
	UpdatedAt int64 `json:"updated_at"`

	// Type: 消息类型
	// 可选值：question（用户输入）、answer（机器人回复）、function_call（函数调用中间结果）、
	// tool_response（工具调用结果）、follow_up（推荐问题回复）、verbose（多答案场景冗长包）
	Type string `json:"type,omitempty"`

	// SectionID: 上下文片段ID，每次清除上下文会生成新值
	SectionID string `json:"section_id,omitempty"`

	// ReasoningContent: DeepSeek-R1模型的思维链（CoT）内容
	// 仅使用DeepSeek-R1模型时返回该字段
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

// GetMessageList 获取消息列表
func (ms *MessageService) GetMessageList(ctx context.Context, req *GetMessageListRequest, QueryParams ...string) (*GetMessageListResponse, error) {
	var resp GetMessageListResponse

	_, err := ms.client.Client.R().
		SetContext(ctx).
		SetQueryParams(map[string]string{
			"conversation_id": QueryParams[0],
		}).
		SetBody(req).
		SetResult(&resp).
		SetAuthToken(ms.client.APIKey).
		Post(fmt.Sprintf("%s/v1/conversation/message/list", ms.client.BaseURL))
	if err != nil {
		return nil, fmt.Errorf("failed to get message list: %w", err)
	}

	return &resp, nil
}

// ClearContextResponse 清除上下文接口的响应结构体
// 该接口返回新创建的上下文段落（Section）信息
type ClearContextResponse struct {
	// Code: 接口状态码
	//    0 - 调用成功
	//    非0 - 调用失败，具体错误原因在Msg字段
	Code int64 `json:"code"`

	// Msg: 接口调用结果描述
	// 成功时返回"Success"，失败时返回具体的错误信息/失败原因
	Msg string `json:"msg"`

	// Data: 上下文段落（Section）的详细信息
	Data Section `json:"data"`
}

// Section 上下文段落结构体
// 表示一个独立的上下文段落，用于区分不同聊天阶段/话题，清除上下文时会生成新的Section
type Section struct {
	// ID: 上下文段落ID（会话ID）
	// 清除上下文后新创建的上下文段落唯一标识符，每个ID对应一批独立的上下文消息
	ID string `json:"id"`

	// ConversationID: 对话ID
	// 所属对话的唯一标识符，一个对话下可包含多个上下文段落（Section）
	ConversationID string `json:"conversation_id"`
}

// ClearContext 清除上下文
func (ms *MessageService) ClearContext(ctx context.Context, conversationID string) (*ClearContextResponse, error) {
	if conversationID == "" {
		return nil, fmt.Errorf("conversation_id cannot be empty")
	}

	var resp ClearContextResponse

	_, err := ms.client.Client.R().
		SetContext(ctx).
		SetResult(&resp).
		SetAuthToken(ms.client.APIKey).
		Post(ms.client.BaseURL + "/v1/conversations/" + conversationID + "/clear")
	if err != nil {
		return nil, fmt.Errorf("failed to clear context: %w", err)
	}

	// 校验业务状态码
	if resp.Code != 0 {
		return nil, fmt.Errorf("clear context failed, code: %d, msg: %s", resp.Code, resp.Msg)
	}

	return &resp, nil
}
