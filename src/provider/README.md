# provider · 工作云服务端

量潮办公云的服务端（Go），按《量潮知识工作规范》的领域模型提供工作区、表单与对话 API。当前实现工作区与产物读写、表单定义与表格记录管理、公开填写接口（`/forms` 与 `/public/forms/*`）、面向 qtcloud-provider 的 assistant 会话接口，以及与 qtcloud-provider 同款的 `/chat*` 对话接口（本服务自存对话与消息历史）；工作区对话能力包括组装工作区上下文、同步产物到 Agent 沙箱、调用 qtcloud-pi 并透传 SSE、列出并写回产物变更。数据落本地文件或 OSS，只依赖标准库与阿里云 OSS SDK。

## 运行

```bash
# 开发：file 驱动
LISTEN_ADDR=:8080 \
QTCLOUD_WORK_STORE_DRIVER=file \
QTCLOUD_WORK_STORE_PATH=data \
QTCLOUD_WORK_AUTH_JWKS_URL=https://api.quanttide.com/qtcloud-auth/jwks \
QTCLOUD_PI_BASE_URL=https://<qtcloud-pi-fc-intranet-url> \
go run ./cmd/server

# 生产：oss 驱动
LISTEN_ADDR=:8080 \
QTCLOUD_WORK_STORE_DRIVER=oss \
QTCLOUD_WORK_STORE_PATH=qtcloud-work-provider \
QTCLOUD_WORK_OSS_ENDPOINT=oss-cn-hangzhou.aliyuncs.com \
QTCLOUD_WORK_OSS_ACCESS_KEY_ID=... \
QTCLOUD_WORK_OSS_ACCESS_KEY_SECRET=... \
QTCLOUD_WORK_AUTH_JWKS_URL=https://api.quanttide.com/qtcloud-auth/jwks \
QTCLOUD_PI_BASE_URL=... \
go run ./cmd/server
```

| 环境变量 | 默认 | 用途 |
|:---------|:-----|:-----|
| `LISTEN_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_WORK_STORE_DRIVER` | `file` | 存储驱动：`file` 或 `oss` |
| `QTCLOUD_WORK_STORE_PATH` | `data`（file）/ 必填（oss） | file 驱动是本地目录，oss 驱动是桶名 |
| `QTCLOUD_WORK_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | oss 驱动端点 |
| `QTCLOUD_WORK_OSS_ACCESS_KEY_ID` / `_SECRET` | 无 | oss 驱动凭据 |
| `QTCLOUD_WORK_AUTH_JWKS_URL` | 无 | 身份云 JWKS 地址，用于验服务 JWT；与 `QTCLOUD_WORK_AUTH_PUBLIC_KEY` / `QTCLOUD_WORK_AUTH_PUBLIC_KEY_FILE`（静态 PEM）三选一 |
| `QTCLOUD_WORK_AUTH_ISSUER` / `QTCLOUD_WORK_AUTH_AUDIENCE` / `QTCLOUD_WORK_AUTH_SCOPE` | `https://api.quanttide.com/qtcloud-auth` / `qtcloud-work` / `work:provider` | 服务令牌的 `iss` / `aud` / 必含 scope |
| `QTCLOUD_WORK_TOKEN` | 无 | **已弃用**。过渡期静态令牌，调用方放在 `X-Qtcloud-Work-Token` 头；未配任何凭据时不挂载工作区、表单、assistant 与 chat 管理路由（公开填写接口 `/public/forms/*` 仍挂载） |
| `QTCLOUD_WORK_PUBLIC_BASE_URL` | `https://lite.work.cloud.quanttide.com` | 公开填写链接的基址；表单 `link` = `<基址>/form/<填写令牌>` |
| `QTCLOUD_PI_BASE_URL` | 无 | qtcloud-pi 服务内网基址（FC 内网 HTTP 触发器）；为空时只挂载工作区、表单与公开填写接口，assistant 与 chat 接口不启用 |
| `QTCLOUD_PI_CREATE_TIMEOUT_SECONDS` | `180` | 创建 Agent 超时（秒） |
| `QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS` | `30` | 普通 Pi 请求超时（秒），SSE 消息不受此限制 |

## 接口

`/healthz` 与 `/public/forms/*` 公开；其余接口须带 `Authorization: Bearer <qtcloud-auth 服务 JWT>`（scope `work:provider`，audience `qtcloud-work`）；过渡期仍接受 `X-Qtcloud-Work-Token`。管理接口凭据缺失或无效回 `401`，scope 不足回 `403`；公开填写接口不校验服务 JWT，以填写令牌作为访问凭据。请求体上限 1 MiB，公开附件上传上限 16 MiB。

