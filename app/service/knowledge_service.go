package service

import (
	"context"
	"encoding/json"
	"fmt"

	"hrbust.edu.cn/hrbust-ai-llm-gateway/app/core"

	"github.com/go-resty/resty/v2"
)

type KnowledgeService struct {
	client *core.CozeAPIClient
}

// NewKnowledgeService 创建知识库服务实例
func NewKnowledgeService(client *core.CozeAPIClient) *KnowledgeService {
	return &KnowledgeService{
		client: client,
	}
}

// GetBaseURL 获取 Coze API BaseURL
func (ks *KnowledgeService) GetBaseURL() string {
	return ks.client.BaseURL
}

// GetLocalStorageBaseURL 获取 local_storage 代理目标 URL
func (ks *KnowledgeService) GetLocalStorageBaseURL() string {
	return ks.client.LocalStorageBaseURL
}

// GetClient 获取 CozeAPIClient
func (ks *KnowledgeService) GetClient() *core.CozeAPIClient {
	return ks.client
}

// postWithSessionRetry 发送 POST 请求，如果 session 过期则自动重试
func (ks *KnowledgeService) postWithSessionRetry(ctx context.Context, req *resty.Request, url string) (*resty.Response, error) {
	return ks.client.DoRequestWithSessionRetry(func() (*resty.Response, error) {
		ks.client.SetAuthCookieOnly(req)
		return req.Post(url)
	})
}

// GetWithSessionRetry 发送 GET 请求，如果 session 过期则自动重试
func (ks *KnowledgeService) GetWithSessionRetry(req *resty.Request, url string) (*resty.Response, error) {
	return ks.client.DoRequestWithSessionRetry(func() (*resty.Response, error) {
		ks.client.SetAuthCookieOnly(req)
		return req.Get(url)
	})
}

// ListKnowledgeRequest 列出知识库列表请求 (与浏览器 /api/knowledge/list 兼容)
type ListKnowledgeRequest struct {
	Filter     *KnowledgeFilter `json:"filter,omitempty"`
	Page       int              `json:"page,omitempty"`
	Size       int              `json:"size,omitempty"`
	SpaceID    string           `json:"space_id,omitempty"`
	OrderField OrderField       `json:"order_field,omitempty"`
	ProjectID  string           `json:"project_id,omitempty"`
}

// KnowledgeFilter 知识库过滤条件
type KnowledgeFilter struct {
	ScopeType  int `json:"scope_type,omitempty"`  // 范围类型
	FormatType int `json:"format_type,omitempty"` // 格式类型
}

// ListKnowledgeResponse 列出知识库列表响应
type ListKnowledgeResponse struct {
	DatasetList []Dataset `json:"dataset_list,omitempty"`
	Total       int       `json:"total,omitempty"`
	Code        int64     `json:"code,omitempty"`
	Msg         string    `json:"msg,omitempty"`
}

// ListKnowledge 列出知识库列表 (透明传输上游响应)
// POST /api/knowledge/list
func (ks *KnowledgeService) ListKnowledge(ctx context.Context, req ListKnowledgeRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	r.SetAuthToken(ks.client.APIKey)

	// 调用 Coze API 的 /v1/datasets 接口
	respPtr, err := r.Post(ks.client.BaseURL + "/v1/datasets")
	if err != nil {
		return nil, fmt.Errorf("list knowledge failed: %w", err)
	}

	// 转换响应格式以匹配浏览器格式
	result := make(map[string]interface{})
	if data, ok := resp["data"].(map[string]interface{}); ok {
		result["dataset_list"] = data["datasets"]
		result["total"] = data["total"]
	}
	result["code"] = resp["code"]
	result["msg"] = resp["msg"]

	_ = respPtr // 避免未使用警告
	return result, nil
}

// Pagination 分页配置结构体
type Pagination struct {
	CurrentPage int64  `json:"current_page,omitempty"`  // 当前页码
	TotalPages  int64  `json:"total_pages,omitempty"`   // 总页数
	NextPageURL string `json:"next_page_url,omitempty"` // 下一页URL
}

// CrawlContent 前端爬取插件内容
type CrawlContent struct {
	Title      string                       `json:"title,omitempty"`      // 标题
	Headers    []string                     `json:"headers,omitempty"`    // 表头
	Content    []map[string]string          `json:"content,omitempty"`    // 抓取的完整信息
	URL        string                       `json:"url,omitempty"`        // 抓取页面URL
	Marks      map[string]string            `json:"marks,omitempty"`      // 抓取信息的XPATH
	Tags       []string                     `json:"tags,omitempty"`       // 存储标记类型
	Pagination *Pagination                  `json:"pagination,omitempty"` // 分页配置（可选）
	SubMarks   map[string]map[string]string `json:"sub_marks,omitempty"`  // 子页面XPATH
}

// SourceInfo 多数据源信息
type SourceInfo struct {
	Source         DocumentSource `json:"source,omitempty"`           // 文档来源类型 (0=本地/飞书, 1=网页, 2=自定义)
	URI            string         `json:"uri,omitempty"`              // 文件URI路径
	TosURI         string         `json:"tos_uri,omitempty"`         // 本地/飞书文件：TOS地址
	WebID          string         `json:"web_id,omitempty"`          // weburl类型：knowledge创建的web_id
	SourceFileID   string         `json:"source_file_id,omitempty"`  // 三方源/openapi：文件ID
	DocumentSource DocumentSource `json:"document_source,omitempty"` // 文档来源类型
	CustomContent  string         `json:"custom_content,omitempty"`  // 自定义原始内容（JSON字符串）
	CrawlContent   *CrawlContent  `json:"crawl_content,omitempty"`   // 前端抓取内容（可选，指针+omitempty）
	FileBase64     string         `json:"file_base64,omitempty"`     // 本地文件：base64字符串
	FileType       string         `json:"file_type,omitempty"`       // 文件类型（如pdf）
	WebURL         string         `json:"web_url,omitempty"`         // weburl类型：原始URL
	ImagexURI      string         `json:"imagex_uri,omitempty"`      // ImageX地址（优先级高于tos_uri）
	ReviewID       string         `json:"review_id,omitempty"`       // 预切片审阅ID（字符串类型，兼容非数字场景）
}

