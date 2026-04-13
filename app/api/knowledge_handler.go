package api

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/service"
)

type KnowledgeHandler struct {
	serviceManager *service.ServiceManager
}

func NewKnowledgeHandler(serviceManager *service.ServiceManager) *KnowledgeHandler {
	return &KnowledgeHandler{serviceManager: serviceManager}
}

// ListKnowledge 列出知识库列表 (与浏览器 /api/knowledge/list 兼容)
// @router /api/knowledge/list [POST]
func (kh *KnowledgeHandler) ListKnowledge(ctx context.Context, c *app.RequestContext) {
	var req service.ListKnowledgeRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.ListKnowledge(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// CreateDocument 创建文档
// @router /open_api/knowledge/document/create [POST]
func (kh *KnowledgeHandler) CreateDocument(ctx context.Context, c *app.RequestContext) {
	var req service.CreateDocumentRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.CreateDocumentOpen(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// DeleteDocument 删除文档
// @router /open_api/knowledge/document/delete [POST]
func (kh *KnowledgeHandler) DeleteDocument(ctx context.Context, c *app.RequestContext) {
	var req service.DeleteDocumentRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.DeleteDocumentOpen(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// UpdateDocument 更新文档
// @router /open_api/knowledge/document/update [POST]
func (kh *KnowledgeHandler) UpdateDocument(ctx context.Context, c *app.RequestContext) {
	var req service.UpdateDocumentRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.UpdateDocumentOpen(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// ListDocument 列出文档
// @router /open_api/knowledge/document/list [POST]
func (kh *KnowledgeHandler) ListDocument(ctx context.Context, c *app.RequestContext) {
	var req service.ListDocumentRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	// 验证 dataset_id 必填
	if req.DatasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}

	resp, err := kh.serviceManager.KnowledgeSvc.ListDocumentOpen(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// CreateDataset 创建数据集
// @router /v1/datasets [POST]
func (kh *KnowledgeHandler) CreateDataset(ctx context.Context, c *app.RequestContext) {
	var req service.CreateDatasetRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.CreateDataset(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// ListDatasets 列出会话
// @router /v1/datasets [GET]
func (kh *KnowledgeHandler) ListDatasets(ctx context.Context, c *app.RequestContext) {
	var req service.ListDatasetsRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.ListDatasets(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// RetrieveDataset 获取数据集详情
// @router /v1/datasets/:dataset_id [GET]
func (kh *KnowledgeHandler) RetrieveDataset(ctx context.Context, c *app.RequestContext) {
	datasetID := c.Param("dataset_id")
	if datasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.RetrieveDataset(ctx, datasetID)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// UpdateDataset 更新数据集
// @router /v1/datasets/:dataset_id [PATCH]
func (kh *KnowledgeHandler) UpdateDataset(ctx context.Context, c *app.RequestContext) {
	datasetID := c.Param("dataset_id")
	if datasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	var req service.UpdateDatasetRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.UpdateDataset(ctx, datasetID, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// DeleteDataset 删除数据集
// @router /v1/datasets/:dataset_id [DELETE]
func (kh *KnowledgeHandler) DeleteDataset(ctx context.Context, c *app.RequestContext) {
	datasetID := c.Param("dataset_id")
	if datasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	var req service.DeleteDatasetRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.DeleteDataset(ctx, datasetID, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// OpenGetBotInfo 获取Bot详情
// @router /v1/bots/:bot_id [GET]
func (kh *KnowledgeHandler) OpenGetBotInfo(ctx context.Context, c *app.RequestContext) {
	botIDStr := c.Param("bot_id")
	if botIDStr == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "bot_id is required"})
		return
	}
	var botID int64
	if _, err := fmt.Sscanf(botIDStr, "%d", &botID); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "invalid bot_id format"})
		return
	}
	var req service.OpenGetBotInfoRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	req.BotID = botID
	resp, err := kh.serviceManager.KnowledgeSvc.OpenGetBotInfo(ctx, &req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}