| 方法 | 路径 | 行为 |
|:-----|:-----|:-----|
| GET | `/healthz` | 健康检查：`{"status":"ok","driver":"file\|oss"}` |
| GET | `/workspaces` | 列出工作区，按 `name` 升序 |
| POST | `/workspaces` | 创建工作区：请求体 `name`、`title`（必填）、`description`（可选）；`id`、`created_at`、`updated_at` 由服务端生成；重名回 `409` |
| GET | `/workspaces/{workspace}` | 读取一个工作区 |
| PATCH | `/workspaces/{workspace}` | 更新 `title` 或 `description`；`name` 不可改 |
| DELETE | `/workspaces/{workspace}` | 删除工作区及其下全部产物 |
| GET | `/workspaces/{workspace}/categories` | 列出工作区内的类别（由产物目录推导），按名称升序 |
| GET | `/workspaces/{workspace}/categories/{category}/artifacts` | 列出类别下的产物元信息 `{name, size, etag, updated_at}` |
| GET | `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}` | 读取产物正文；响应头带 `ETag` 与 `Last-Modified` |
| PUT | `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}` | 写入产物正文（最大 16 MiB），支持 `If-Match` 乐观锁；冲突回 `409` |
| DELETE | `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}` | 删除产物（幂等，回 `204`） |
| POST | `/assistant/sessions/{sessionId}/messages` | 发送消息：请求体 `message`（必填）与可选 `workspace`；工作区产物同步到 Agent 沙箱 `workspaces/{workspace}/categories/{category}/artifacts/{artifact}` 并注入资料清单（不含正文），成功透传 SSE |
| DELETE | `/assistant/sessions/{sessionId}` | 释放会话对应的 Agent 并删除会话状态；会话不存在也回 `204` |
| GET | `/assistant/sessions/{sessionId}/workspace/changes?workspace={workspace}` | 对比 Agent 沙箱文件与工作区产物，列出 `create` / `update` / `delete` 变更；Agent 过期返回 `404 not_found` 并清理会话里的 Agent 标识 |
| POST | `/assistant/sessions/{sessionId}/workspace/apply` | 请求体 `{"workspace":"…"}`，把沙箱变更写回工作区产物（单产物上限 16 MiB），返回 `{workspace, applied, changes}`；Agent 过期返回 `404 not_found` 并清理会话里的 Agent 标识 |
| POST | `/chat` | 创建对话：请求体可空或 `{"title":"…"}`（上限 200 字符）；返回 `201` 对话对象 `{id, title, createdAt, updatedAt}`；`title` 省略时由首条消息生成 |
| GET | `/chat` | 列出对话 `{conversations:[…]}`，按 `updatedAt` 倒序 |
| GET | `/chat/{conversationId}` | 获取对话信息；对话不存在回 `404 not_found` |
| DELETE | `/chat/{conversationId}` | 释放对话对应的 pi Agent，删除会话状态、对话记录与全部消息，回 `204`；对话不存在回 `404 not_found` |
| GET | `/chat/{conversationId}/messages` | 正序返回消息历史 `{messages:[{id, role, content, workspace?, createdAt}]}`；`role` 取 `user` / `assistant`，`workspace` 仅出现在带工作区上下文的用户消息上 |
| POST | `/chat/{conversationId}/messages` | 发送消息（SSE）：请求体 `{message, workspace?}`；复用 assistant 会话实现（同步产物到沙箱、注入资料清单、透传 SSE、Agent 过期重建并重试一次），用户消息与 `token` 事件文本写入消息历史并更新对话 `updatedAt` |
| GET | `/chat/{conversationId}/workspace/changes?workspace={workspace}` | 列出工作区待确认变更 `{workspace, changes}`，`action` 取 `create` / `update` / `delete` |
| POST | `/chat/{conversationId}/workspace/apply` | 请求体 `{"workspace":"…"}`，把沙箱变更写回工作区产物（单产物上限 16 MiB，超限回 `413 payload_too_large`），返回 `{workspace, applied, changes}` |
| POST | `/forms` | 创建表单：请求体 `title`、`description`（可选）、`fields`（可选，默认空数组）；返回 `201` 表单对象，状态为 `draft`、`link` 为 `null` |
| GET | `/forms` | 列出表单 `{forms:[…]}`，按 `updatedAt` 倒序 |
| GET | `/forms/{formId}` | 读取表单；不存在回 `404 not_found` |
| PATCH | `/forms/{formId}` | 修改 `title`、`description` 或完整替换 `fields`；不改状态与链接；无有效更新字段回 `400 invalid_request` |
| POST | `/forms/{formId}/publish` | 草稿生成填写链接并变为 `published`，已发布幂等，已关闭沿用原链接恢复；无字段回 `400 invalid_request` |
| POST | `/forms/{formId}/close` | 已发布变为 `closed` 并记录 `closedAt`，已关闭幂等；草稿回 `409 conflict` |
| GET | `/forms/{formId}/table` | 读取表格元信息 `{formId, fields, recordCount, updatedAt}`；字段取表单当前定义，记录数量按记录对象校正 |
| GET | `/forms/{formId}/table/records` | 分页列出记录 `{records, recordCount, nextCursor?}`；`limit` 1–200 默认 50，`cursor` 不透明；按 `submittedAt` 倒序，同时间按 `id` 倒序 |
| GET | `/forms/{formId}/table/records/{recordId}` | 读取一条记录；表单或记录不存在回 `404 not_found` |
| DELETE | `/forms/{formId}/table/records/{recordId}` | 删除记录（幂等，记录不存在也回 `204`）；同时删除记录引用的附件并重建元信息与索引；表单不存在回 `404 not_found` |
| GET | `/forms/{formId}/table/export?format=csv\|jsonl` | 导出记录：`format` 默认 `csv`，按 `submittedAt` 正序；CSV 带 UTF-8 BOM，表头 `recordId`、`submittedAt` 与当前字段名称，多选用 `;`，附件输出原始文件名；JSONL 每行一条记录；无记录时 CSV 只表头、JSONL 空正文 |
| GET | `/forms/{formId}/attachments/{attachmentId}` | 读取附件正文，`Content-Type` 取上传时的类型，`Content-Disposition` 携带原始文件名；附件不存在或不属于该表单回 `404 not_found` |
| GET | `/public/forms/{token}` | 公开读取已发布或已关闭表单 `{status, title, description, fields}`；不校验服务 JWT；草稿令牌或无效令牌回 `404 not_found` |
| POST | `/public/forms/{token}/attachments` | 公开上传附件（`multipart/form-data` 的 `fieldId` 与 `file`）；仅 `published` 表单可上传，单附件上限 16 MiB；返回 `201 {attachmentId, fieldId, name, size, contentType}`；已关闭回 `409 conflict` |
| POST | `/public/forms/{token}/submissions` | 公开提交 `{data:{…}}`；按当前字段校验必填、类型、选项与 `YYYY-MM-DD` 日期，未知字段回 `409 conflict`，已关闭回 `409 conflict`；返回 `201 {recordId, submittedAt}` |