// UpdateRule 更新规则
type UpdateRule struct {
	UpdateType     UpdateType `json:"update_type,omitempty"`     // 更新类型
	UpdateInterval int64      `json:"update_interval,omitempty"` // 更新间隔（天）
}

// TableSheet 表格Sheet信息
type TableSheet struct {
	SheetID       string `json:"sheet_id,omitempty"`        // 选中的sheet ID（字符串类型，兼容非数字）
	HeaderLineIdx string `json:"header_line_idx,omitempty"` // 表头行数（从0开始，字符串类型）
	StartLineIdx  string `json:"start_line_idx,omitempty"`  // 起始行号（从0开始，字符串类型）
}

// TabValue 标签值信息
type TabValue struct {
	Type        TabType     `json:"type,omitempty"`         // 标签值类型
	LocalInput  string      `json:"local_input,omitempty"`  // 本地默认值
	ParamSource ParamSource `json:"param_source,omitempty"` // 入参来源
	VariableRef string      `json:"variable_ref,omitempty"` // 引用variable的key
}

type DocumentBase struct {
	Name           string              `json:"name,omitempty"`            // 文档名称
	SourceInfo     *SourceInfo         `json:"source_info,omitempty"`     // 来源信息（可选）
	UpdateRule     *UpdateRule         `json:"update_rule,omitempty"`     // API类型更新配置（可选）
	TableMeta      []TableColumn       `json:"table_meta,omitempty"`      // 表格元数据（表格类型需传）
	TableSheet     *TableSheet         `json:"table_sheet,omitempty"`     // 表格解析信息（可选）
	FilterStrategy *FilterStrategy     `json:"filter_strategy,omitempty"` // 过滤策略（可选）
	Caption        string              `json:"caption,omitempty"`         // 图片人工标注描述（仅openapi）
	VolcanoTabKv   map[string]TabValue `json:"volcano_tab_kv,omitempty"`  // 火山知识库标签
}

type SinkStrategy struct {
	CheckIndex bool `json:"check_index,omitempty"` // 是否检查索引成功（可选）
}

type OpenSearchConfig struct {
	Region         string `json:"region,omitempty"`          // 地域
	InstanceID     string `json:"instance_id,omitempty"`     // 实例ID
	PublicEndpoint string `json:"public_endpoint,omitempty"` // 公网端点
	Username       string `json:"username,omitempty"`        // 用户名
	Password       string `json:"password,omitempty"`        // 密码
	InstanceName   string `json:"instance_name,omitempty"`   // 实例名称
}

type StorageStrategy struct {
	StorageLocation  StorageLocation   `json:"storage_location"`             // 存储位置（必选）
	OpenSearchConfig *OpenSearchConfig `json:"open_search_config,omitempty"` // 开放搜索配置（可选）
}

// CreateDocumentRequest 创建文件请求
type CreateDocumentRequest struct {
	DatasetID       string           `json:"dataset_id,omitempty"`       // 区分火山/coze知识库，可选
	FormatType      FormatType       `json:"format_type,omitempty"`      // 文件格式类型
	DocumentBases   []DocumentBase   `json:"document_bases,omitempty"`   // 待创建的文档信息（表格类型一次仅一个）
	ChunkStrategy   *ChunkStrategy   `json:"chunk_strategy,omitempty"`   // 切片规则（可选）
	SinkStrategy    SinkStrategy     `json:"sink_strategy,omitempty"`    // 数据落库规则
	IsAppend        bool             `json:"is_append,omitempty"`        // 是否追加内容（表格专用，text类型不可用）
	ParsingStrategy *ParsingStrategy `json:"parsing_strategy,omitempty"` // 解析策略（可选）
	IndexStrategy   *IndexStrategy   `json:"index_strategy,omitempty"`   // 索引策略（可选）
	StorageStrategy StorageStrategy  `json:"storage_strategy,omitempty"` // 存储策略
	Base            *Base            `json:"Base,omitempty"`             // 基础请求参数（可选）
}

// CreateDocumentResponse 创建文件响应
type CreateDocumentResponse struct {
	DocumentInfos []DocumentInfo `json:"document_infos,omitempty"` // 创建成功的文档信息列表
	Code          int64          `json:"code"`                      // 响应码（0是有效值）
	Msg           string         `json:"msg"`                       // 响应信息
	BaseResp      *BaseResp      `json:"BaseResp,omitempty"`       // 基础响应（必选）
}

func (ks *KnowledgeService) CreateDocumentOpen(ctx context.Context, req CreateDocumentRequest) (*CreateDocumentResponse, error) {
	var resp CreateDocumentResponse

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	r.SetAuthToken(ks.client.APIKey)
	_, err := r.Post(ks.client.BaseURL + "/open_api/knowledge/document/create")
	if err != nil {
		return nil, fmt.Errorf("create document failed: %w", err)
	}

	return &resp, nil
}

// DeleteDocumentRequest 删除文件请求
type DeleteDocumentRequest struct {
	DocumentIDs    []string `json:"document_ids,omitempty"`     // 待删除的文档ID列表
	DocumentIDsNew []string `json:"document_ids_new,omitempty"` // 火山知识库文档ID列表
	DatasetID      string   `json:"dataset_id,omitempty"`       // 区分火山/coze知识库，不传默认coze
	Base           *Base    `json:"Base,omitempty"`             // 基础请求参数（嵌套结构体，用指针避免空结构体序列化）
}

// DeleteDocumentResponse 删除文件响应
type DeleteDocumentResponse struct {
	Code     int64    `json:"code,omitempty"` // 响应码
	Msg      string   `json:"msg,omitempty"`  // 响应信息
	BaseResp BaseResp `json:"BaseResp"`       // 基础响应信息（非可选）
}

// DeleteDocumentOpen .
func (ks *KnowledgeService) DeleteDocumentOpen(ctx context.Context, req DeleteDocumentRequest) (*DeleteDocumentResponse, error) {
	var resp DeleteDocumentResponse

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	r.SetAuthToken(ks.client.APIKey)
	_, err := r.Post(ks.client.BaseURL + "/open_api/knowledge/document/delete")
	if err != nil {
		return nil, fmt.Errorf("delete document failed: %w", err)
	}

	return &resp, nil
}

