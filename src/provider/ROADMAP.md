# provider ROADMAP

qtcloud-work provider（`src/provider/`，Go）。当前版本 `0.1.2-alpha.1`：提供工作区与产物接口（`/workspaces`、`/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`），并承接工作区对话能力——组装工作区上下文、把产物同步到 Agent 沙箱、注入资料清单、透传 qtcloud-pi 的 SSE、列出并写回产物变更。
接口约定与模块见 [provider 说明](README.md)；工作区对话由 qtcloud provider 经共享令牌调用。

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

线上验收（`provider/v0.1.1-alpha.1` 之后）：

- `POST /assistant/sessions/<会话>/messages` 带与不带 `workspace` 均能经 qtcloud provider 返回 SSE；
- `GET .../workspace/changes` 与 `POST .../workspace/apply` 返回并写回产物；
- `DELETE /assistant/sessions/<会话>` 释放 Agent 并回 `204`。
