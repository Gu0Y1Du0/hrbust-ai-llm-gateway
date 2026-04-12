package api

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

// UploadHandler 智能体处理器
type UploadHandler struct {
	serviceManager *service.ServiceManager
}

// NewUploadHandler 创建智能体处理器
func NewUploadHandler(serviceManager *service.ServiceManager) *UploadHandler {
	return &UploadHandler{serviceManager: serviceManager}
}

func (uh *UploadHandler) UploadFileOpen(ctx context.Context, c *app.RequestContext) {
	// 手动解析表单文件（关键：替换自动绑定）
	fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": "open file failed: " + err.Error(),
		})
		return
	}
	defer file.Close()

	// 构造服务层请求结构体
	req := &service.UploadFileOpenFixRequest{
		File:        file,
		FileName:    fileHeader.Filename,
		ContentType: fileHeader.Header.Get("Content-Type"),
	}

	resp, err := uh.serviceManager.UploadSvc.UploadFileOpenFix(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{
			"error": "upload file failed: " + err.Error(),
		})
		return
	}

	c.JSON(consts.StatusOK, resp)
}