// UpdateDocumentRequest 更新文档请求
type UpdateDocumentRequest struct {
	DocumentID   string         `json:"document_id,omitempty"`   // 待更新的文档ID
	Status       DocumentStatus `json:"status,omitempty"`        // 文档状态（兼容老接口）
	DocumentName string         `json:"document_name,omitempty"` // 待更新的文档名称
	UpdateRule   *UpdateRule    `json:"update_rule,omitempty"`   // web类型更新配置（可选）
	TableMeta    []TableColumn  `json:"table_meta,omitempty"`    // 表格元数据
	Base         *Base          `json:"Base,omitempty"`          // 基础请求参数（可选）
}

// UpdateDocumentResponse 更新文档响应
type UpdateDocumentResponse struct {
	DocumentInfo *DocumentInfo `json:"document_info,omitempty"` // 文档信息
	Code         int64         `json:"code,omitempty"`          // 响应码
	Msg          string        `json:"msg,omitempty"`           // 响应信息
	BaseResp     *BaseResp     `json:"BaseResp,omitempty"`      // 基础响应
}

// UpdateDocumentOpen .
func (ks *KnowledgeService) UpdateDocumentOpen(ctx context.Context, req UpdateDocumentRequest) (*UpdateDocumentResponse, error) {
	var resp UpdateDocumentResponse

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	r.SetAuthToken(ks.client.APIKey)
	_, err := r.Post(ks.client.BaseURL + "/open_api/knowledge/document/update")
	if err != nil {
		return nil, fmt.Errorf("update document failed: %w", err)
	}
	return &resp, nil
}

// ListDocumentRequest 列出文档请求 (POST /open_api/knowledge/document/list)
// 参考 coze-studio: frontend/packages/arch/idl/src/auto-generated/knowledge/namespaces/openapi.ts
type ListDocumentRequest struct {
	DatasetID   string   `json:"dataset_id"`                     // 知识库ID (必填)
	DocumentIDs []string `json:"document_ids,omitempty"`         // 文档ID列表
	Page        int      `json:"page,omitempty"`                // 页码
	Size        int      `json:"size,omitempty"`               // 每页大小
	Keyword     string   `json:"keyword,omitempty"`             // 根据名称搜索
	Base        *Base    `json:"Base,omitempty"`                // 基础请求参数 (指针类型避免空结构体)
}

type TableColumn struct {
	ID                 string     `json:"id,omitempty"`                   // 列id
	ColumnName         string     `json:"column_name,omitempty"`          // 列名
	IsSemantic         *bool      `json:"is_semantic,omitempty"`          // 是否为语义匹配列（指针避免false被omitempty省略）
	Sequence           string     `json:"sequence,omitempty"`             // 列在excel中的序号
	ColumnType         ColumnType `json:"column_type,omitempty"`          // 列类型
	ContainsEmptyValue bool       `json:"contains_empty_value,omitempty"` // 是否包含空值
	Desc               string     `json:"desc,omitempty"`                 // 描述
}

type ChunkStrategy struct {
	Separator         string        `json:"separator,omitempty"`           // 分隔符
	MaxTokens         int64         `json:"max_tokens,omitempty"`          // TS Int64 -> Go int64
	RemoveExtraSpaces bool          `json:"remove_extra_spaces,omitempty"` // 移除多余空格
	RemoveUrlsEmails  bool          `json:"remove_urls_emails,omitempty"`  // 移除URL和邮箱
	ChunkType         ChunkType     `json:"chunk_type,omitempty"`          // 分段类型（0则不使用配置）
	ContentSchema     ContentSchema `json:"content_schema,omitempty"`      // 内容模式（1=链接阅读器）
	CaptionType       CaptionType   `json:"caption_type,omitempty"`        // 图片标注类型
	Overlap           int64         `json:"overlap,omitempty"`             // 分段重叠度
	MaxLevel          int64         `json:"max_level,omitempty"`           // 最大层级数（按层级分段时生效）
	SaveTitle         bool          `json:"save_title,omitempty"`          // 保留层级标题（按层级分段时生效）
}

type FilterStrategy struct {
	FilterPage        []int64 `json:"filter_page,omitempty"`         // 过滤页数
	FilterBoxPosition []int64 `json:"filter_box_position,omitempty"` // 过滤框位置
}

type ParsingStrategy struct {
	ParsingType     ParsingType `json:"parsing_type,omitempty"`     // 解析类型
	ImageExtraction bool        `json:"image_extraction,omitempty"` // 是否开启图片元素提取（精准解析时生效）
	TableExtraction bool        `json:"table_extraction,omitempty"` // 是否开启表格元素提取（精准解析时生效）
	ImageOcr        bool        `json:"image_ocr,omitempty"`        // 是否开启图片OCR（精准解析时生效）
}

type IndexStrategy struct {
	VectorIndexing       bool   `json:"vector_indexing,omitempty"`       // 是否开启向量索引（默认true）
	KeywordIndexing      bool   `json:"keyword_indexing,omitempty"`      // 是否开启关键词索引（默认true）
	HierarchicalIndexing bool   `json:"hierarchical_indexing,omitempty"` // 是否开启分层索引
	Model                string `json:"model,omitempty"`                 // 向量模型
}

