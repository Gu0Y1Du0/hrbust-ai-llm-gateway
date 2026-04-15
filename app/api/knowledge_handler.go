package api

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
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

// ListDocumentApi 列出文档 (自动使用保存的 session_key)
// @router /api/knowledge/document/list [POST]
func (kh *KnowledgeHandler) ListDocumentApi(ctx context.Context, c *app.RequestContext) {
	var req service.ListDocumentApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.DatasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.ListDocumentApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// ListSliceApi 列出切片 (自动使用保存的 session_key)
// @router /api/knowledge/slice/list [POST]
func (kh *KnowledgeHandler) ListSliceApi(ctx context.Context, c *app.RequestContext) {
	var req service.ListSliceApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.ListSliceApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// DatasetDetailApi 获取知识库详情 (自动使用保存的 session_key)
// @router /api/knowledge/detail [POST]
func (kh *KnowledgeHandler) DatasetDetailApi(ctx context.Context, c *app.RequestContext) {
	var req service.DatasetDetailApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if len(req.DatasetIDs) == 0 {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_ids is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.DatasetDetailApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// CreateDocumentReviewApi 创建文档审核 (自动使用保存的 session_key)
// @router /api/knowledge/review/create [POST]
func (kh *KnowledgeHandler) CreateDocumentReviewApi(ctx context.Context, c *app.RequestContext) {
	var req service.CreateDocumentReviewApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.DatasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	if len(req.Reviews) == 0 {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "reviews is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.CreateDocumentReviewApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// MGetDocumentReviewApi 批量获取文档审核 (自动使用保存的 session_key)
// @router /api/knowledge/review/mget [POST]
func (kh *KnowledgeHandler) MGetDocumentReviewApi(ctx context.Context, c *app.RequestContext) {
	var req service.MGetDocumentReviewApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.DatasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	if len(req.ReviewIDs) == 0 {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "review_ids is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.MGetDocumentReviewApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// SaveDocumentReviewApi 保存文档审核 (自动使用保存的 session_key)
// @router /api/knowledge/review/save [POST]
func (kh *KnowledgeHandler) SaveDocumentReviewApi(ctx context.Context, c *app.RequestContext) {
	var req service.SaveDocumentReviewApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.DatasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	if req.ReviewID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "review_id is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.SaveDocumentReviewApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// UploadFileApi 上传文件 (自动使用保存的 session_key)
// @router /api/bot/upload_file [POST]
func (kh *KnowledgeHandler) UploadFileApi(ctx context.Context, c *app.RequestContext) {
	var req service.UploadFileApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.FileHead == nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "file_head is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.UploadFileApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// CreateDocumentApi 创建文档 (自动使用保存的 session_key)
// @router /api/knowledge/document/create [POST]
func (kh *KnowledgeHandler) CreateDocumentApi(ctx context.Context, c *app.RequestContext) {
	var req service.CreateDocumentApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if req.DatasetID == "" {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "dataset_id is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.CreateDocumentApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// GetDocumentProgressApi 获取文档处理进度 (自动使用保存的 session_key)
// @router /api/knowledge/document/progress/get [POST]
func (kh *KnowledgeHandler) GetDocumentProgressApi(ctx context.Context, c *app.RequestContext) {
	var req service.GetDocumentProgressApiRequest
	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if len(req.DocumentIDs) == 0 {
		c.JSON(consts.StatusBadRequest, map[string]string{"error": "document_ids is required"})
		return
	}
	resp, err := kh.serviceManager.KnowledgeSvc.GetDocumentProgressApi(ctx, req)
	if err != nil {
		c.JSON(consts.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	c.JSON(consts.StatusOK, resp)
}

// LocalStorageProxy 代理 local_storage 请求到 coze 后端
// @router /local_storage/:bucket/*file [GET]
func (kh *KnowledgeHandler) LocalStorageProxy(ctx context.Context, c *app.RequestContext) {
	bucket := c.Param("bucket")
	file := c.Param("file")
	queryString := string(c.Request.URI().QueryString())

	// 去除 file 参数前导的 /
	if len(file) > 0 && file[0] == '/' {
		file = file[1:]
	}

	log.Printf("[LocalStorageProxy] bucket=%s, file=%s, queryString=%s", bucket, file, queryString)

	// 构建上游 URL（包含 query string）
	upstreamURL := fmt.Sprintf("%s/%s/%s?%s",
		kh.serviceManager.KnowledgeSvc.GetLocalStorageBaseURL(), bucket, file, queryString)

	// hlog.Infof("[LocalStorageProxy] upstreamURL=%s", upstreamURL)
	log.Printf("[LocalStorageProxy] upstreamURL=%s", upstreamURL)

	// 使用 resty 发送 GET 请求，转发网关持有的 session_key cookie
	client := kh.serviceManager.KnowledgeSvc.GetClient()
	req := client.Client.R()
	client.SetAuthCookieOnly(req)

	hlog.Infof("[LocalStorageProxy] sending request to upstream, baseURL=%s", kh.serviceManager.KnowledgeSvc.GetBaseURL())
	resp, err := kh.serviceManager.KnowledgeSvc.GetWithSessionRetry(req, upstreamURL)
	if err != nil {
		hlog.Errorf("[LocalStorageProxy] upstream request failed: %v", err)
		c.JSON(consts.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	hlog.Infof("[LocalStorageProxy] upstream response status=%d, contentType=%s, bodyLen=%d", resp.StatusCode(), resp.Header().Get("Content-Type"), len(resp.Body()))

	// 转发响应头和响应体
	c.Data(resp.StatusCode(), resp.Header().Get("Content-Type"), resp.Body())
}
