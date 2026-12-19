# provider ROADMAP

qtcloud-work provider（`src/provider/`，Go）。当前版本 `0.1.2-alpha.1`：提供工作区与产物接口（`/workspaces`、`/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`），并承接工作区对话能力——组装工作区上下文、把产物同步到 Agent 沙箱、注入资料清单、透传 qtcloud-pi 的 SSE、列出并写回产物变更。
接口约定与模块见 [provider 说明](README.md)；工作区对话由 qtcloud provider 以身份云服务 JWT 调用（`scope=work:provider`，旧的共享令牌仅作过渡）。下一版续 `v0.1.2` 的 alpha 序列（发 `v0.1.2-alpha.2`：0.1.2 正式版尚未发，不另起修订位）把 qtcloud provider 那套对话接口在本服务复刻一份，CLI 与 Lite 可直接调 `/chat*`——修订位只加不改，既有工作区接口与 `/assistant/*` 一律不动。

## v0.1.2-alpha.5：鉴权接身份云服务 JWT

服务间凭据统一走身份云：应用层（qtcloud provider）在 qtcloud-auth 登记服务账号，用 `client_credentials` 换取 15 分钟 RS256 服务 JWT，以 `Authorization: Bearer` 调用本服务。本服务本地验签，校验 `iss`、`aud`（`qtcloud-work`）与 scope（`work:provider`），通过后按服务主体处理请求；不再接受原始共享密钥。

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 服务 JWT 验签 | `internal/auth` | JWKS 或静态 PEM 验签成功；`iss` / `aud` / scope 任一不符拒绝；过期回 `401 token_expired` |
| 工作区、assistant、chat 路由接入 | `internal/workspace`、`internal/assistant` | 三条路由统一走鉴权中间件；无凭据或无效 `401`，scope 不足 `403` |
| 过渡兼容 | `QTCLOUD_WORK_TOKEN` | 未配身份云公钥时旧 `X-Qtcloud-Work-Token` 仍可用；配置后不再使用 |

不做用户 JWT 与租户：本服务只被应用层调用，租户隔离留在应用层；`/chat` 仍不按租户分目录。

## v0.1.2：对外提供 qtcloud 同款 /chat API

对话接口上移到本服务：qtcloud provider 现有的 `/chat*`（创建、列出、获取、删除对话，列消息历史，发消息 SSE，工作区变更与写回）逐条复刻，路径、请求体、响应与事件字段与 qtcloud 仓云 API 参考（`docs/api-references/provider.md`）第 8 节一致。会话与消息历史由本服务自己落桶，`/assistant/sessions/*` 留给 qtcloud provider 调用方，两条接口共用同一层实现。与 qtcloud provider 那份 `/chat*` **并存**：两份都在，调用方按入口选一条。本版改掉 v0.1.1 那条「不保存对话消息历史与对话列表」：消息历史从此归本服务。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 对话管理 | `POST /chat`、`GET /chat`、`GET /chat/{conversationId}`、`DELETE /chat/{conversationId}` | 创建回 `201` 对话对象 `{id,title,createdAt,updatedAt}`，`title` 省略时首条消息生成、上限 200 字符；列表按 `updatedAt` 倒序；删除释放 pi Agent、删干净会话与消息后回 `204`、对话不存在回 `404` |
| 消息历史 | `GET /chat/{conversationId}/messages` | 正序返回 `{messages:[{id,role,content,workspace?,createdAt}]}`，`role` 取 `user` 或 `assistant`，`workspace` 只出现在带工作区上下文的用户消息上 |
| 发言与流式 | `POST /chat/{conversationId}/messages` | 请求体 `{message,workspace?}`；带 `workspace` 与不带都走现有会话实现（同步产物、注入资料清单、透传 SSE、Agent 过期重建重试一次），用户消息与 `token` 事件文本落消息历史 |
| 工作区变更与写回 | `/chat/{conversationId}/workspace/changes`、`/chat/{conversationId}/workspace/apply` | 响应 `{workspace,changes[]}` 与 `{workspace,applied,changes[]}`，`action` 取 `create` / `update` / `delete`；单产物超 16 MiB 回 `413` |
| 数据布局与文档 | `chat/<conversationId>.json`、`chat/<conversationId>/messages/<messageId>.json`；README 接口表与数据布局、CHANGELOG、`metadata.json` | 会话标识仍是 `^[A-Za-z0-9][A-Za-z0-9_-]*$`；`assistant/sessions/<sessionId>.json` 照旧只存 Agent 标识、上下文摘要与同步状态；README 两节同步改 |

### 不做