type DocumentInfo struct {
	Name       string `json:"name,omitempty"` // 可选字段
	DocumentID string `json:"document_id,omitempty"`
	/** 文件链接 */
	TosURI string `json:"tos_uri,omitempty"`
	/** 使用的bot数量 deprecated */
	BotUsedCount int64 `json:"bot_used_count,omitempty"`
	/** 创建时间 */
	CreateTime int64 `json:"create_time"` // 0是有效值，不能omitempty
	/** 更新时间 */
	UpdateTime    int64          `json:"update_time"`    // 0是有效值，不能omitempty
	CreatorID     string         `json:"creator_id,omitempty"`      // 创建人
	SliceCount    int64          `json:"slice_count"`               // 包含分段数量（0是有效值，需保留）
	Type          string         `json:"type,omitempty"`            // 文件后缀 csv, pdf 等
	Size          int64          `json:"size"`                      // 文件大小（字节数）
	CharCount     int64          `json:"char_count"`                // 字符数
	Status        DocumentStatus `json:"status"`                    // 状态（0是有效值）
	HitCount      int64          `json:"hit_count"`                 // 命中次数
	SourceType    DocumentSource `json:"source_type"`                // 来源（0是有效值）
	UpdateType    UpdateType     `json:"update_type,omitempty"`     // 更新类型
	UpdateInterval int64         `json:"update_interval,omitempty"` // 更新间隔
	FormatType    FormatType     `json:"format_type,omitempty"`     // 文件类型
	TableMeta     []TableColumn  `json:"table_meta,omitempty"`      // 表格类型元数据
	WebURL        string         `json:"web_url"`                   // url地址（空字符串是有效值）
	StatusDescript string         `json:"status_descript"`           // 状态的详细信息；如果切片失败，返回失败信息（空字符串是有效值）
	SourceFileID  string         `json:"source_file_id,omitempty"`  // 源文件ID
	IsDisconnect  bool           `json:"is_disconnect,omitempty"`   // 是否断开
	SpaceID       string         `json:"space_id,omitempty"`        // 空间ID
	/** 以下字段仅针对重构后的表格类型有用，用于前端判断
	仅针对表格类型，是否允许编辑更新频率 */
	EditableUpdateRule    bool          `json:"editable_update_rule,omitempty"`    // 表格类型：是否允许编辑更新频率
	EditableAppendContent bool          `json:"editable_append_content,omitempty"` // 仅针对表格类型：是否允许添加内容/修改表结构
	ChunkStrategy         ChunkStrategy `json:"chunk_strategy,omitempty"`         // 切片规则
	ImagexURI             string        `json:"imagex_uri,omitempty"`              // imagex存储的文件链接
	DocOutline            string        `json:"doc_outline,omitempty"`             // 层级分段文档树Json（未使用）
	/** 解析策略 */
	ParsingStrategy ParsingStrategy `json:"parsing_strategy,omitempty"` // 解析策略
	IndexStrategy   IndexStrategy   `json:"index_strategy,omitempty"`   // 索引策略
	FilterStrategy  FilterStrategy  `json:"filter_strategy,omitempty"`  // 过滤策略
	DocTreeTosURL   string          `json:"doc_tree_tos_url,omitempty"` // 层级分段文档树tos_url
	/** 预览用的原文档 tos_url */
	PreviewTosURL string `json:"preview_tos_url,omitempty"` // 预览用的原文档tos_url
	/** 预览用的原文档 tos_url */
	ReviewID      int64  `json:"review_id,omitempty"`
	DocumentIDNew string `json:"document_id_new,omitempty"` // 由于火山侧document是非数字串，新增这个字段返回string类型
}

// ListDocumentResponse 列出文档响应 (POST /open_api/knowledge/document/list)
// 参考 coze-studio: frontend/packages/arch/idl/src/auto-generated/knowledge/namespaces/openapi.ts
type ListDocumentResponse struct {
	DocumentInfos []DocumentInfo `json:"document_infos,omitempty"` // 文档信息列表
	Total         int64          `json:"total,omitempty"`          // 总数
	Code          int64          `json:"code,omitempty"`           // 响应码
	Msg           string         `json:"msg,omitempty"`            // 响应信息
	BaseResp      BaseResp       `json:"BaseResp"`                 // 基础响应 (必选)
}

// ListDocumentOpen 列出文档 (POST /open_api/knowledge/document/list)
// 参考 coze-studio: frontend/packages/arch/idl/src/auto-generated/knowledge/namespaces/openapi.ts
func (ks *KnowledgeService) ListDocumentOpen(ctx context.Context, req ListDocumentRequest) (*ListDocumentResponse, error) {
	var resp ListDocumentResponse

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	r.SetAuthToken(ks.client.APIKey)

	_, err := r.Post(ks.client.BaseURL + "/open_api/knowledge/document/list")
	if err != nil {
		return nil, fmt.Errorf("list document failed: %w", err)
	}

	return &resp, nil
}

// ========== v1/datasets 接口 ==========

// Dataset 数据集结构体
type Dataset struct {
	DatasetID            string          `json:"dataset_id,omitempty"`
	Name                 string          `json:"name,omitempty"`
	FileList             []string        `json:"file_list,omitempty"`
	AllFileSize          int64           `json:"all_file_size,omitempty"`
	BotUsedCount         int             `json:"bot_used_count,omitempty"`
	Status               DatasetStatus   `json:"status,omitempty"`
	ProcessingFileList   []string        `json:"processing_file_list,omitempty"`
	UpdateTime           int64           `json:"update_time,omitempty"`
	IconURL              string          `json:"icon_url,omitempty"`
	Description          string          `json:"description,omitempty"`
	IconURI              string          `json:"icon_uri,omitempty"`
	CanEdit              bool            `json:"can_edit,omitempty"`
	CreateTime           int64           `json:"create_time,omitempty"`
	CreatorID            string          `json:"creator_id,omitempty"`
	SpaceID              string          `json:"space_id,omitempty"`
	CreatorName          string          `json:"creator_name,omitempty"`
	AvatarURL            string          `json:"avatar_url,omitempty"`
	FailedFileList       []string        `json:"failed_file_list,omitempty"`
	FormatType           FormatType      `json:"format_type,omitempty"`
	SliceCount           int64           `json:"slice_count,omitempty"`
	HitCount             int64           `json:"hit_count,omitempty"`
	DocCount             int64           `json:"doc_count,omitempty"`
	ChunkStrategy        ChunkStrategy   `json:"chunk_strategy,omitempty"`
	ProcessingFileIDList []string        `json:"processing_file_id_list,omitempty"`
	ProjectID            string          `json:"project_id,omitempty"`
	StorageLocation      StorageLocation `json:"storage_location,omitempty"`
	DyKnowledgeID        string          `json:"dy_knowledge_id,omitempty"`
	StorageConfigID      string          `json:"storage_config_id,omitempty"`
	DyBotID              string          `json:"dy_bot_id,omitempty"`
	DatasetType          DatasetType     `json:"dataset_type,omitempty"`
	StorageConfig        *StorageConfig  `json:"storage_config,omitempty"`
}