表单字段、请求与响应细节见 [接口参考](../../docs/api-references/provider.md)。接口错误体统一为 `{"error":{"code":"…","message":"…"}}`：`400 invalid_request`、`401 unauthorized` / `token_expired`、`403 forbidden`、`404 not_found`、`409 conflict` / `etag_mismatch`、`413 payload_too_large`、`500 internal_error`（对话另有 `upstream_unavailable`）。

工作区字段：`id`、`name`、`title`、`description`、`created_at`、`updated_at`；`name` 为 slug，须匹配 `^[a-z0-9][a-z0-9-]*$`。`/assistant/sessions/{sessionId}` 的 `sessionId` 由调用方生成（qtcloud provider 的对话标识），须匹配 `^[A-Za-z0-9][A-Za-z0-9_-]*$`，本服务不保存其对话消息历史，只保存 Agent 标识与工作区同步摘要；`/chat` 的 `conversationId` 由本服务生成（`cv-<unixnano>` 形式），同时就是 assistant 会话标识，对话记录与消息历史落 `chat/` 下。

## 数据布局

```
<数据根目录或桶>/
├── metadata.json                                                 只登记本 provider 的工作区
├── forms/<表单ID>.json                                            表单定义：字段、状态、填写链接令牌与时间戳
├── tables/<表单ID>/meta.json                                     表格元信息：字段定义、记录数量与更新时间
├── tables/<表单ID>/index.json                                    记录索引（可重建缓存）
├── tables/<表单ID>/records/<记录ID>.json                         提交记录（事实来源）
├── attachments/<表单ID>/<附件ID>/meta.json                       附件元信息：字段标识、文件名、大小与类型
├── attachments/<表单ID>/<附件ID>/content                        附件正文
├── workspaces/<工作区>.json                                       工作区
│   └── workspaces/<工作区>/categories/<类别>/artifacts/<产物>       产物正文
├── chat/<对话>.json                                               对话对象
├── chat/<对话>/messages/<消息>.json                                对话消息历史
└── assistant/sessions/<会话>.json                                会话对应的 pi Agent 与同步状态
```

`metadata.json` 记录 `schema`（`qtcloud.work/1`）、`path_rule` 与 `workspaces` 列表（名称、标题、更新时间），随工作区创建、更新、删除重写。桶只归 qtcloud-work 使用；qtcloud provider 的集合不落在此桶。`/chat` 与 qtcloud provider 的 `/chat*` 并存，两套对话记录各自落桶（标识不通用）。

## 规划与文档

- [正式版规划](ROADMAP.md)、[预发布版本规划](TODO.md)、[固定规则](CONTRIBUTING.md)；根规划见 [../../ROADMAP.md](../../ROADMAP.md)

## 待补

- 材料、工作流、工作任务等其余领域对象的端点尚未实现；
- 表单表格相关：MVP 不提供删除表单；表格查询无独立索引服务，记录量增大后再接入；
- `Idempotency-Key` 尚未实现；
- 鉴权已接身份云服务 JWT（scope `work:provider`）；用户 JWT 与租户/角色仍未接，`/chat` 不按租户分目录；
- `/chat` 写回产物暂不写 `artifact.put` / `artifact.delete` 审计（审计留 qtcloud provider）。

## 校验

```bash
gofmt -l . && go vet ./... && go test ./...
```
