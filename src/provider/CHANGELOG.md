# CHANGELOG

## [0.1.2-beta.1] - 2026-12-29

### Added

- 公开填写接口（不挂服务 JWT，以填写令牌为凭据；草稿令牌不可访问）：`GET /public/forms/{token}`、`POST /public/forms/{token}/attachments`、`POST /public/forms/{token}/submissions`；新增 `internal/public`
- 公开读取只返回 `status`、`title`、`description` 与 `fields`；已关闭表单可读 `status=closed` 但不可上传或提交（`409 conflict`）
- 公开提交按当前字段校验必填、类型、长度（文本 500 / 多行 5000 字符）、选项（单选与多选不重复）、日期 `YYYY-MM-DD`；未知字段回 `409 conflict`；附件引用约束复用 `table` 写入；请求体上限 1 MiB，附件上限 16 MiB（超限回 `413 payload_too_large`）
- 集成测试（file 驱动）覆盖表单创建/发布/关闭、公开读取与上传提交、记录分页与删除级联、导出、管理接口 401/403 与公开接口免 JWT、未知字段/关闭状态/无效令牌/超限附件错误码

### Changed

- 公开填写路由挂在鉴权中间件之外，即使未配置服务凭据也会挂载；管理接口仍失败关闭
- 表单包新增 `FindByToken`（按填写令牌查找已发布或已关闭表单，令牌用常量时间比较）

## [0.1.2-alpha.7] - 2026-12-29

### Added

- 表格与记录存储（`internal/table`）：`tables/<表单ID>/meta.json`、`index.json`、`records/<记录ID>.json`；记录对象为事实来源，元信息与索引是可重建缓存；表单创建与字段修改后同步表格元信息
- 管理端点：`GET /forms/{formId}/table`、`GET /forms/{formId}/table/records`（`limit` 1–200 默认 50、`cursor` 不透明，按 `submittedAt` 倒序、同时间按 `id` 倒序）、`GET /forms/{formId}/table/records/{recordId}`、`DELETE /forms/{formId}/table/records/{recordId}`（幂等 `204`，级联删除引用附件并重建缓存）
- 导出 `GET /forms/{formId}/table/export?format=csv|jsonl`：按提交时间正序；CSV 带 UTF-8 BOM、表头 `recordId` / `submittedAt` 与当前字段名称、多选用 `;`、附件输出原始文件名；JSONL 每行一条按当前字段过滤的记录；无记录时 CSV 只表头、JSONL 空正文
- 附件：`attachments/<表单ID>/<附件ID>/{meta.json,content}` 存储与 `GET /forms/{formId}/attachments/{attachmentId}` 下载；`WriteSubmission` 解析附件引用、首次引用绑定记录；附件不存在或不属于本表单或字段回 `400 invalid_request`，已绑定其他记录回 `409 conflict`；删除记录级联删除引用附件
- 测试覆盖记录分页与排序、删除幂等与附件级联、导出顺序与表头、索引/元信息重建、并发提交恢复，以及表单与表格路由共享 `/forms` 前缀

### Changed

- `internal/form` 导出 `StoredForm` 与 `LoadForm` 供表格包复用；表单路由改为 `RegisterRoutes`，与表格路由合并挂到同一 `/forms` 鉴权入口

## [0.1.2-alpha.6] - 2026-12-29

### Added

- 表单定义管理接口（服务 JWT，scope `work:provider`）：`POST /forms`、`GET /forms`、`GET /forms/{formId}`、`PATCH /forms/{formId}`、`POST /forms/{formId}/publish`、`POST /forms/{formId}/close`
- 表单领域校验（`internal/form`）：标题 1–200 字符、说明 0–1000 字符、字段 1–100 项、字段标识匹配 `^[A-Za-z_][A-Za-z0-9_]*$` 且表内唯一；字段类型 `text` / `textarea` / `number` / `select` / `multiselect` / `date` / `file`；`select` 与 `multiselect` 选项 1–100 项且不重复，其他类型不得带选项
- 表单存储 `forms/<表单ID>.json`；首次发布生成不可猜测的填写令牌并派生 `link`（基址 `QTCLOUD_WORK_PUBLIC_BASE_URL`，默认 `https://lite.work.cloud.quanttide.com`，格式 `<基址>/form/<令牌>`）；草稿 / 已发布 / 已关闭状态流与幂等规则（草稿不能关闭，已关闭重新发布沿用原链接）
- 请求体上限 1 MiB，超限回 `413 payload_too_large`；错误体保持 `{"error":{"code","message"}}`