// DatasetType 数据集类型
type DatasetType int64

const (
	DatasetType_Coze    DatasetType = 0
	DatasetType_Volcano DatasetType = 1
)

// StorageConfig 存储配置
type StorageConfig struct {
	VolcanoDatasetConfig *VolcanoDataset `json:"volcano_dataset_config,omitempty"`
}

// VolcanoDataset 火山数据集
type VolcanoDataset struct {
	ID         string               `json:"id,omitempty"`
	Name       string               `json:"name,omitempty"`
	FormatType FormatType           `json:"format_type,omitempty"`
	Link       string               `json:"link,omitempty"`
	Status     VolcanoDatasetStatus `json:"status,omitempty"`
	Desc       string               `json:"desc,omitempty"`
	Version    VolcanoDatasetType   `json:"version,omitempty"`
	TabInfo    map[string]TabValue  `json:"tab_info,omitempty"`
}

// VolcanoDatasetStatus 火山知识库状态
type VolcanoDatasetStatus int64

const (
	VolcanoDatasetStatus_Valid   VolcanoDatasetStatus = 0
	VolcanoDatasetStatus_Invalid VolcanoDatasetStatus = 1
)

// VolcanoDatasetType 火山知识库版本
type VolcanoDatasetType int64

const (
	VolcanoDatasetType_Standard VolcanoDatasetType = 1
	VolcanoDatasetType_Ultimate VolcanoDatasetType = 2
)

// CreateDatasetRequest 创建数据集请求
type CreateDatasetRequest struct {
	Name            string          `json:"name,omitempty"`
	Description     string          `json:"description,omitempty"`
	SpaceID         string          `json:"space_id,omitempty"`
	IconURI         string          `json:"icon_uri,omitempty"`
	FormatType      FormatType      `json:"format_type,omitempty"`
	BizID           string          `json:"biz_id,omitempty"`
	ProjectID       string          `json:"project_id,omitempty"`
	StorageLocation StorageLocation `json:"storage_location,omitempty"`
	Base            *Base           `json:"Base,omitempty"`
}

// CreateDatasetResponse 创建数据集响应
type CreateDatasetResponse struct {
	DatasetID string   `json:"dataset_id,omitempty"`
	Code      int64    `json:"code"`
	Msg       string   `json:"msg"`
	BaseResp  BaseResp `json:"BaseResp"`
}

// ListDatasetsRequest 列出会话请求 (OpenAPI GET /v1/datasets)
type ListDatasetsRequest struct {
	Name        string          `form:"name"`
	FormatType  FormatType     `form:"format_type"`
	PageNum     int            `form:"page_num"`
	PageSize    int            `form:"page_size"`
	SpaceID     string         `form:"space_id"`
	ProjectID   string         `form:"project_id"`
	Base        *Base          `form:"Base"`
}

// ListDatasetsResponse 列出会话响应
type ListDatasetsResponse struct {
	Data       *DatasetListData `json:"data,omitempty"`
	Code       int64            `json:"code,omitempty"`
	Msg        string           `json:"msg,omitempty"`
	BaseResp   BaseResp         `json:"BaseResp"`
}

// DatasetListData 数据集列表数据
type DatasetListData struct {
	DatasetList []Dataset `json:"dataset_list,omitempty"`
	TotalCount  int       `json:"total_count,omitempty"`
}

// RetrieveDatasetRequest 获取数据集详情请求
type RetrieveDatasetRequest struct {
	DatasetID string `json:"dataset_id,omitempty"`
	Base      *Base  `json:"Base,omitempty"`
}

// RetrieveDatasetResponse 获取数据集详情响应
type RetrieveDatasetResponse struct {
	Dataset  Dataset  `json:"dataset,omitempty"`
	Code     int64    `json:"code"`
	Msg      string   `json:"msg"`
	BaseResp BaseResp `json:"BaseResp"`
}

// UpdateDatasetRequest 更新数据集请求
type UpdateDatasetRequest struct {
	Name        string `json:"name,omitempty"`
	FileID      string `json:"file_id,omitempty"`
	Description string `json:"description,omitempty"`
	Base        *Base  `json:"Base,omitempty"`
}

// UpdateDatasetResponse 更新数据集响应
type UpdateDatasetResponse struct {
	Code     int64    `json:"code"`
	Msg      string   `json:"msg"`
	BaseResp BaseResp `json:"BaseResp"`
}

// DeleteDatasetRequest 删除数据集请求
type DeleteDatasetRequest struct {
	DatasetID string `json:"dataset_id,omitempty"`
	Base      *Base  `json:"Base,omitempty"`
}

// DeleteDatasetResponse 删除数据集响应
type DeleteDatasetResponse struct {
	Code     int64    `json:"code"`
	Msg      string   `json:"msg"`
	BaseResp BaseResp `json:"BaseResp"`
}

// CreateDataset 创建数据集
// POST /v1/datasets
func (ks *KnowledgeService) CreateDataset(ctx context.Context, req *CreateDatasetRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	_, err := ks.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ks.client.APIKey).
		SetBody(req).
		SetResult(&resp).
		Post(ks.client.BaseURL + "/v1/datasets")
	if err != nil {
		return nil, fmt.Errorf("create dataset failed: %w", err)
	}

	return resp, nil
}

// ListDatasets 列出会话（透明传输上游响应）
// GET /v1/datasets
func (ks *KnowledgeService) ListDatasets(ctx context.Context, req *ListDatasetsRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ks.client.APIKey).
		SetResult(&resp)

	if req.PageNum > 0 {
		r.SetQueryParam("page_num", fmt.Sprintf("%d", req.PageNum))
	}
	if req.PageSize > 0 {
		r.SetQueryParam("page_size", fmt.Sprintf("%d", req.PageSize))
	}
	if req.SpaceID != "" {
		r.SetQueryParam("space_id", req.SpaceID)
	}
	if req.ProjectID != "" {
		r.SetQueryParam("project_id", req.ProjectID)
	}
	if req.Name != "" {
		r.SetQueryParam("name", req.Name)
	}
	if req.FormatType != 0 {
		r.SetQueryParam("format_type", fmt.Sprintf("%d", req.FormatType))
	}

	_, err := r.Get(ks.client.BaseURL + "/v1/datasets")
	if err != nil {
		return nil, fmt.Errorf("list datasets failed: %w", err)
	}

	return resp, nil
}

