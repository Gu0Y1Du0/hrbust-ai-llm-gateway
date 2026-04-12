// Package service 智能体运行服务封装
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
)

// AgentRunService 智能体运行服务
type AgentRunService struct {
	client *core.CozeAPIClient // Coze API客户端依赖
}

// NewAgentRunService 创建智能体运行服务实例
func NewAgentRunService(client *core.CozeAPIClient) *AgentRunService {
	return &AgentRunService{client: client}
}

// ChatRequest 调用CozeChatAPI v3请求
type ChatRequest struct {
	BotID              string                 `json:"bot_id"`                        // 智能体ID（必填）
	UserID             string                 `json:"user_id"`                       // 用户唯一标识（必填）
	AdditionalMessages []EnterMessage         `json:"additional_messages,omitempty"` // 聊天输入信息，仅支持role=user的记录（可选）
	Stream             bool                   `json:"stream,omitempty"`              // 是否启用流式返回，目前仅支持true（可选）
	ShortcutCommand    *ShortcutCommandDetail `json:"shortcut_command,omitempty"`    // 快捷指令信息（可选）
	AutoSaveHistory    bool                   `json:"auto_save_history,omitempty"`   // 是否自动保存对话历史（可选）
}

// EnterMessage 对话消息结构体
// 对应EnterMessage Object规范
type EnterMessage struct {
	Role        string `json:"role"`                   // 发送者角色：user/assistant（必填）
	Type        string `json:"type,omitempty"`         // 消息类型，默认question（可选）
	Content     string `json:"content,omitempty"`      // 消息内容（可选，非空时需指定ContentType）
	ContentType string `json:"content_type,omitempty"` // 内容类型：text/object_string（可选）
}

// ObjectString 多模态消息内容结构体
// 对应object_string object规范
type ObjectString struct {
	Type    string `json:"type"`               // 内容类型：text/file/image/audio（必填）
	Text    string `json:"text,omitempty"`     // 文本内容（type=text时必填）
	FileURL string `json:"file_url,omitempty"` // 文件/图片/音频在线地址（type为file/image/audio时，与FileID二选一）
	FileID  string `json:"file_id,omitempty"`  // 文件ID（type为file/image/audio时，与FileURL二选一）
}

// ShortcutCommandDetail 快捷指令详情结构体
// 对应ShortcutCommandDetail Object规范
type ShortcutCommandDetail struct {
	CommandID  string            `json:"command_id"`           // 快捷指令ID（必填，需为智能体已绑定的指令）
	Parameters map[string]string `json:"parameters,omitempty"` // 指令参数，值为ObjectString数组序列化的JSON字符串（可选）
}

// StreamChatResponse 流式响应的单条SSE消息
type StreamChatResponse struct {
	Event string          `json:"event"` // 流响应事件类型
	Data  json.RawMessage `json:"data"`  // 消息内容，根据Event类型对应不同结构体：ChatObject/MessageObject/ErrorObject
}

// ChatObject 对话级事件数据结构体
// Chat Object规范（event为conversation.chat.*时的data字段）
type ChatObject struct {
	ID             string                 `json:"id"`              // Chat ID
	ConversationID string                 `json:"conversation_id"` // 会话ID
	BotID          string                 `json:"bot_id"`          // 智能体ID
	CreatedAt      int64                  `json:"created_at"`      // 创建时间（10位Unix时间戳，秒）
	CompletedAt    int64                  `json:"completed_at"`    // 完成时间（10位Unix时间戳，秒）
	LastError      ChatError              `json:"last_error"`      // 最后一次错误信息
	MetaData       map[string]interface{} `json:"meta_data"`       // 附加信息
	Status         string                 `json:"status"`          // 对话状态：created/in_progress/completed/failed
	Usage          TokenUsage             `json:"usage"`           // 令牌使用统计
}

// MessageObject 消息级事件数据结构体
// Message Object规范（event为conversation.message.*时的data字段）
type MessageObject struct {
	ID               string                 `json:"id"`                          // 消息唯一标识
	ConversationID   string                 `json:"conversation_id"`             // 会话ID
	BotID            string                 `json:"bot_id,omitempty"`            // 智能体ID（仅对话产生的消息返回）
	ChatID           string                 `json:"chat_id,omitempty"`           // Chat ID（仅对话产生的消息返回）
	MetaData         map[string]interface{} `json:"meta_data,omitempty"`         // 附加信息
	Role             string                 `json:"role"`                        // 角色：user/assistant
	Content          string                 `json:"content"`                     // 消息内容
	ContentType      string                 `json:"content_type"`                // 内容类型：text/object_string/card/audio
	CreatedAt        int64                  `json:"created_at,omitempty"`        // 创建时间（10位Unix时间戳，秒）
	UpdatedAt        int64                  `json:"updated_at,omitempty"`        // 更新时间（10位Unix时间戳，秒）
	Type             string                 `json:"type"`                        // 消息类型：question/answer/function_call/tool_response/follow_up/verbose
	SectionID        string                 `json:"section_id,omitempty"`        // 上下文片段ID
	ReasoningContent string                 `json:"reasoning_content,omitempty"` // DeepSeek-R1模型思维链
}