- 不接用户 JWT 与租户（没有 `/tenants`、PAT，对话不按租户分目录）；服务 JWT 已在 `v0.1.2-alpha.5` 接入；
- 不写 `artifact.put` / `artifact.delete` 审计（审计留 qtcloud provider）；
- 不删 `/assistant/sessions/*`，不改 pi 调用与工作区上下文渲染；
- 不动 qtcloud provider 侧的 `/chat*`（并存，不要求它下线对话），也不与它共享对话记录；
- 不做材料、工作流、工作任务等其余领域对象。

### 约束

- 「同款」指路径、请求体、响应字段与 SSE 事件名照云 API 参考 8.1–8.8 对齐，不自创字段、不擅改命名；
- 错误沿用本服务既有 `{error:{code,message}}`（`invalid_request` / `not_found` / `conflict` / `payload_too_large` / `upstream_unavailable` / `internal_error`），不引 `tenant_required` 一类租户码；
- 对话标识由本服务生成（客户端只看到生成的 id）；`/assistant/sessions/{sessionId}` 那个由调用方自带标识的用法不变；
- 并存期间两套对话记录各自落桶（本服务 `chat/`，qtcloud provider `chat/<租户>/`），标识不通用：一个入口建的对话只能经那个入口读历史，不问对方要消息；
- 修订位只装不破面：本轮只新增端点与集合（`/chat*`、`chat/` 两个键位），`/workspaces*`、`/assistant/sessions/*` 的路径、请求体、响应与错误码都不动；
- 版本节奏：本版续 `v0.1.2` 的 alpha 序列、发 `v0.1.2-alpha.2`（`0.1.2-alpha.1` 已发那版不动；0.1.2 正式版未发，不另起修订位），正式版由人类确认。与 qtcloud provider 并存（已定）：它保留自己的 `/chat*`，本服务另起一份；它那份 ROADMAP 里「对外 `/chat*` 不迁往 qtcloud-work」的表述要同批改口，改那份另开一轮。

## v0.1.1：承接工作区上下文与 qtcloud-pi 调用

调用链固定为：Lite / CLI → qtcloud-provider `/chat*` → qtcloud-work-provider assistant API → qtcloud-pi。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| assistant 会话接口 | `/assistant/sessions/{sessionId}/messages`、`DELETE /assistant/sessions/{sessionId}`、`/workspace/changes`、`/workspace/apply` | 带 `workspace` 的消息同步产物到沙箱并注入资料清单（不含正文）；SSE 透传；变更列出与写回产物；Agent 过期重建一次 |
| 会话状态 | `assistant/sessions/<sessionId>.json` | 只保存 Agent 标识、上下文摘要与同步状态；不保存消息历史；删除会话释放 Agent |
| 上下文与 pi 客户端 | `internal/workcontext`、`internal/pi` | 与 qtcloud provider 迁出前的语义一致（工作区模式），测试覆盖渲染、摘要、文件同步与写回 |
| 部署接入 | `manifests/terraform/provider.tf`、`deploy-provider.yml` | FC 挂平台 VPC 访问 qtcloud-pi 的 FC 内网触发器；注入 `QTCLOUD_PI_BASE_URL`；超时 300 秒；Agent 过期返回 404 并清理会话标识 |

### 不做

- 不保存对话消息历史与对话列表（由 qtcloud-provider 维护）；
- 不对外暴露身份云鉴权（沿用共享令牌 `X-Qtcloud-Work-Token`）；
- 不实现材料、工作流、工作任务等其余领域对象。

### 约束

- 不直接访问 qtcloud-provider 的存储与接口；
- 网关 `/qtcloud-work/*` 只透传共享令牌、`If-Match` 与查询参数；
- 版本节奏：先发本端 `v0.1.1`，再发 qtcloud provider `v0.2.0`；正式版由人类确认。

## 验证

```bash
cd src/provider && gofmt -l . && go vet ./... && go test ./...
qtcloud-devops release audit --scope provider
```

线上验收（`provider/v0.1.2-alpha.2` 之后）：

- `POST /chat` 建对话、`POST /chat/{对话}/messages` 带与不带 `workspace` 均回 SSE 并落消息历史，`GET .../messages` 读得到完整对话；
- `GET .../workspace/changes` 与 `POST .../workspace/apply` 返回并写回产物，单产物超 16 MiB 回 `413`；
- `DELETE /chat/{对话}` 释放 Agent、删干净对话与消息并回 `204`；
- 带 `X-Qtcloud-Work-Token` 才通，缺令牌回 `403`；`/assistant/sessions/*` 原调用方不受影响。

线上验收（`provider/v0.1.1-alpha.1` 之后）：

- `POST /assistant/sessions/<会话>/messages` 带与不带 `workspace` 均能经 qtcloud provider 返回 SSE；
- `GET .../workspace/changes` 与 `POST .../workspace/apply` 返回并写回产物；
- `DELETE /assistant/sessions/<会话>` 释放 Agent 并回 `204`。