// RetrieveDataset 获取数据集详情
// GET /v1/datasets/:dataset_id
func (ks *KnowledgeService) RetrieveDataset(ctx context.Context, datasetID string) (map[string]interface{}, error) {
	var resp map[string]interface{}

	_, err := ks.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ks.client.APIKey).
		SetResult(&resp).
		Get(ks.client.BaseURL + "/v1/datasets/" + datasetID)
	if err != nil {
		return nil, fmt.Errorf("retrieve dataset failed: %w", err)
	}

	return resp, nil
}

// UpdateDataset 更新数据集
// PUT /v1/datasets/:dataset_id
func (ks *KnowledgeService) UpdateDataset(ctx context.Context, datasetID string, req *UpdateDatasetRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	_, err := ks.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ks.client.APIKey).
		SetBody(req).
		SetResult(&resp).
		Put(ks.client.BaseURL + "/v1/datasets/" + datasetID)
	if err != nil {
		return nil, fmt.Errorf("update dataset failed: %w", err)
	}

	return resp, nil
}

// DeleteDataset 删除数据集
// DELETE /v1/datasets/:dataset_id
func (ks *KnowledgeService) DeleteDataset(ctx context.Context, datasetID string, req *DeleteDatasetRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ks.client.APIKey).
		SetResult(&resp)

	if req.Base != nil {
		baseJSON, _ := json.Marshal(req.Base)
		r.SetQueryParam("Base", string(baseJSON))
	}

	_, err := r.Delete(ks.client.BaseURL + "/v1/datasets/" + datasetID)
	if err != nil {
		return nil, fmt.Errorf("delete dataset failed: %w", err)
	}

	return resp, nil
}

// ========== v1/bots/:bot_id 接口 (透明传入无感转发) ==========

// OpenGetBotInfoRequest 获取Bot信息请求
// GET /v1/bots/:bot_id
type OpenGetBotInfoRequest struct {
	BotID       int64  `path:"bot_id"`        // Bot ID (必填)
	IsPublished *bool  `form:"is_published"`  // 是否获取已发布的Bot (可选)
	ConnectorID *int64 `form:"connector_id"`  // 连接器ID (可选)
	Base        *Base  `form:"Base"`          // 基础请求参数 (可选)
}

// OpenGetBotInfoResponse 获取Bot信息响应
type OpenGetBotInfoResponse struct {
	Data     *OpenAPIBotInfo `json:"data,omitempty"`
	Code     int64           `json:"code,omitempty"`
	Msg      string          `json:"msg,omitempty"`
	BaseResp *BaseResp       `json:"BaseResp,omitempty"`
}

// OpenAPIBotInfo Bot详细信息
type OpenAPIBotInfo struct {
	BotID                int64                 `json:"bot_id,string,omitempty"`
	Name                 string                `json:"name,omitempty"`
	Description          string                `json:"description,omitempty"`
	IconURL              string                `json:"icon_url,omitempty"`
	CreateTime           int64                 `json:"create_time,omitempty"`
	UpdateTime           int64                 `json:"update_time,omitempty"`
	Version              string                `json:"version,omitempty"`
	PromptInfo           *PromptInfo           `json:"prompt_info,omitempty"`
	OnboardingInfo       *OnboardingInfo       `json:"onboarding_info,omitempty"`
	BotMode              BotMode               `json:"bot_mode,omitempty"`
	ModelInfo            *ModelInfo            `json:"model_info,omitempty"`
	PluginInfoList       []*PluginInfo         `json:"plugin_info_list,omitempty"`
	Knowledge            *CommonKnowledge      `json:"knowledge,omitempty"`
	WorkflowInfoList     []*WorkflowInfo       `json:"workflow_info_list,omitempty"`
	ShortcutCommands     []*ShortcutCommandInfo `json:"shortcut_commands,omitempty"`
	DefaultUserInputType string                `json:"default_user_input_type,omitempty"`
	SuggestReplyInfo     *SuggestReplyInfo     `json:"suggest_reply_info,omitempty"`
	BackgroundImageInfo  *BackgroundImageInfo  `json:"background_image_info,omitempty"`
	Variables            []*Variable           `json:"variables,omitempty"`
}

// PromptInfo 提示词信息
type PromptInfo struct {
	Prompt string `json:"prompt,omitempty"`
}

// OnboardingInfo 开场白信息
type OnboardingInfo struct {
	Prompt string `json:"prompt,omitempty"`
}

// ModelInfo 模型信息
type ModelInfo struct {
	ModelID   int64  `json:"model_id,string,omitempty"`
	ModelIDStr string `json:"model_id_str,omitempty"`
	ModelName string `json:"model_name,omitempty"`
}

// PluginInfo 插件信息
type PluginInfo struct {
	PluginID   int64  `json:"plugin_id,string,omitempty"`
	Name       string `json:"name,omitempty"`
	APIVersion string `json:"api_version,omitempty"`
}

// CommonKnowledge 知识库信息
type CommonKnowledge struct {
	KnowledgeInfos []*KnowledgeInfo `json:"knowledge_infos,omitempty"`
}

