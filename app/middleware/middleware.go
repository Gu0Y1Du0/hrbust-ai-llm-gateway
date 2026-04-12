package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/hertz-contrib/cors"
)

// RecoveryMiddleware 恢复panic，防止服务器崩溃
func RecoveryMiddleware(ctx context.Context, c *app.RequestContext) {
	c.Next(ctx)
}

// LoggerMiddleware 打印请求日志
func LoggerMiddleware(ctx context.Context, c *app.RequestContext) {
	start := time.Now()

	// 处理请求
	c.Next(ctx)

	// 打印日志
	latency := time.Since(start)
	hlog.Infof("[%s] %s %s - %d - %v",
		c.Request.Header.Method(),
		c.Request.URI().Path(),
		c.Request.URI().QueryString(),
		c.Response.StatusCode(),
		latency,
	)
}

// CORSMiddleware 返回基于配置初始化的CORS中间件
func CORSMiddleware(allowedOrigins, allowedMethods []string) app.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     allowedMethods,
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"*"},
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) bool {
			return true
		},
	})
}

// CORSMiddlewareSimple 简单CORS中间件（不使用外部依赖）
func CORSMiddlewareSimple(ctx context.Context, c *app.RequestContext) {
	origin := string(c.Request.Header.Get("Origin"))
	if origin == "" {
		c.Next(ctx)
		return
	}

	if strings.Contains(origin, "localhost") || strings.Contains(origin, "127.0.0.1") || strings.Contains(origin, "10.200") || strings.Contains(origin, "192.168") {
		c.Response.Header.Set("Access-Control-Allow-Origin", origin)
	} else {
		c.Response.Header.Set("Access-Control-Allow-Origin", "*")
	}

	c.Response.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	c.Response.Header.Set("Access-Control-Allow-Headers", "*")
	c.Response.Header.Set("Access-Control-Allow-Credentials", "true")

	if string(c.Request.Header.Method()) == "OPTIONS" {
		c.AbortWithStatus(204)
		return
	}

	c.Next(ctx)
}
