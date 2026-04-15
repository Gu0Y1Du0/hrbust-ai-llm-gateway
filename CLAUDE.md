# Hrbust AI LLM Gateway

## 项目概述

一个基于 Go + Hertz (CloudWeGo) 框架构建的 AI LLM 网关服务，作为 Coze API 平台的前置代理层，提供统一的 API 路由、数据格式转换和 OpenAI 兼容接口。

## 技术栈

- **框架**: CloudWeGo Hertz (高性能 Go HTTP 框架)
- **HTTP 客户端**: go-resty/resty/v2
- **配置**: YAML 配置文件 + 环境变量覆盖
- **语言**: Go 1.25+

## 核心架构

```
用户请求 → Gateway (Hertz) → Service Layer → Coze API
```

### 认证模式

网关支持两种认证模式（与 coze-studio 前端兼容）：

**API Key 模式** (用于 OpenAPI 调用):
- 前端请求无 Authorization header
- 网关持有 `API_KEY`，自动注入 `Bearer <token>` 到上游请求

**用户态模式** (用于 Web UI 调用):
- 前端请求无认证头/cookie
- 网关通过 `/passport/*` 接口管理用户会话
- 转发请求时自动注入 `session_key` cookie 到上游请求

| 接口 | 方法 | 说明 |
|------|------|------|
| `/passport/web/email/login/` | POST | 用户登录 |
| `/passport/web/email/register/v2/` | POST | 用户注册 |
| `/passport/web/logout/` | GET | 用户登出 |
| `/passport/account/info/v2/` | POST | 获取账户信息 |

### 服务层 (Service Layer)

| 服务 | 职责 |
|------|------|
| `AgentRunService` | Agent 运行管理 |
| `ConversationService` | 会话管理 (创建/列表/清空) |
| `MessageService` | 消息处理 |
| `UploadService` | 文件上传 |
| `WorkflowService` | Coze 工作流执行 |
| `KnowledgeService` | 知识库/数据集/文档管理 |
| `OpenAIService` | OpenAI 兼容接口 |
| `UserService` | 用户认证 (登录/注册/登出) |

### 核心客户端

`CozeAPIClient`: 封装与 Coze API 的通信逻辑，包括：
- HTTP 传输层配置 (连接池、超时、重试)
- 认证头设置
- 通用错误处理

## API 路由结构

### `/api/knowledge` 路由 (session_key cookie 认证)

| 路由 | 方法 | 说明 |
|------|------|------|
| `/api/knowledge/list` | POST | 知识库列表 |
| `/api/knowledge/detail` | POST | 知识库详情 |
| `/api/knowledge/document/list` | POST | 文档列表 |
| `/api/knowledge/document/create` | POST | 创建文档 |
| `/api/knowledge/document/progress/get` | POST | 获取文档处理进度 |
| `/api/knowledge/slice/list` | POST | 切片列表 |
| `/api/knowledge/review/create` | POST | 创建文档审核 |
| `/api/knowledge/review/mget` | POST | 批量获取文档审核 |
| `/api/knowledge/review/save` | POST | 保存文档审核 |
| `/api/bot/upload_file` | POST | Bot 文件上传 |

### `/v1` 路由 (API Key 认证)

| 路由 | 方法 | 说明 |
|------|------|------|
| `/v1/files/upload` | POST | 文件上传 |
| `/v1/datasets` | POST | 创建数据集 |
| `/v1/datasets` | GET | 列表数据集 |
| `/v1/datasets/:dataset_id` | GET | 获取数据集详情 |
| `/v1/datasets/:dataset_id` | PUT | 更新数据集 |
| `/v1/datasets/:dataset_id` | DELETE | 删除数据集 |
| `/v1/bots/:bot_id` | GET | Bot 信息查询 |
| `/v1/conversations/create` | POST | 创建会话 |
| `/v1/conversations` | GET | 列表会话 |
| `/v1/conversations/:conversation_id/clear` | POST | 清空会话 |
| `/v1/conversation/message/list` | POST | 消息列表 |
| `/v1/chat/completions` | POST | OpenAI 兼容聊天接口 |
| `/v1/models` | GET | OpenAI 兼容模型列表 |

### `/open_api/knowledge/document` 路由 (API Key 认证)

| 路由 | 方法 | 说明 |
|------|------|------|
| `/open_api/knowledge/document/create` | POST | 创建文档 |
| `/open_api/knowledge/document/delete` | POST | 删除文档 |
| `/open_api/knowledge/document/update` | POST | 更新文档 |
| `/open_api/knowledge/document/list` | POST | 文档列表 |

### 其他路由

| 路由 | 方法 | 说明 |
|------|------|------|
| `/workflow/chat` | POST | 工作流执行 |
| `/workflow/run` | POST | 运行工作流 |
| `/workflow/stream_run` | POST | 流式运行工作流 |
| `/workflow/stream_resume` | POST | 恢复流式工作流 |
| `/workflow/get_run_history` | GET | 获取工作流运行历史 |
| `/v3/chat` | POST | V3 版本聊天 |
| `/v3/chat/cancel` | POST | 取消 V3 聊天 |
| `/api/passport/web/email/login/` | POST | 用户登录 |
| `/api/passport/web/email/register/v2/` | POST | 用户注册 |
| `/api/passport/web/logout/` | GET | 用户登出 |
| `/api/passport/account/info/v2/` | POST | 获取账户信息 |

## 配置管理

配置文件: `config.yaml`

支持环境变量覆盖:
- `COZE_API_BASE_URL`, `COZE_API_KEY`, `COZE_TIMEOUT`, `COZE_MAX_RETRIES`
- `COZE_RATE_LIMIT_RPS`, `COZE_RATE_LIMIT_BURST`
- `GATEWAY_LISTEN_ADDRESS`, `GATEWAY_CORS_ORIGINS`, `GATEWAY_CORS_METHODS`
- `COZE_AUTH_BASE_URL`, `COZE_AUTH_USERNAME`, `COZE_AUTH_PASSWORD` (用户认证)

## 知识库服务特性

- **数据集管理**: 创建/列表/详情/更新/删除
- **文档管理**: 支持多种来源 (本地文件/网页/飞书/自定义)
- **切片策略**: 可配置分隔符、Token 限制、内容模式等
- **解析策略**: 精准解析、图片/表格提取、OCR
- **索引策略**: 向量索引、关键词索引、分层索引
- **存储策略**: 支持 OpenSearch 等存储后端

## 中间件

- `RecoveryMiddleware`:  panic 恢复
- `LoggerMiddleware`: 请求日志
- `CORSMiddleware`: 跨域支持

## 项目结构

```
app/
├── api/          # HTTP 处理器和路由注册
├── core/         # 核心客户端和配置
├── middleware/   # 中间件
├── service/      # 业务服务层
└── main.go       # 应用入口
```
