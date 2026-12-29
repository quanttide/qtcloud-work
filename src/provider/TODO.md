# provider TODO（预发布版本规划）

> **分工**：本文件规划 provider 的**预发布版本**（alpha / beta 批次）与实现任务；正式版业务结果与准入见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)，全局预发布节奏见根 [TODO.md](../../TODO.md)。版本号为建议，正式 tag 与生产发布需用户发令。

## 当前基线

- 正式最新：`provider/v0.1.0`。
- 预发布最新：`provider/v0.1.2-alpha.5`（`assistant`、`/chat*`、服务 JWT 鉴权）；代码与 [CHANGELOG.md](CHANGELOG.md) 一致。
- 存储：file/oss 双驱动；`workspaces/`、`workspaces/<工作区>/categories/<类别>/artifacts/`、`chat/`、`assistant/sessions/`。
- 验收闸门：`gofmt -l .` 无输出、`go vet ./...`、`go test ./...`。

## provider/v0.1.2-beta.1（支撑正式版 v0.1.2）

- [ ] 核对并同步 `README.md` 与 `provider/v0.1.2-alpha.5` 实际实现：`/workspaces*`、`/assistant/sessions/*`、`/chat*` 接口表、数据布局、服务 JWT 鉴权与过渡期令牌（`X-Qtcloud-Work-Token`）说明；补错误码与开关行为。
- [ ] 核对 `CHANGELOG.md` 最新节、tag `provider/v0.1.2-alpha.5`、`go.mod`/`go.sum` 与实际依赖一致；历史 `provider/v0.1.1-alpha.*` 与当前实现不混写。
- [ ] 跑齐现有测试：`internal/workspace`、`internal/assistant`、`internal/auth`、`internal/workcontext`、`internal/store`、`internal/pi`；确认鉴权 401/403、SSE 透传、写回幂等与 Agent 过期重建测试全绿。
- [ ] 契约冻结：不修改现有 `/workspaces*`、`/assistant/*`、`/chat*` 的路径、请求体、响应与错误码；只补文档与测试缺陷。
- [ ] 整理 `provider/v0.1.2-beta.1` 的发布证据与正式 `v0.1.2` 候选说明；正式 tag、镜像与 terraform apply 由用户发令。

## provider/v0.1.3-alpha.1（表单与字段）

实现边界以 [form 开发指南](../../docs/dev-guide/form.md)、[table 开发指南](../../docs/dev-guide/table.md) 与 [provider 接口参考](../../docs/api-references/provider.md) 为准；新增能力走兼容增量。

- [ ] 新增表单领域与校验（建议 `internal/form/`）：Form（标题、说明、字段、状态、填写链接令牌、时间戳）、Field（id 规则、名称、类型、必填、选项），字段类型覆盖 `text/textarea/number/select/multiselect/date/file`；校验标题、说明、字段数量、选项与必填。
- [ ] 表单存储（沿用 file/oss 驱动）：`forms/<表单ID>.json`；字段修改完整替换 `fields` 时保持历史记录语义；表单列表按 `updatedAt` 倒序；首次发布生成不可猜测的填写令牌。
- [ ] 管理端点：`GET /forms`、`POST /forms`、`GET /forms/{formId}`、`PATCH /forms/{formId}`、`POST /forms/{formId}/publish`、`POST /forms/{formId}/close`；实现草稿/已发布/已关闭状态流与幂等规则，错误体保持 `{"error":{"code","message"}}`。
- [ ] 管理接口挂现有服务 JWT 中间件（scope `work:provider`）；补 401/403 回归；状态冲突回 `409 conflict`，发布无字段回 `400 invalid_request`。
- [ ] 单元测试覆盖表单字段校验、状态转换、字段全量替换与历史记录语义；`gofmt`、`go vet`、`go test` 通过。

## provider/v0.1.3-alpha.2（表格、记录、附件与导出）

