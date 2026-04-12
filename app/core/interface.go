// Package core .
package core

// ServiceManager 服务管理器接口定义
type ServiceManager interface {
	GetAgentRunService() interface{}
	GetConversationService() interface{}
	GetMessageService() interface{}
	GetUploadService() interface{}
	// GetKnowledgeService() interface{}
}

// ServiceManagerImpl 实现ServiceManager接口
type ServiceManagerImpl struct {
	AgentRunSvc     interface{}
	ConversationSvc interface{}
	MessageSvc      interface{}
	UploadSvc       interface{}
	// KnowledgeSvc    interface{}
}

func NewServiceManagerImpl(
	agentRunSvc interface{},
	conversationSvc interface{},
	messageSvc interface{},
	uploadSvc interface{},
	// knowledgeSvc interface{},
) *ServiceManagerImpl {
	return &ServiceManagerImpl{
		AgentRunSvc:     agentRunSvc,
		ConversationSvc: conversationSvc,
		MessageSvc:      messageSvc,
		// KnowledgeSvc:    knowledgeSvc,
	}
}

func (sm *ServiceManagerImpl) GetAgentRunService() interface{} {
	return sm.AgentRunSvc
}

func (sm *ServiceManagerImpl) GetConversationService() interface{} {
	return sm.ConversationSvc
}

func (sm *ServiceManagerImpl) GetMessageService() interface{} {
	return sm.MessageSvc
}

func (sm *ServiceManagerImpl) GetUploadService() interface{} {
	return sm.UploadSvc
}

// func (sm *ServiceManagerImpl) GetKnowledgeService() interface{} {
// 	return sm.KnowledgeSvc
// }
