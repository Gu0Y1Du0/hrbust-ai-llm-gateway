package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
)

// WorkflowService 工作流服务
type WorkflowService struct {
	client *core.CozeAPIClient
}

func NewWorkflowService(client *core.CozeAPIClient) *WorkflowService {
	return &WorkflowService{client: client}
}

// ChatflowRequest 聊天流请求
type ChatflowRequest struct {
	// WorkflowID: 待执行的工作流ID（必填）
	// 需使用已发布的工作流ID，可从工作流构建页面URL的workflow_id参数获取
	WorkflowID string `json:"workflow_id"`

	// AdditionalMessages: 用户提问和聊天历史消息数组（必填）
	// 数组长度限制为50条，最多传递50条消息
	AdditionalMessages []AdditionalMessage `json:"additional_messages"`

	// Parameters: 聊天流输入参数中的自定义参数（必填）
	// 可传递自定义参数及对应值；注意USER_INPUT需在additional_messages中传递，此处设置不生效
	Parameters map[string]interface{} `json:"parameters"`

	// AppID: 关联的Coze应用ID（可选）
	// 调用聊天流时需指定app_id或bot_id其一；可从应用开发页面URL的project-ide参数获取
	AppID string `json:"app_id,omitempty"`

	// BotID: 关联的代理ID（可选）
	// 调用聊天流时需指定app_id或bot_id其一；不可与app_id同时指定
	// 需确保API令牌拥有该代理所在工作区权限，且代理已发布为API服务
	BotID string `json:"bot_id,omitempty"`

	// ConversationID: 关联的对话ID（可选）
	// 指定后parameters中的CONVERSATION_NAME不生效；对话创建者需与API令牌创建者一致；
	// 指定bot_id且未传此参数时，系统会自动创建新对话
	ConversationID string `json:"conversation_id,omitempty"`

	// WorkflowVersion: 工作流版本号（可选）
	// 仅仓库工作流有效；未指定时默认执行最新版本
	WorkflowVersion string `json:"workflow_version,omitempty"`
}

// AdditionalMessage 对话消息结构体
type AdditionalMessage struct {
	// Content: 消息内容（必选），仅支持纯文本
	Content string `json:"content"`

	// ContentType: 消息内容类型（必选），固定为text
	ContentType string `json:"content_type"`

	// Role: 消息发送方角色（必选）
	//    user - 用户发送
	//    assistant - 模型发送
	Role string `json:"role"`

	// Type: 消息类型（可选），默认为question
	//    question - 用户输入
	//    answer - 模型返回
	Type string `json:"type,omitempty"`
}

// ChatflowStreamResponse 流式响应的单条数据包结构体
// 每个流式数据包包含event和data两部分
type ChatflowStreamResponse struct {
	// Event: 流式事件名称（必填）
	// 可选值：
	//    conversation.chat.created
	//    conversation.chat.in_progress
	//    conversation.message.delta
	//    conversation.message.completed
	//    conversation.chat.completed
	//    conversation.chat.failed
	//    conversation.chat.requires_action
	//    error
	//    done
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data"` // 动态数据，需根据event解析为对应结构体
}

// Chat 聊天对象结构体
// 包含聊天的核心标识、状态及相关消耗信息
type Chat struct {
	// ID: 聊天ID（必填）
	// 聊天的唯一标识符
	ID string `json:"id"`

	// ConversationID: 对话ID（必填）
	// 所属对话的唯一标识符
	ConversationID string `json:"conversation_id"`

	// BotID: 代理ID（必填）
	// 该对话关联的智能体/代理ID
	BotID string `json:"bot_id"`

	// Status: 聊天状态（必填）
	// 可选值：
	//    created（已创建）
	//    in_progress（处理中）
	//    completed（已完成）
	//    failed（失败）
	//    requires_action（需进一步操作）
	//    canceled（已取消）
	Status string `json:"status"`

	// RequiredAction: 需要执行的动作详情（可选）
	// 仅当status为requires_action时该字段有值
	RequiredAction map[string]interface{} `json:"required_action,omitempty"`

	// Usage: token消耗详情（可选）
	// 仅当聊天结束后会返回实际的token消耗数据
	Usage *ChatUsage `json:"usage,omitempty"`
}

