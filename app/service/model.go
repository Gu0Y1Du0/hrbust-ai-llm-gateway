package service

// type
type FormatType int64

const (
	// Text
	FormatType_Text FormatType = 0
	// table
	FormatType_Table FormatType = 1
	// image
	FormatType_Image FormatType = 2
	// database
	FormatType_Database FormatType = 3
)

type Scene int64

const (
	Scene_Default  Scene = 0
	Scene_Explore  Scene = 1
	Scene_BotStore Scene = 2
	Scene_CozeHome Scene = 3
	// debugging
	Scene_Playground Scene = 4
	// evaluation platform
	Scene_Evaluation Scene = 5
	Scene_AgentAPP   Scene = 6
	// Prompt optimization
	Scene_PromptOptimize Scene = 7
	// Createbot's nl2bot features
	Scene_GenerateAgentInfo Scene = 8
	// openapi
	Scene_SceneOpenApi Scene = 9
	// workflow
	Scene_SceneWorkflow Scene = 50
)

type LoadDirection int64

const (
	LoadDirection_Unknown LoadDirection = 0
	LoadDirection_Prev    LoadDirection = 1
	LoadDirection_Next    LoadDirection = 2
)

type MsgParticipantType int64

const (
	MsgParticipantType_Bot  MsgParticipantType = 1
	MsgParticipantType_User MsgParticipantType = 2
)

// Enumeration following copilot definition
type ChatMessageMetaType int64

const (
	// Compatible value
	ChatMessageMetaType_Default_0 ChatMessageMetaType = 0
	// End-to-side direct replacement
	ChatMessageMetaType_Replaceable ChatMessageMetaType = 1
	// insert reference
	ChatMessageMetaType_Insertable ChatMessageMetaType = 2
	// document citation
	ChatMessageMetaType_DocumentRef ChatMessageMetaType = 3
	// Knowledge Base Reference Card
	ChatMessageMetaType_KnowledgeCard ChatMessageMetaType = 4
	// The embedded multimedia information is only used by Alice for the end. Because full link multiplexing uses this field, it has been changed here.
	ChatMessageMetaType_EmbeddedMultimedia ChatMessageMetaType = 100
)

type DatasetStatus int64

const (
	DatasetStatus_DatasetProcessing DatasetStatus = 0
	DatasetStatus_DatasetReady      DatasetStatus = 1
	// soft delete
	DatasetStatus_DatasetDeleted DatasetStatus = 2
	// Do not enable
	DatasetStatus_DatasetForbid DatasetStatus = 3
	DatasetStatus_DatasetFailed DatasetStatus = 9
)

type ChunkType int64

const (
	ChunkType_DefaultChunk ChunkType = 0
	ChunkType_CustomChunk  ChunkType = 1
	ChunkType_LevelChunk   ChunkType = 2
)

type CaptionType int64

const (
	// intelligent annotation
	CaptionType_Auto CaptionType = 0
	// manual annotation
	CaptionType_Manual CaptionType = 1
)

type DatasetSource int64

const (
	DatasetSource_SourceSelf    DatasetSource = 1
	DatasetSource_SourceExplore DatasetSource = 2
)

type DatasetScopeType int64

const (
	DatasetScopeType_ScopeAll  DatasetScopeType = 1
	DatasetScopeType_ScopeSelf DatasetScopeType = 2
)

// sort field
type OrderField int64

const (
	OrderField_CreateTime OrderField = 1
	OrderField_UpdateTime OrderField = 2
)

// OrderType
type OrderType int64

const (
	OrderType_Desc OrderType = 1
	OrderType_Asc  OrderType = 2
)

type DocumentSource int64

const (
	DocumentSource_Document DocumentSource = 0 // 本地/飞书文件上传 (tos_uri)
	DocumentSource_WebURL  DocumentSource = 1 // 网页URL (web_id)
	DocumentSource_Custom   DocumentSource = 2 // 自定义原始内容 (custom_content)
	DocumentSource_Google   DocumentSource = 3 // Google三方源 (source_file_id)
	DocumentSource_Notion   DocumentSource = 4 // Notion三方源 (source_file_id)
	DocumentSource_Feishu   DocumentSource = 5 // 飞书 (tos_uri)
	DocumentSource_OpenAPI  DocumentSource = 6 // OpenAPI上传 (source_file_id)
)

