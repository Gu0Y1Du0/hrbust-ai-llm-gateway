package main

import (
	"log"

	"github.com/cloudwego/hertz/pkg/app/server"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/api"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/middleware"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

func main() {
	// 加载配置
	config, err := core.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("[ERROR]Failed to load config: %v", err)
	}

	// 初始化客户端
	client := core.NewCozeAPIClient(config.Coze.BaseURL, config.Coze.APIKey)
	client.SetLocalStorageBaseURL(config.Coze.LocalStorageBaseURL)

	// 启动会话管理器（自动登录获取 session_key）
	sessionManager := core.NewSessionManager(client, config.Auth)
	if err := sessionManager.Start(); err != nil {
		log.Fatalf("[ERROR]Failed to start session manager: %v", err)
	}

	// 初始化服务层
	serviceManager := service.NewServiceManager(client)

	// 初始化Hertz服务器
	h := server.Default(server.WithHostPorts(config.Gateway.ListenAddress))

	// 注册中间件
	h.Use(middleware.RecoveryMiddleware, middleware.LoggerMiddleware)
	h.Use(middleware.CORSMiddleware(config.Gateway.CORS.AllowedOrigins, config.Gateway.CORS.AllowedMethods))

	// 注册路由
	api.RegisterRoutes(h, serviceManager)

	log.Printf("[INFO]Starting server on %s", config.Gateway.ListenAddress)
	h.Spin()
}