// ChatUsage 聊天token消耗详情结构体
type ChatUsage struct {
	// TokenCount: token总消耗数量
	TokenCount int64 `json:"token_count"`

	// OutputCount: 输出token消耗数量
	OutputCount int64 `json:"output_count"`

	// InputCount: 输入token消耗数量
	InputCount int64 `json:"input_count"`
}

// Message 消息对象结构体
// 包含单条聊天消息的核心标识、内容、类型等信息
type Message struct {
	// ID: 消息ID
	// 消息的唯一标识符
	ID string `json:"id"`

	// ConversationID: 对话ID
	// 该消息所属对话的唯一标识符
	ConversationID string `json:"conversation_id"`

	// BotID: 代理ID
	// 返回此消息的智能体/代理ID，仅聊天生成的消息会返回该字段
	BotID string `json:"bot_id,omitempty"`

	// ChatID: 聊天ID
	// 仅聊天生成的消息会返回该字段
	ChatID string `json:"chat_id,omitempty"`

	// Role: 消息发送角色
	// 可选值：
	//    user（用户发送）
	//    assistant（代理发送）
	Role string `json:"role"`

	// Content: 消息内容
	// 支持纯文本、多模态（文本+图片/文件）等多种内容类型
	Content string `json:"content"`

	// ContentType: 消息内容类型
	// 可选值：
	//    text（纯文本）
	//    object_string（多模态内容）
	ContentType string `json:"content_type"`

	// Type: 消息类型
	// 可选值：
	//    question（用户输入）
	//    answer（代理返回）
	Type string `json:"type"`
}