// ChatError 错误信息
type ChatError struct {
	Code    int    `json:"code"` // 错误码
	Message string `json:"msg"`  // 错误描述
}

// TokenUsage token使用统计
type TokenUsage struct {
	TokenCount   int `json:"token_count"`  // 总令牌数
	OutputTokens int `json:"output_count"` // 输出token数
	InputTokens  int `json:"input_count"`  // 输入token数
}

// StreamChatError 流式错误响应
// 对应event=error时的data字段
type StreamChatError struct {
	Code    int    `json:"code"`    // 错误码
	Message string `json:"message"` // 错误描述
}

// ChatStream 调用CozeChatAPI v3（流式响应）
// 实现"发起对话"接口的流式调用逻辑
// 参数:
//
//	ctx - 上下文
//	req - 聊天请求参数
//	conversationID - 会话ID（可选）
//
// 返回:
//
//	流式响应的ReadCloser（需调用方关闭）
//	错误信息（非nil表示调用失败）
func (ars *AgentRunService) ChatStream(ctx context.Context, req *ChatRequest, conversationID string) (io.ReadCloser, error) {
	ars.client.Client.SetTimeout(0)
	// 构建请求
	request := ars.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetAuthToken(ars.client.APIKey).
		// SetHeader("Accept", "text/event-stream"). // 强制SSE流式响应
		SetDoNotParseResponse(true) // 不解析响应，直接返回原始流

	// 添加可选的会话ID查询参数
	if conversationID != "" {
		request.SetQueryParam("conversation_id", conversationID)
	}

	// 发送POST请求
	resp, err := request.Post(ars.client.BaseURL + "/v3/chat")
	if err != nil {
		return nil, fmt.Errorf("stream chat request failed: %w", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode() >= 400 {
		body, _ := io.ReadAll(resp.RawBody())
		_ = resp.RawBody().Close()
		return nil, fmt.Errorf("stream chat request failed: status=%d, body=%s", resp.StatusCode(), string(body))
	}

	return resp.RawBody(), nil
}

// CancelChatApiRequest 取消ChatApi请求体
type CancelChatApiRequest struct {
	ChatID         string `json:"chat_id"`
	ConversationID string `json:"conversation_id"`
	Base           *Base  `json:"Base,omitempty"`
}

type LastError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type InterruptFunction struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

type InterruptRequireInfo struct {
	Infos []string `json:"infos,omitempty"`
}

type InterruptPlugin struct {
	ID          string                `json:"id,"`
	Type        string                `json:"type,omitempty"`
	Function    *InterruptFunction    `json:"function,omitempty"`
	RequireInfo *InterruptRequireInfo `json:"require_info,omitempty"`
}

type SubmitToolOutputs struct {
	ToolCalls []InterruptPlugin `json:"tool_calls,omitempty"`
}

type RequiredAction struct {
	Type              string             `json:"type"`
	SubmitToolOutputs *SubmitToolOutputs `json:"submit_tool_outputs,omitempty"`
}

type PromptUsage struct {
	CachedTokens int `json:"catched_tokens,omitempty"`
}

type CompletionUsage struct {
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
}

type Usage struct {
	TokenCount          int              `json:"token_count,omitempty"`
	OutputCount         int              `json:"output_count,omitempty"`
	InputCount          int              `json:"input_count,omitempty"`
	InputTokensDetails  *PromptUsage     `json:"input_tokens_details,omitempty"`
	OutputTokensDetails *CompletionUsage `json:"output_tokens_details,omitempty"`
}

type ChatV3ChatDetail struct {
	ID             string            `json:"ID"`
	ConversationID string            `json:"conversation_id"`
	BotID          string            `json:"bot_id"`
	CreatedAt      int               `json:"created_at,omitempty"`
	CompletedAt    int64             `json:"completed_at,omitempty"`
	FailedAt       int64             `json:"failed_at,omitempty"`
	MetaData       map[string]string `json:"meta_data"`
	LastError      *LastError        `json:"last_error,omitempty"`
	Status         string            `json:"status"`
	Usage          *Usage            `json:"Usage,omitempty"`
	RequiredAction *RequiredAction   `json:"required_action,omitempty"`
	SectionID      string            `json:"SectionID,omitempty"`
}

type CancelChatApiResponse struct {
	Data     *ChatV3ChatDetail `json:"data,omitempty"`
	BaseResp *BaseResp         `json:"BaseResp,omitempty"`
}

// CancelChatApi 取消聊天
func (ars *AgentRunService) CancelChatApi(ctx context.Context, req *CancelChatApiRequest) (*CancelChatApiResponse, error) {
	var resp CancelChatApiResponse

	_, err := ars.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ars.client.APIKey).
		SetBody(req).
		SetResult(resp).
		Post(ars.client.BaseURL + "/v3/chat/cancel")
	if err != nil {
		return nil, fmt.Errorf("cancel Chat failed: %w", err)
	}

	return &resp, nil
}
