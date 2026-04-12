// Package api OpenAI兼容模型接口
package api

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// ModelInfo 模型信息
type ModelInfo struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// ModelsListResponse 模型列表响应
type ModelsListResponse struct {
	Object string      `json:"object"`
	Data   []ModelInfo `json:"data"`
}

// ModelsHandler 模型列表处理器
type ModelsHandler struct {
	models []ModelInfo
}

// NewModelsHandler 创建模型处理器
func NewModelsHandler() *ModelsHandler {
	return &ModelsHandler{
		models: []ModelInfo{
			{
				ID:      "gpt-3.5-turbo",
				Object:  "model",
				Created: time.Now().Unix(),
				OwnedBy: "openai",
			},
			{
				ID:      "gpt-4",
				Object:  "model",
				Created: time.Now().Unix(),
				OwnedBy: "openai",
			},
			{
				ID:      "gpt-4-turbo",
				Object:  "model",
				Created: time.Now().Unix(),
				OwnedBy: "openai",
			},
		},
	}
}

// ListModels 获取模型列表
// @router /v1/models [GET]
func (mh *ModelsHandler) ListModels(ctx context.Context, c *app.RequestContext) {
	response := ModelsListResponse{
		Object: "list",
		Data:   mh.models,
	}
	c.JSON(consts.StatusOK, response)
}