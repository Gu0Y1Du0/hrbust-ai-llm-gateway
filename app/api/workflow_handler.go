package api

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/hertz/pkg/protocol/sse"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

// WorkflowHandler 智能体处理器
type WorkflowHandler struct {
	serviceManager *service.ServiceManager
}

// NewWorkflowHandler 创建智能体处理器
func NewWorkflowHandler(serviceManager *service.ServiceManager) *WorkflowHandler {
	return &WorkflowHandler{serviceManager: serviceManager}
}

// OpenAPIChatFlowRun OpenAPI流式运行对话流
func (wh *WorkflowHandler) OpenAPIChatFlowRun(ctx context.Context, c *app.RequestContext) {
	var req service.ChatflowRequest

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	resp, err := wh.serviceManager.WorkflowSvc.OpenApiRunChatflow(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}

// OpenAPIRunFlow 非流式工作流
func (wh *WorkflowHandler) OpenAPIRunFlow(ctx context.Context, c *app.RequestContext) {
	var req service.OpenAPIRunFlowRequest

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	resp, err := wh.serviceManager.WorkflowSvc.OpenApiRunFlow(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}

// OpenAPIStreamRunFlow OpenAPI流式运行流程。执行资源库内已发布的工作流或project内的工作流，响应方式为流式响应
func (wh *WorkflowHandler) OpenAPIStreamRunFlow(ctx context.Context, c *app.RequestContext) {
	// 绑定请求参数
	var req service.OpenAPIRunFlowRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// 调用服务层获取流
	stream, err := wh.serviceManager.WorkflowSvc.OpenApiRunStreamFlow(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("failed to invoke agent service: %v", err),
		})
		return
	}
	defer stream.Close()

	c.SetStatusCode(http.StatusOK)
	c.Response.Header.Set("X-Accel-Buffering", "no")

	// // 使用Hertz SSE工具包创建Sender，自动处理SSE响应头
	// _ = sse.NewStream(c)
	//
	// hw := c.Response.GetHijackWriter()
	//
	// _, err = io.Copy(hw, stream)
	// if err != nil {
	// 	log.Printf("[ERROR]SSE forward error: %v", err)
	// 	return
	// }
	//
	// hw.Flush()

	// 创建scanner读取stream数据
	scanner := bufio.NewScanner(stream)
	// 初始化Hertz SSE写端
	w := sse.NewWriter(c)
	defer log.Printf("[INFO]SSE event completed")
	defer w.Close()

	// 设置SSE event
	event := sse.NewEvent()
	for scanner.Scan() {
		// 客户端退出
		if ctx.Err() != nil {
			log.Println("[INFO]Recieving client disconnected")
			return
		}
		line := strings.TrimSpace(scanner.Text())

		// 空行，事件结束，发送事件
		if line == "" {
			if event.Type != "" || event.Data != nil {
				_ = w.Write(event)
				// 重置event
				event.Reset()
			}
			continue
		}

		// Event & Data
		if strings.HasPrefix(line, "event:") {
			event.Type = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			dataStr := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			event.Data = []byte(dataStr)
		}
	}
}

// OpenAPIGetWorkflowRunHistory OpenAPI查询工作流异步执行结果。工作流异步运行后，查看执行结果
func (wh *WorkflowHandler) OpenAPIGetWorkflowRunHistory(ctx context.Context, c *app.RequestContext) {
	var req service.GetWorkflowRunHistoryRequest

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	resp, err := wh.serviceManager.WorkflowSvc.GetWorkflowRunHistory(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}

// OpenAPIStreamResumeFlow OpenAPI恢复运行工作流。恢复运行已中断的工作流，响应方式为流式响应
func (wh *WorkflowHandler) OpenAPIStreamResumeFlow(ctx context.Context, c *app.RequestContext) {
	// 绑定请求参数
	var req service.OpenAPIStreamResumeFlowRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// 调用服务层获取流
	stream, err := wh.serviceManager.WorkflowSvc.OpenAPIStreamResumeFlow(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("failed to invoke stream workflow service: %v", err),
		})
		return
	}
	defer stream.Close()

	c.SetStatusCode(http.StatusOK)
	c.Response.Header.Set("X-Accel-Buffering", "no")

	// // 使用Hertz SSE工具包创建Sender，自动处理SSE响应头
	// _ = sse.NewStream(c)
	//
	// hw := c.Response.GetHijackWriter()
	//
	// _, err = io.Copy(hw, stream)
	// if err != nil {
	// 	log.Printf("[ERROR]SSE forward error: %v", err)
	// 	return
	// }
	//
	// hw.Flush()

	// 创建scanner读取stream数据
	scanner := bufio.NewScanner(stream)
	// 初始化Hertz SSE写端
	w := sse.NewWriter(c)
	defer log.Printf("[INFO]SSE event completed")
	defer w.Close()

	// 设置SSE event
	event := sse.NewEvent()
	for scanner.Scan() {
		// 客户端退出
		if ctx.Err() != nil {
			log.Println("[INFO]Recieving client disconnected")
			return
		}
		line := strings.TrimSpace(scanner.Text())

		// 空行，事件结束，发送事件
		if line == "" {
			if event.Type != "" || event.Data != nil {
				_ = w.Write(event)
				// 重置event
				event.Reset()
			}
			continue
		}

		// Event & Data
		if strings.HasPrefix(line, "event:") {
			event.Type = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			dataStr := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			event.Data = []byte(dataStr)
		}
	}
}