type ColumnType int64

const (
	ColumnType_Unknown ColumnType = 0
	// Text
	ColumnType_Text ColumnType = 1
	// number
	ColumnType_Number ColumnType = 2
	// time
	ColumnType_Date ColumnType = 3
	// float
	ColumnType_Float ColumnType = 4
	// bool
	ColumnType_Boolean ColumnType = 5
	// picture
	ColumnType_Image ColumnType = 6
)

type ParsingType int64

const (
	// fast parse
	ParsingType_FastParsing ParsingType = 0
	// accurate analysis
	ParsingType_AccurateParsing ParsingType = 1
)

type DocumentStatus int64

const (
	// Uploading
	DocumentStatus_Processing DocumentStatus = 0
	// take effect
	DocumentStatus_Enable DocumentStatus = 1
	// failure
	DocumentStatus_Disable DocumentStatus = 2
	// delete
	DocumentStatus_Deleted DocumentStatus = 3
	// In rescaling, the caller is not aware of the state
	DocumentStatus_Resegment DocumentStatus = 4
	// Refreshing (will be deleted after successful refresh)
	DocumentStatus_Refreshing DocumentStatus = 5
	// fail
	DocumentStatus_Failed DocumentStatus = 9
)

// UpdateType 更新类型
type UpdateType int64

const (
	NoUpdate UpdateType = 0
	Cover    UpdateType = 1
	Append   UpdateType = 2
)

// ContentSchema 链接阅读器
type ContentSchema int64

const (
	DefaultSchema    ContentSchema = 0
	LinkReaderSchema ContentSchema = 1
)

// StorageLocation .
type StorageLocation int64

const (
	Default    StorageLocation = 0
	OpenSearch StorageLocation = 1
	Douyin     StorageLocation = 2
)

// TabType .
type TabType int64

const (
	ListString TabType = 1 // list<string>
	String     TabType = 2 // string
	Integer    TabType = 3 // int64
	Float      TabType = 4 // float32
	Boolean    TabType = 5 // bool
)

type ParamSource int64

const (
	ParamSourceInput    ParamSource = 0 // 默认用户输入
	ParamSourceVariable ParamSource = 1 // 引用变量
)

type WorkflowRunMode int64

const (
	Sync   WorkflowRunMode = 0
	Stream WorkflowRunMode = 1
	Async  WorkflowRunMode = 2
)

type InterruptType int64 // 这个枚举需要与plugin的PluginInterruptType对齐

const (
	LocalPlugin  InterruptType = 1
	Question     InterruptType = 2
	RequireInfos InterruptType = 3
	SceneChat    InterruptType = 4
	Input        InterruptType = 5
	OauthPlugin  InterruptType = 7
)

// BotMode bot类型 (单Agent或多Agent)
type BotMode int64

const (
	BotMode_SingleAgent BotMode = 1 // 单Agent
	BotMode_MultiAgent  BotMode = 2 // 多Agent
)

type TrafficEnv struct {
	Open bool   `thrift:"Open,1" form:"Open" json:"Open" query:"Open"`
	Env  string `thrift:"Env,2" form:"Env" json:"Env" query:"Env"`
}

type Base struct {
	LogID      string            `thrift:"LogID,1" form:"LogID" json:"LogID" query:"LogID"`
	Caller     string            `thrift:"Caller,2" form:"Caller" json:"Caller" query:"Caller"`
	Addr       string            `thrift:"Addr,3" form:"Addr" json:"Addr" query:"Addr"`
	Client     string            `thrift:"Client,4" form:"Client" json:"Client" query:"Client"`
	TrafficEnv *TrafficEnv       `thrift:"TrafficEnv,5,optional" form:"TrafficEnv" json:"TrafficEnv,omitempty" query:"TrafficEnv"`
	Extra      map[string]string `thrift:"Extra,6,optional" form:"Extra" json:"Extra,omitempty" query:"Extra"`
}

type BaseResp struct {
	StatusMessage string            `thrift:"StatusMessage,1" form:"StatusMessage" json:"StatusMessage" query:"StatusMessage"`
	StatusCode    int32             `thrift:"StatusCode,2" form:"StatusCode" json:"StatusCode" query:"StatusCode"`
	Extra         map[string]string `thrift:"Extra,3,optional" form:"Extra" json:"Extra,omitempty" query:"Extra"`
}