// OpenApiRunChatflow 启动对话流
func (ws *WorkflowService) OpenApiRunChatflow(ctx context.Context, req ChatflowRequest) (io.ReadCloser, error) {
	ws.client.Client.SetTimeout(0)

	// 构建请求
	request := ws.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetAuthToken(ws.client.APIKey).
		// SetHeader("Accept", "text/event-stream"). // 强制SSE流式响应
		SetDoNotParseResponse(true) // 不解析响应，直接返回原始流

		// 发送POST请求
	resp, err := request.Post(ws.client.BaseURL + "/v1/workflows/chat")
	if err != nil {
		return nil, fmt.Errorf("chatflow request failed: %w", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode() >= 400 {
		body, _ := io.ReadAll(resp.RawBody())
		_ = resp.RawBody().Close()
		return nil, fmt.Errorf("run stream workflow request failed: status=%d, body=%s", resp.StatusCode(), string(body))
	}

	return resp.RawBody(), nil
}

// OpenAPIRunFlowRequest 运行工作流请求
type OpenAPIRunFlowRequest struct {
	WorkflowID      string            `json:"workflow_id,omitempty"`      // 必填：待执行的Workflow ID（已发布）
	Parameters      string            `json:"parameters,omitempty"`       // 开始节点输入参数（JSON序列化字符串）
	Ext             map[string]string `json:"ext,omitempty"`              // 额外字段（TS Record<string,string> → Go map[string]string）
	BotID           string            `json:"bot_id,omitempty"`           // 关联的智能体ID
	IsAsync         bool              `json:"is_async,omitempty"`         // 是否异步运行（默认false）
	ExecuteMode     string            `json:"execute_mode,omitempty"`     // 执行模式（DEBUG=试运行，默认正式运行）
	Version         string            `json:"version,omitempty"`          // 废弃：project版本号
	ConnectorID     string            `json:"connector_id,omitempty"`     // 渠道ID（ui builder/template等）
	AppID           string            `json:"app_id,omitempty"`           // 关联应用ID
	ProjectID       string            `json:"project_id,omitempty"`       // 项目ID（兼容ui builder）
	AppVersion      string            `json:"app_version,omitempty"`      // 项目版本（仅project内工作流有效）
	WorkflowVersion string            `json:"workflow_version,omitempty"` // 资源库工作流版本（仅资源库内工作流有效）
}

// OpenAPIRunFlowResponse 运行工作流响应
type OpenAPIRunFlowResponse struct {
	Code      int64  `json:"code"`                 // 必填：调用状态码（0=成功，无omitempty）
	Msg       string `json:"msg,omitempty"`        // 状态信息（成功=Success，失败=错误详情）
	Data      string `json:"data,omitempty"`       // 同步返回：执行结果（JSON/普通字符串）
	Token     int64  `json:"token,omitempty"`      // 同步返回：Token值（TS Int64 → Go int64）
	Cost      string `json:"cost,omitempty"`       // 废弃字段
	DebugURL  string `json:"debug_url,omitempty"`  // 试运行调试页面URL
	Usage     *Usage `json:"usage,omitempty"`      // 资源使用情况（可选，指针+omitempty）
	ExecuteID string `json:"execute_id,omitempty"` // 异步返回：事件ID
}

// OpenApiRunFlow 启动工作流（非流式）
func (ws *WorkflowService) OpenApiRunFlow(ctx context.Context, req *OpenAPIRunFlowRequest) (*OpenAPIRunFlowResponse, error) {
	var resp OpenAPIRunFlowResponse

	_, err := ws.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ws.client.APIKey).
		SetBody(req).
		SetResult(&resp).
		Post(ws.client.BaseURL + "/v1/workflow/run")
	if err != nil {
		return nil, fmt.Errorf("run workflow failed: %w", err)
	}

	return &resp, nil
}

// OpenApiRunStreamFlow 启动流式工作流
func (ws *WorkflowService) OpenApiRunStreamFlow(ctx context.Context, req OpenAPIRunFlowRequest) (io.ReadCloser, error) {
	ws.client.Client.SetTimeout(0)
	// 构建请求
	request := ws.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetAuthToken(ws.client.APIKey).
		// SetHeader("Accept", "text/event-stream"). // 强制SSE流式响应
		SetDoNotParseResponse(true) // 不解析响应，直接返回原始流

	// 发送POST请求
	resp, err := request.Post(ws.client.BaseURL + "/v1/workflow/stream_run")
	if err != nil {
		return nil, fmt.Errorf("run stream workflow request failed: %w", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode() >= 400 {
		body, _ := io.ReadAll(resp.RawBody())
		_ = resp.RawBody().Close()
		return nil, fmt.Errorf("run stream workflow request failed: status=%d, body=%s", resp.StatusCode(), string(body))
	}

	return resp.RawBody(), nil
}

// GetWorkflowRunHistoryRequest .
type GetWorkflowRunHistoryRequest struct {
	WorkflowID string `json:"workflow_id"`          // 必填：异步运行的工作流ID（无omitempty）
	ExecuteID  string `json:"execute_id,omitempty"` // 必填（注释标required）：工作流执行ID（业务层做非空校验）
}

// NodeExecuteStatus 工作流节点执行状态
type NodeExecuteStatus struct {
	NodeID          string `json:"node_id,omitempty"`           // 节点ID
	IsFinish        bool   `json:"is_finish,omitempty"`         // 节点是否执行完成
	UpdateTime      int64  `json:"update_time,omitempty"`       // 更新时间（兼容TS的string | number）
	LoopIndex       int64  `json:"loop_index,omitempty"`        // 循环索引（兼容TS的string | number）
	BatchIndex      int64  `json:"batch_index,omitempty"`       // 批次索引（兼容TS的string | number）
	NodeExecuteUUID string `json:"node_execute_uuid,omitempty"` // 节点执行唯一标识
	SubExecuteID    string `json:"sub_execute_id,omitempty"`    // 子执行ID
}

// WorkflowExecuteHistory 异步工作流执行结果
type WorkflowExecuteHistory struct {
	ExecuteID         int64                        `json:"execute_id,omitempty"`          // 执行ID（TS Int64→Go int64）
	ExecuteStatus     string                       `json:"execute_status,omitempty"`      // 执行状态（Success/Running/Fail）
	BotID             int64                        `json:"bot_id,omitempty"`              // 关联Bot ID（0=未指定）
	ConnectorID       int64                        `json:"connector_id,omitempty"`        // 发布渠道ID（默认1024）
	ConnectorUID      string                       `json:"connector_uid,omitempty"`       // 用户ID
	RunMode           WorkflowRunMode              `json:"run_mode,omitempty"`            // 运行方式（0/1/2）
	LogID             string                       `json:"log_id,omitempty"`              // 排查问题用的Log ID
	CreateTime        int64                        `json:"create_time,omitempty"`         // 开始时间（秒级时间戳）
	UpdateTime        int64                        `json:"update_time,omitempty"`         // 恢复运行时间（秒级时间戳）
	DebugURL          string                       `json:"debug_url,omitempty"`           // 试运行调试页面URL
	IsOutputTrimmed   bool                         `json:"is_output_trimmed,omitempty"`   // 输出是否被清理
	Input             string                       `json:"input,omitempty"`               // 执行输入
	Output            string                       `json:"output,omitempty"`              // 执行输出（JSON/普通字符串）
	Token             int64                        `json:"token,omitempty"`               // Token消耗（TS Int64→Go int64）
	Cost              string                       `json:"cost,omitempty"`                // 废弃字段
	CostUnit          string                       `json:"cost_unit,omitempty"`           // 废弃字段
	Ext               map[string]string            `json:"ext,omitempty"`                 // 额外字段（TS Record<string,string>→map）
	NodeExecuteStatus map[string]NodeExecuteStatus `json:"node_execute_status,omitempty"` // 节点执行状态（TS Record<string, NodeExecuteStatus>→双层map）
	Usage             *Usage                       `json:"usage,omitempty"`               // 资源使用情况（可选，指针+omitempty）
	ErrorCode         string                       `json:"error_code,omitempty"`          // 失败时错误码
	ErrorMsg          string                       `json:"error_msg,omitempty"`           // 失败时错误信息
}

// GetWorkflowRunHistoryResponse .
type GetWorkflowRunHistoryResponse struct {
	Code int64                    `json:"code,omitempty"` // 状态码（0=成功，TS Int64→Go int64）
	Msg  string                   `json:"msg,omitempty"`  // 状态信息（失败时返回错误详情）
	Data []WorkflowExecuteHistory `json:"data,omitempty"` // 执行结果数组（仅一个元素）
}

// GetWorkflowRunHistory OpenAPI查询工作流异步执行结果。工作流异步运行后，查看执行结果
func (ws *WorkflowService) GetWorkflowRunHistory(ctx context.Context, req GetWorkflowRunHistoryRequest) (*GetWorkflowRunHistoryResponse, error) {
	var resp GetWorkflowRunHistoryResponse

	_, err := ws.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ws.client.APIKey). // 未测试是否必须
		SetBody(req).
		SetResult(&resp).
		SetQueryParams(map[string]string{
			"workflow_id": req.WorkflowID,
			"execute_id":  req.ExecuteID,
		}).Get(ws.client.BaseURL + "/v1/workflow/get_run_history")
	if err != nil {
		return nil, fmt.Errorf("get workflow run history failed: %w", err)
	}

	return &resp, nil
}

// OpenAPIStreamResumeFlowRequest OpenAPI恢复运行工作流请求
type OpenAPIStreamResumeFlowRequest struct {
	EventID       string            `json:"event_id,omitempty"`       // 工作流执行中断事件ID
	InterruptType InterruptType     `json:"interrupt_type,omitempty"` // 中断类型
	ResumeData    string            `json:"resume_data,omitempty"`    // 用户回复的恢复数据
	Ext           map[string]string `json:"ext,omitempty"`            // 额外字段
	WorkflowID    string            `json:"workflow_id,omitempty"`    // 待执行的Workflow ID（已发布）
	ConnectorID   string            `json:"connector_id,omitempty"`   // 渠道ID（ui builder/template等）
}

type Interrupt struct {
	EventID string        `json:"event_id,omitempty"` // 中断事件ID
	Type    InterruptType `json:"type,omitempty"`     // 中断类型（复用枚举类型）
	Data    string        `json:"data,omitempty"`     // 中断附带数据（如提示语、错误详情）
}

// OpenAPIStreamRunFlowResponse OpenAPI恢复运行工作流响应
type OpenAPIStreamRunFlowResponse struct {
	ID              string            `json:"id,omitempty"`                // 绝对序号
	Event           string            `json:"event,omitempty"`             // 事件类型（message/done/error）
	NodeSeqID       string            `json:"node_seq_id,omitempty"`       // 节点中的序号
	NodeTitle       string            `json:"node_title,omitempty"`        // 节点名称
	Content         string            `json:"content,omitempty"`           // ContentType=Text时的返回内容
	NodeIsFinish    bool              `json:"node_is_finish,omitempty"`    // 节点是否执行完成
	InterruptData   *Interrupt        `json:"interrupt_data,omitempty"`    // 中断协议（ContentType=interrupt时传，指针+omitempty）
	ContentType     string            `json:"content_type,omitempty"`      // 返回数据类型
	CardBody        string            `json:"card_body,omitempty"`         // ContentType=Card时的卡片内容
	NodeType        string            `json:"node_type,omitempty"`         // 节点类型
	NodeID          string            `json:"node_id,omitempty"`           // 节点ID
	LoopIndex       int64             `json:"loop_index,omitempty"`        // 循环索引
	BatchIndex      int64             `json:"batch_index,omitempty"`       // 批量索引
	NodeExecuteUUID string            `json:"node_execute_uuid,omitempty"` // 节点执行UUID
	SubExecuteID    string            `json:"sub_execute_id,omitempty"`    // 子执行ID（子工作流）
	Ext             map[string]string `json:"ext,omitempty"`               // 额外字段（成功时最后一条消息）
	Token           int64             `json:"token,omitempty"`             // Token消耗
	Cost            string            `json:"cost,omitempty"`              // 废弃字段
	Usage           *Usage            `json:"usage,omitempty"`             // 资源使用情况（指针+omitempty）
	ErrorCode       int64             `json:"error_code,omitempty"`        // 错误码
	ErrorMessage    string            `json:"error_message,omitempty"`     // 错误信息
	DebugURL        string            `json:"debug_url,omitempty"`         // 调试页面URL
}

// OpenAPIStreamResumeFlow OpenAPI恢复运行工作流。恢复运行已中断的工作流，响应方式为流式响应
func (ws *WorkflowService) OpenAPIStreamResumeFlow(ctx context.Context, req OpenAPIStreamResumeFlowRequest) (io.ReadCloser, error) {
	ws.client.Client.SetTimeout(0)
	// 构建请求
	request := ws.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetAuthToken(ws.client.APIKey).
		// SetHeader("Accept", "text/event-stream"). // 强制SSE流式响应
		SetDoNotParseResponse(true) // 不解析响应，直接返回原始流

	// 发送POST请求
	resp, err := request.Post(ws.client.BaseURL + "/v1/workflow/stream_resume")
	if err != nil {
		return nil, fmt.Errorf("resume workflow stream request failed: %w", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode() >= 400 {
		body, _ := io.ReadAll(resp.RawBody())
		_ = resp.RawBody().Close()
		return nil, fmt.Errorf("resume workflow stream request failed: status=%d, body=%s", resp.StatusCode(), string(body))
	}

	return resp.RawBody(), nil
}
