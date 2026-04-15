// Package service .
package service

import "hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"

// ServiceManager 包装所有服务
type ServiceManager struct {
	AgentRunSvc     *AgentRunService
	ConversationSvc  *ConversationService
	MessageSvc       *MessageService
	UploadSvc        *UploadService
	WorkflowSvc      *WorkflowService
	KnowledgeSvc     *KnowledgeService
	OpenAISvc        *OpenAIService
	UserSvc          *UserService
}

// NewServiceManager 创建服务管理器
func NewServiceManager(client *core.CozeAPIClient) *ServiceManager {
	return &ServiceManager{
		AgentRunSvc:     NewAgentRunService(client),
		ConversationSvc: NewConversationService(client),
		MessageSvc:      NewMessageService(client),
		UploadSvc:       NewUploadService(client),
		WorkflowSvc:     NewWorkflowService(client),
		KnowledgeSvc:    NewKnowledgeService(client),
		OpenAISvc:       NewOpenAIService(client),
		UserSvc:         NewUserService(client),
	}
}