### Changed

- 过渡期静态令牌校验失败的错误消息改为通用的「服务凭据无效」（此前写「工作区接口令牌无效」）；同步 `internal/workspace`、`internal/assistant` 注释中的服务 JWT 说明，启动日志补表单接口

### Docs

- README 补表单管理接口、`forms/` 数据布局、`QTCLOUD_WORK_PUBLIC_BASE_URL` 与错误码说明

## [0.1.2-alpha.5] - 2026-12-19

### Changed

- 鉴权从静态共享密钥改为身份云服务 JWT：新增 `internal/auth`，用 `quanttide-auth-toolkit` 的 `tokenverify` 验签（JWKS 或静态 PEM），校验 `iss`（默认 `https://api.quanttide.com/qtcloud-auth`）、`aud`（默认 `qtcloud-work`）与 scope（默认 `work:provider`）；凭据缺失或无效回 `401`（此前一律 `403`），scope 不足回 `403`
- `X-Qtcloud-Work-Token` 降为过渡方案：未配置身份云公钥时仍接受，配置后不再使用；新增 `QTCLOUD_WORK_AUTH_JWKS_URL`、`QTCLOUD_WORK_AUTH_ISSUER` / `_AUDIENCE` / `_SCOPE`
- `go.mod` 抬到 `1.26.4` 并引入 `quanttide-auth-toolkit/packages/go v0.1.2`

## [0.1.2-alpha.4] - 2026-12-19

### Changed

- 平台展示名改为「办公云」：README 平台名从「量潮知识工作云」同步为「量潮办公云」；代码与 `0.1.2-alpha.3` 一致

## [0.1.2-alpha.3] - 2026-12-19

### Fixed

- OSS 驱动的 `If-Match` 乐观锁改成「先 Stat 比 ETag 再写」：OSS 的 `PutObject` 不认 `If-Match` 条件头，传了回 `400 NotImplemented`，线上带 `If-Match` 写产物一律 `500`；ETag 不符仍回 `409 etag_mismatch`（这两步不是原子的，文件驱动那把整锁的写法才是）
- `normalizeETag` 去掉弱 ETag 的 `W/` 前缀：网关压缩响应时会加，带 `W/` 的 `If-Match` 此前会让产物写入永远比不中

## [0.1.2-alpha.2] - 2026-12-19

### Added

- 对外提供与 qtcloud provider 同款的 `/chat*` 八个端点（`X-Qtcloud-Work-Token` 鉴权）：`POST /chat`、`GET /chat`、`GET /chat/{conversationId}`、`DELETE /chat/{conversationId}`、`GET /chat/{conversationId}/messages`、`POST /chat/{conversationId}/messages`（SSE）、`GET /chat/{conversationId}/workspace/changes?workspace=`、`POST /chat/{conversationId}/workspace/apply`
- 对话与消息历史落桶 `chat/<conversationId>.json` 与 `chat/<conversationId>/messages/<messageId>.json`；`conversationId` 同时作为 assistant 会话标识，`assistant/sessions/<conversationId>.json` 仍只保存 Agent 标识、上下文摘要与同步状态
- 对话发消息复用 assistant 会话实现：同步产物到 Agent 沙箱、注入资料清单、透传 SSE、Agent 过期重建并重试一次；用户消息与 `token` 事件文本写入消息历史，`title` 省略时由首条消息生成，`updatedAt` 随消息更新
- 对话工作区变更与写回复用 assistant 实现（单产物超过 16 MiB 回 `413 payload_too_large`）
- 与 qtcloud provider 的 `/chat*` 并存：不接租户与角色鉴权、不写 `artifact.put` / `artifact.delete` 审计；`/workspaces*` 与 `/assistant/*` 的路径、请求体、响应与错误码保持不变

## [0.1.2-alpha.1] - 2026-12-19

### Changed

- 适配 qtcloud-pi 迁到 FC 按量函数：`QTCLOUD_PI_BASE_URL` 改为指向 FC 内网 HTTP 触发器，去掉服务沙箱流量令牌 `QTCLOUD_PI_TRAFFIC_TOKEN` 及 `e2b-traffic-access-token` 请求头
- `workspace/changes` 与 `workspace/apply` 遇到 qtcloud-pi `404` 返回明确的 `404 not_found`，清理会话记录中的 `AgentID` 与同步状态；`messages` 保留 Agent 过期重建并重试一次
- 创建 Agent 超时默认值从 120 秒调整为 180 秒，与 qtcloud-pi 冷启动和 FC 超时对齐
- 补充 Agent 过期时文件接口与消息接口的 404 / 重建测试