- [ ] 表格元信息与记录存储：`tables/<表单ID>/meta.json`、`index.json`、`records/<记录ID>.json`；提交先写记录对象，元信息与索引可重建，读取以记录对象为准。
- [ ] 记录端点：`GET /forms/{formId}/table`、`GET /forms/{formId}/table/records`（`limit` 1–200 默认 50、`cursor` 不透明、按 `submittedAt` 倒序、同时间按 `id` 倒序）、`GET /forms/{formId}/table/records/{recordId}`、`DELETE /forms/{formId}/table/records/{recordId}`（幂等 204，表单不存在 404，级联删除附件）。
- [ ] 导出：`GET /forms/{formId}/table/export?format=csv|jsonl`，按提交时间正序；CSV 固定表头 `recordId`、`submittedAt` 与当前字段名称，UTF-8 BOM，多选用 `;`，附件输出原始文件名；JSONL 每行一个记录对象；无记录时 CSV 只表头、JSONL 空正文。
- [ ] 附件：管理下载 `GET /forms/{formId}/attachments/{attachmentId}`；附件对象存 `attachments/<表单ID>/<附件ID>/meta.json` 与 `content`；校验归属表单，上传与删除规则遵循表格约定。
- [ ] 附件与记录约束：附件上传后未绑定，首次提交引用后绑定；附件不存在、不属于本表单或字段回 `400 invalid_request`；已绑定其他记录回 `409 conflict`；删除记录删除其引用附件。
- [ ] 测试：记录列表排序/分页、删除幂等与附件级联、导出顺序与表头、索引/元信息重建与并发提交恢复；`gofmt`、`go vet`、`go test` 通过。

## provider/v0.1.3-beta.1（公开填写、集成与契约冻结）

- [ ] 公开路由挂在鉴权中间件之外：`GET /public/forms/{token}`、`POST /public/forms/{token}/attachments`、`POST /public/forms/{token}/submissions`；不要求服务 JWT，不返回管理字段。
- [ ] 公开提交校验当前字段：必填、类型、选项、日期格式、未知字段（`409` 提示字段已变化）、已关闭表单（`409`）、无效令牌（`404`）；每次成功提交生成新记录；请求体上限 1 MiB、附件上限 16 MiB。
- [ ] 公开检查：草稿令牌不可访问、已关闭表单可读 `closed` 但不可提交；`GET /public/forms/{token}` 只返回 `status/title/description/fields`；服务令牌与填写令牌不进日志与错误消息。
- [ ] handler/integration 测试（file 驱动）：表单 CRUD 与发布/关闭；公开读取与提交；记录列表排序、分页、删除幂等与附件级联；导出顺序与表头；鉴权 401/403 与公开接口不需要 JWT；未知字段/关闭状态/无效令牌/超限附件错误码。
- [ ] 文档同步：更新 `README.md` 接口表、数据布局、环境变量与限制；更新 `CHANGELOG.md`（`0.1.3-alpha/beta`）；核对 [provider 接口参考](../../docs/api-references/provider.md)、[form 开发指南](../../docs/dev-guide/form.md)、[table 开发指南](../../docs/dev-guide/table.md) 与实现一致。
- [ ] 契约冻结：`/forms*`、`/public/forms/*`、`/forms/{formId}/table*` 的路径、请求体、响应与错误码固化；只修缺陷；整理正式 `v0.1.3` 候选证据，正式 tag、镜像、terraform apply 与线上回读由用户发令。

## 预发布节奏

- `provider/v0.1.2-beta.1`：现有 alpha.5 收口为正式候选，只补文档、回归与证据。
- `provider/v0.1.3-alpha.1`：表单与字段领域、存储、管理端点。
- `provider/v0.1.3-alpha.2`：表格、记录、附件与导出。
- `provider/v0.1.3-beta.1`：公开填写接口、完整集成测试、文档与契约冻结。
