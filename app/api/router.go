// Package api .
package api

import (
	"github.com/cloudwego/hertz/pkg/app/server"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

// RegisterRoutes 注册所有路由
func RegisterRoutes(h *server.Hertz, serviceManager *service.ServiceManager) {
	// 创建各处理器实例
	agentHandler := NewAgentHandler(serviceManager)
	conversationHandler := NewConversationHandler(serviceManager)
	messageHandler := NewMessageHandler(serviceManager)
	UploadHandler := NewUploadHandler(serviceManager)
	WorkflowHandler := NewWorkflowHandler(serviceManager)
	knowledgeHandler := NewKnowledgeHandler(serviceManager)
	openAIHandler := NewOpenAIHandler(serviceManager.OpenAISvc)
	modelsHandler := NewModelsHandler()
	userHandler := NewUserHandler(serviceManager.UserSvc)

	// api 路由 (与浏览器 /api/knowledge/list 兼容)
	apiGroup := h.Group("/api")
	{
		// bot 接口 (session_key cookie认证)
		apiGroup.POST("/bot/upload_file", knowledgeHandler.UploadFileApi)

		knowledgeGroup := apiGroup.Group("/knowledge")
		{
			knowledgeGroup.POST("/list", knowledgeHandler.ListKnowledge)
			// 文档/切片/详情/审核接口 (session_key cookie认证)
			knowledgeGroup.POST("/document/list", knowledgeHandler.ListDocumentApi)
			knowledgeGroup.POST("/document/create", knowledgeHandler.CreateDocumentApi)
			knowledgeGroup.POST("/document/progress/get", knowledgeHandler.GetDocumentProgressApi)
			knowledgeGroup.POST("/slice/list", knowledgeHandler.ListSliceApi)
			knowledgeGroup.POST("/detail", knowledgeHandler.DatasetDetailApi)
			knowledgeGroup.POST("/review/create", knowledgeHandler.CreateDocumentReviewApi)
			knowledgeGroup.POST("/review/mget", knowledgeHandler.MGetDocumentReviewApi)
			knowledgeGroup.POST("/review/save", knowledgeHandler.SaveDocumentReviewApi)
		}
	}

	// v1 路由
	v1Group := h.Group("/v1")
	{
		// files 路由
		FilesGroup := v1Group.Group("/files")
		{
			FilesGroup.POST("/upload", UploadHandler.UploadFileOpen)
		}

		// datasets 路由
		datasetsGroup := v1Group.Group("/datasets")
		{
			datasetsGroup.POST("", knowledgeHandler.CreateDataset)
			datasetsGroup.GET("", knowledgeHandler.ListDatasets)
			datasetsGroup.GET("/:dataset_id", knowledgeHandler.RetrieveDataset)
				datasetsGroup.PUT("/:dataset_id", knowledgeHandler.UpdateDataset)
			datasetsGroup.DELETE("/:dataset_id", knowledgeHandler.DeleteDataset)
		}

		// bots 路由
		botsGroup := v1Group.Group("/bots")
		{
			botsGroup.GET("/:bot_id", knowledgeHandler.OpenGetBotInfo)
		}

		// conversations 路由
		conversationsGroup := v1Group.Group("/conversations")
		{
			conversationsGroup.POST("/create", conversationHandler.CreateConversation)
			conversationsGroup.GET("", conversationHandler.ListConversations)

			conversationsGroup.POST("/:conversation_id/clear", messageHandler.ClearConversationApi)
		}

		// conversation 路由
		conversationGroup := v1Group.Group("/conversation")
		{
			// message 路由
			messageGroup := conversationGroup.Group("/message")
			{
				messageGroup.POST("/list", messageHandler.MessageList)
			}
		}

		// chat/completions 路由 (OpenAI兼容)
		chatGroup := v1Group.Group("/chat")
		{
			chatGroup.POST("/completions", openAIHandler.ChatCompletions)
		}

		// models 路由 (OpenAI兼容)
		v1Group.GET("/models", modelsHandler.ListModels)

		// workflow 路由
		workflowGroup := h.Group("/workflow")
		{
			workflowGroup.POST("/chat", WorkflowHandler.OpenAPIChatFlowRun)
			workflowGroup.POST("/run", WorkflowHandler.OpenAPIRunFlow)
			workflowGroup.POST("/stream_run", WorkflowHandler.OpenAPIStreamRunFlow)
			workflowGroup.POST("/stream_resume", WorkflowHandler.OpenAPIStreamResumeFlow)
			workflowGroup.GET("/get_run_history", WorkflowHandler.OpenAPIGetWorkflowRunHistory)
		}

	}

	// openApi 路由 (直接挂载在根路径下，不在 /v1 下)
	// 参考 coze-studio: /open_api/knowledge/document/create
	openApiGroup := h.Group("/open_api")
	{
		knowledgeGroup := openApiGroup.Group("/knowledge")
		{
			documentGroup := knowledgeGroup.Group("/document")
			{
				documentGroup.POST("/create", knowledgeHandler.CreateDocument)
				documentGroup.POST("/delete", knowledgeHandler.DeleteDocument)
				documentGroup.POST("/update", knowledgeHandler.UpdateDocument)
				documentGroup.POST("/list", knowledgeHandler.ListDocument)
			}
		}
	}

	// v3 路由
	v3Group := h.Group("/v3")
	{
		// chat
		chatGroup := v3Group.Group("/chat")
		{
			chatGroup.POST("", agentHandler.ChatV3)
			chatGroup.POST("/cancel", agentHandler.CancelChatApi)
		}
	}

	// passport 路由 (用户认证)
	passportGroup := h.Group("/api/passport")
	{
		passportGroup.POST("/web/email/login/", userHandler.Login)
		passportGroup.POST("/web/email/register/v2/", userHandler.Register)
		passportGroup.GET("/web/logout/", userHandler.Logout)
		passportGroup.POST("/account/info/v2/", userHandler.GetAccountInfo)
	}

	// local_storage 路由 (代理到 coze 后端，带 Cookie 转发)
	// 使用 *file 捕获包含斜杠的完整文件路径
	h.GET("/local_storage/:bucket/*file", knowledgeHandler.LocalStorageProxy)
}