## [0.1.1-alpha.3] - 2026-12-19

### Changed

- 更新 `QTCLOUD_PI_BASE_URL` 指向 qtcloud-pi 新建的服务沙箱实例（旧实例已清理）；代码与 `0.1.1-alpha.2` 一致

## [0.1.1-alpha.2] - 2026-12-19

### Changed

- 将 `0.1.1-alpha.1` 重新部署：补齐仓库变量 `QTCLOUD_PI_BASE_URL` 后重试 Terraform Apply；代码与 `0.1.1-alpha.1` 一致

## [0.1.1-alpha.1] - 2026-12-19

### Added

- assistant 会话接口（`X-Qtcloud-Work-Token` 鉴权）：`POST /assistant/sessions/{sessionId}/messages`（可带 `workspace`，同步产物到 Agent 沙箱并注入工作区资料清单，透传 SSE）、`DELETE /assistant/sessions/{sessionId}`、`GET /assistant/sessions/{sessionId}/workspace/changes?workspace=` 与 `POST /assistant/sessions/{sessionId}/workspace/apply`
- 会话状态落桶 `assistant/sessions/<sessionId>.json`：保存 qtcloud-pi Agent 标识、上下文摘要与工作区同步状态，不保存对话消息历史；Agent 过期（`404`）时重建并重试一次
- 从 qtcloud-provider 迁入工作区上下文渲染（`internal/workcontext`）与 qtcloud-pi 客户端（`internal/pi`）
- 新增配置 `QTCLOUD_PI_BASE_URL`、`QTCLOUD_PI_TRAFFIC_TOKEN`、`QTCLOUD_PI_CREATE_TIMEOUT_SECONDS`、`QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS`；未配置 `QTCLOUD_PI_BASE_URL` 时不挂载 assistant 路由
- terraform 将 FC 挂到 `quanttide-platform` 系统级 VPC（访问 qtcloud-pi 的 PrivateLink 终端节点），函数超时调至 300 秒，部署工作流注入 pi 基址与流量令牌

## [0.1.0] - 2026-12-18

### Changed

- 0.1.0 正式版，代码与 `0.1.0-rc.1` 一致

## [0.1.0-rc.1] - 2026-12-18

### Changed

- 将 `0.1.0-beta.1` 提升为 `0.1.0-rc.1`：功能冻结，进入发布候选；工作区接口已被 qtcloud `chat` 链路线上验证

## [0.1.0-beta.1] - 2026-12-18

### Changed

- 将 `0.1.0-alpha.2` 提升为 `0.1.0-beta.1`：工作区接口去掉工作台层级，提供 `/workspaces`、`/workspaces/{workspace}`、`/workspaces/{workspace}/categories` 与 `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`；共享令牌鉴权与只登记自身工作区的 `metadata.json` 纳入 beta 基线

## [0.1.0-alpha.2] - 2026-12-18

### Changed

- 工作区接口去掉工作台层级：路径改为 `/workspaces`、`/workspaces/{workspace}`、`/workspaces/{workspace}/categories/{category}/artifacts[/{artifact}]`
- 对象键改为 `workspaces/<工作区>.json` 与 `workspaces/<工作区>/categories/<类别>/artifacts/<产物>`；类别由产物目录推导
- 接口新增 `X-Qtcloud-Work-Token` 共享令牌校验（`QTCLOUD_WORK_TOKEN`），未配置时不挂载工作区路由
- 删除 `materials` / `workflows` / `worktasks` 子资源列表端点，桶内只保留本 provider 的工作区数据与自己的 `metadata.json`

## [0.1.0-alpha.1] - 2026-12-18

### Added

- 初始化 provider：文件存储、`GET /healthz`、工作区 CRUD（`/workbenches/{workbench}/workspaces`）与 `materials` / `workflows` / `worktasks` / `artifacts` 子资源列表端点
- 新增 OSS 存储驱动（`QTCLOUD_WORK_STORE_DRIVER=oss`、`QTCLOUD_WORK_STORE_PATH` 桶名、`QTCLOUD_WORK_OSS_*` 凭据）
- 新增 Dockerfile、`manifests/terraform/`（FC + OSS 桶 `qtcloud-work-provider`）与 `deploy-provider.yml`（`provider/*` tag 触发部署）