// KnowledgeInfo 知识库详情
type KnowledgeInfo struct {
	KnowledgeID int64  `json:"knowledge_id,string,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

// WorkflowInfo 工作流信息
type WorkflowInfo struct {
	WorkflowID int64  `json:"workflow_id,string,omitempty"`
	Name       string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

// ShortcutCommandInfo 快捷指令信息
type ShortcutCommandInfo struct {
	CommandID   int64  `json:"command_id,string,omitempty"`
	Name        string `json:"name,omitempty"`
	Command     string `json:"command,omitempty"`
	Description string `json:"description,omitempty"`
}

// SuggestReplyInfo 建议回复信息
type SuggestReplyInfo struct {
	Questions []string `json:"questions,omitempty"`
}

// BackgroundImageInfo 背景图信息
type BackgroundImageInfo struct {
	ImageURL string `json:"image_url,omitempty"`
}

// Variable 变量信息
type Variable struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// OpenGetBotInfo 获取Bot详情 (透明传入无感转发)
// GET /v1/bots/:bot_id
func (ks *KnowledgeService) OpenGetBotInfo(ctx context.Context, req *OpenGetBotInfoRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetAuthToken(ks.client.APIKey).
		SetResult(&resp)

	if req.IsPublished != nil {
		r.SetQueryParam("is_published", fmt.Sprintf("%t", *req.IsPublished))
	}
	if req.ConnectorID != nil && *req.ConnectorID != 0 {
		r.SetQueryParam("connector_id", fmt.Sprintf("%d", *req.ConnectorID))
	}

	_, err := r.Get(ks.client.BaseURL + "/v1/bots/" + fmt.Sprintf("%d", req.BotID))
	if err != nil {
		return nil, fmt.Errorf("get bot info failed: %w", err)
	}

	return resp, nil
}

// ========== /api/knowledge/* 接口 (session_key cookie 认证) ==========

// ListDocumentRequest 列出文档请求 (POST /api/knowledge/document/list)
type ListDocumentApiRequest struct {
	DatasetID   string   `json:"dataset_id"`    // 知识库ID (必填)
	DocumentIDs []string `json:"document_ids,omitempty"` // 文档ID列表
	Page        *int64   `json:"page,omitempty"` // 页码
	Size        *int64   `json:"size,omitempty"` // 每页大小
	Keyword     *string  `json:"keyword,omitempty"` // 根据名称搜索
	Base        *Base    `json:"Base,omitempty"`
}

// ListDocumentApi 列出文档 (POST /api/knowledge/document/list)
func (ks *KnowledgeService) ListDocumentApi(ctx context.Context, req ListDocumentApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthHeadersWithCookie(r)

	_, err := r.Post(ks.client.BaseURL + "/api/knowledge/document/list")
	if err != nil {
		return nil, fmt.Errorf("list document failed: %w", err)
	}

	return resp, nil
}

// ListSliceRequest 列出切片请求 (POST /api/knowledge/slice/list)
type ListSliceApiRequest struct {
	DocumentID *int64  `json:"document_id,omitempty"` // 文档ID
	Sequence   *int64  `json:"sequence,omitempty"`    // 序列号
	Keyword    *string `json:"keyword,omitempty"`     // 关键词搜索
	DatasetID  *int64  `json:"dataset_id,omitempty"`  // 知识库ID
	PageSize   int64   `json:"page_size"`  // 每页大小 (必填)
	Base       *Base   `json:"Base,omitempty"`
}

// ListSliceApi 列出切片 (POST /api/knowledge/slice/list)
func (ks *KnowledgeService) ListSliceApi(ctx context.Context, req ListSliceApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthHeadersWithCookie(r)

	_, err := r.Post(ks.client.BaseURL + "/api/knowledge/slice/list")
	if err != nil {
		return nil, fmt.Errorf("list slice failed: %w", err)
	}

	return resp, nil
}

// DatasetDetailRequest 获取知识库详情请求 (POST /api/knowledge/detail)
type DatasetDetailApiRequest struct {
	DatasetIDs []string `json:"dataset_ids"`                    // 知识库ID列表 (必填)
	SpaceID    int64    `json:"space_id,string"`              // Space ID (必填)
	ProjectID  int64    `json:"project_id,string,omitempty"`  // 项目ID (可选)
	Base       *Base    `json:"Base,omitempty"`
}

// DatasetDetailApi 获取知识库详情 (POST /api/knowledge/detail)
func (ks *KnowledgeService) DatasetDetailApi(ctx context.Context, req DatasetDetailApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthCookieOnly(r)

	httpResp, err := ks.postWithSessionRetry(ctx, r, ks.client.BaseURL+"/api/knowledge/detail")
	if err != nil {
		return nil, fmt.Errorf("get dataset detail failed: %w", err)
	}
	if httpResp.StatusCode() >= 400 {
		return nil, fmt.Errorf("get dataset detail failed: status=%d, body=%s", httpResp.StatusCode(), string(httpResp.Body()))
	}

	return resp, nil
}

// ReviewInput 审核输入
type ReviewInput struct {
	DocumentName string `json:"document_name"` // 文档名称
	DocumentType string `json:"document_type"` // 文档类型
	TosURI       string `json:"tos_uri"`       // TOS URI
	DocumentID   *int64 `json:"document_id,omitempty"` // 文档ID
}

// CreateDocumentReviewRequest 创建文档审核请求 (POST /api/knowledge/review/create)
type CreateDocumentReviewApiRequest struct {
	DatasetID       string          `json:"dataset_id"`        // 知识库ID (必填)
	Reviews         []*ReviewInput `json:"reviews"`           // 审核列表 (必填)
	ChunkStrategy   *ChunkStrategy `json:"chunk_strategy,omitempty"`   // 切片策略
	ParsingStrategy *ParsingStrategy `json:"parsing_strategy,omitempty"` // 解析策略
	Base            *Base          `json:"Base,omitempty"`
}

// CreateDocumentReviewApi 创建文档审核 (POST /api/knowledge/review/create)
func (ks *KnowledgeService) CreateDocumentReviewApi(ctx context.Context, req CreateDocumentReviewApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthCookieOnly(r)

	httpResp, err := ks.postWithSessionRetry(ctx, r, ks.client.BaseURL+"/api/knowledge/review/create")
	if err != nil {
		return nil, fmt.Errorf("create document review failed: %w", err)
	}
	if httpResp.StatusCode() >= 400 {
		return nil, fmt.Errorf("create document review failed: status=%d, body=%s", httpResp.StatusCode(), string(httpResp.Body()))
	}

	return resp, nil
}

// MGetDocumentReviewRequest 批量获取文档审核请求 (POST /api/knowledge/review/mget)
type MGetDocumentReviewApiRequest struct {
	DatasetID  string   `json:"dataset_id"`  // 知识库ID (必填，大数字用字符串传递)
	ReviewIDs  []string `json:"review_ids"`  // 审核ID列表 (必填)
	Base       *Base   `json:"Base,omitempty"`
}

// MGetDocumentReviewApi 批量获取文档审核 (POST /api/knowledge/review/mget)
func (ks *KnowledgeService) MGetDocumentReviewApi(ctx context.Context, req MGetDocumentReviewApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthCookieOnly(r)

	httpResp, err := ks.postWithSessionRetry(ctx, r, ks.client.BaseURL+"/api/knowledge/review/mget")
	if err != nil {
		return nil, fmt.Errorf("mget document review failed: %w", err)
	}
	if httpResp.StatusCode() >= 400 {
		return nil, fmt.Errorf("mget document review failed: status=%d, body=%s", httpResp.StatusCode(), string(httpResp.Body()))
	}

	return resp, nil
}

// SaveDocumentReviewRequest 保存文档审核请求 (POST /api/knowledge/review/save)
type SaveDocumentReviewApiRequest struct {
	DatasetID   string `json:"dataset_id"`   // 知识库ID (必填)
	ReviewID    string `json:"review_id"`    // 审核ID (必填)
	DocTreeJSON string `json:"doc_tree_json"` // 文档树JSON (必填)
	Base       *Base  `json:"Base,omitempty"`
}

// SaveDocumentReviewApi 保存文档审核 (POST /api/knowledge/review/save)
func (ks *KnowledgeService) SaveDocumentReviewApi(ctx context.Context, req SaveDocumentReviewApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthHeadersWithCookie(r)

	_, err := r.Post(ks.client.BaseURL + "/api/knowledge/review/save")
	if err != nil {
		return nil, fmt.Errorf("save document review failed: %w", err)
	}

	return resp, nil
}

// ========== /api/bot/* 接口 (session_key cookie 认证) ==========

// CommonFileInfo 文件头信息
type CommonFileInfo struct {
	FileType string     `json:"file_type"`  // 文件类型/后缀
	BizType  FileBizType `json:"biz_type"` // 业务类型
}

// FileBizType 文件业务类型
type FileBizType int64

const (
	FileBizTypeUnknown FileBizType = 0
	FileBizTypeBot     FileBizType = 1
)

// UploadFileData 上传文件返回数据
type UploadFileData struct {
	UploadURL string `json:"upload_url,omitempty"` // 上传URL
	UploadURI string `json:"upload_uri,omitempty"` // 上传URI
}

// UploadFileResponse 上传文件响应
type UploadFileResponse struct {
	Code int64           `json:"code"`
	Msg  string          `json:"msg"`
	Data *UploadFileData `json:"data,omitempty"`
}

// UploadFileApiRequest 上传文件请求 (POST /api/bot/upload_file)
type UploadFileApiRequest struct {
	FileHead *CommonFileInfo `json:"file_head"` // 文件头信息
	Data     string          `json:"data"`     // Base64编码的文件内容
}

// UploadFileApi 上传文件 (POST /api/bot/upload_file)
func (ks *KnowledgeService) UploadFileApi(ctx context.Context, req UploadFileApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthHeadersWithCookie(r)

	_, err := r.Post(ks.client.BaseURL + "/api/bot/upload_file")
	if err != nil {
		return nil, fmt.Errorf("upload file failed: %w", err)
	}

	return resp, nil
}

// ========== /api/knowledge/document/* 接口 (session_key cookie 认证) ==========

// CreateDocumentApiRequest 创建文档请求 (POST /api/knowledge/document/create)
type CreateDocumentApiRequest struct {
	DatasetID        string             `json:"dataset_id"`         // 知识库ID (必填)
	FormatType      *FormatType        `json:"format_type,omitempty"` // 文档格式类型
	DocumentBases   []*DocumentBase    `json:"document_bases,omitempty"` // 文档信息列表
	ChunkStrategy   *ChunkStrategy     `json:"chunk_strategy,omitempty"` // 分片策略
	SinkStrategy    *SinkStrategy      `json:"sink_strategy,omitempty"`  // 存储策略
	IsAppend        bool               `json:"is_append,omitempty"`   // 是否追加
	ParsingStrategy *ParsingStrategy   `json:"parsing_strategy,omitempty"` // 解析策略
	IndexStrategy   *IndexStrategy     `json:"index_strategy,omitempty"`  // 索引策略
	StorageStrategy *StorageStrategy   `json:"storage_strategy,omitempty"` // 存储策略
}

// CreateDocumentApi 创建文档 (POST /api/knowledge/document/create)
func (ks *KnowledgeService) CreateDocumentApi(ctx context.Context, req CreateDocumentApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthHeadersWithCookie(r)

	_, err := r.Post(ks.client.BaseURL + "/api/knowledge/document/create")
	if err != nil {
		return nil, fmt.Errorf("create document failed: %w", err)
	}

	return resp, nil
}

// GetDocumentProgressApiRequest 获取文档进度请求 (POST /api/knowledge/document/progress/get)
type GetDocumentProgressApiRequest struct {
	DocumentIDs []string `json:"document_ids"` // 文档ID列表 (大数字用字符串传递)
}

// GetDocumentProgressApi 获取文档处理进度 (POST /api/knowledge/document/progress/get)
func (ks *KnowledgeService) GetDocumentProgressApi(ctx context.Context, req GetDocumentProgressApiRequest) (map[string]interface{}, error) {
	var resp map[string]interface{}

	r := ks.client.Client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&resp)
	ks.client.SetAuthCookieOnly(r)

	httpResp, err := ks.postWithSessionRetry(ctx, r, ks.client.BaseURL+"/api/knowledge/document/progress/get")
	if err != nil {
		return nil, fmt.Errorf("get document progress failed: %w", err)
	}
	if httpResp.StatusCode() >= 400 {
		return nil, fmt.Errorf("get document progress failed: status=%d, body=%s", httpResp.StatusCode(), string(httpResp.Body()))
	}

	return resp, nil
}
