# chat

provider 的对话接口：单一动作——新建对话并发第一条消息，流式印回复。后续消息用 [`message create`](message.md)，历史用 [`message list`](message.md)，工作区变更用 [`change`](change.md)。

```bash
qtcloud-work [--server <基地址>] chat <消息> [--workspace <工作区>]
```

基地址优先级 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关 `https://api.quanttide.com/qtcloud-work`（与 [`health`](health.md) 共用）。令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`，没设再读本地配置（[`auth login`](auth.md) 保存），放在请求头 `X-Qtcloud-Work-Token`；缺令牌时退出码非 0，标准错误写明环境变量名、配置与两种修法，不静默退回本地。

## 动作

`chat <消息> [--workspace <工作区>]` 先 `POST /chat`（请求体空）新建对话，再 `POST /chat/{conversationId}/messages`，请求体 `{message, workspace?}`，响应是 `text/event-stream`（事件名与 qtcloud-pi 一致：`token` / `thinking` / `tool_start` / `tool_output` / `tool_end` / `done` / `error`）。

`token` 文本逐块印到标准输出（不换行），`tool_start` / `tool_end` 各印标准错误一行，新建的对话标识也印在标准错误，方便继续用 `message` 与 `change`。`--json` 时不流式印字，`data` 给 `{"conversation":"…","reply":"…"}`。

- `--workspace` 缺省取本地工作区身份（`<账本>/workspace.yaml`）里的 `name`；本地身份也不在时不带工作区上下文，可以直接问普通问题；
- 支持全局 `--dry-run`：只说明会新建对话并发送什么消息，不调用 provider。

## 输出与错误

照本仓结果信封 `ok` / `lines` / `columns` / `rows` / `data`，`data` 托 provider 响应原文；`--json` 与 `--out` 照全局规矩，退出码只有 0 与 1。provider 的错误体是 `{"error":{"code":"…","message":"…"}}`（HTTP 400 / 401 / 403 / 404 / 413 / 502 / 500），报错把状态码、错误码与原因一起印出来并给出下一步。
