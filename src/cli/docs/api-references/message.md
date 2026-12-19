# message

provider 的消息接口，两个动作对应 `/chat/{conversationId}/messages` 的读与写。

```bash
qtcloud-work [--server <基地址>] message list <对话>
qtcloud-work [--server <基地址>] message create <对话> <消息> [--workspace <工作区>]
```

基地址优先级 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关 `https://api.quanttide.com/qtcloud-work`（与 [`health`](health.md) 共用）。令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`，没设再读本地配置（[`auth login`](auth.md) 保存），放在请求头 `X-Qtcloud-Work-Token`；缺令牌时 `message` 一组退出码非 0，标准错误写明环境变量与修法，不静默退回本地。新对话由单一动作 [`chat`](chat.md) 创建并发送第一条消息；这里用于在已有对话里继续发言。

## 动作

- `message list <对话>`——`GET /chat/{conversationId}/messages`，正序列消息 `{messages:[{id,role,content,workspace?,createdAt}]}`。
- `message create <对话> <消息> [--workspace <工作区>]`——`POST /chat/{conversationId}/messages`，请求体 `{message,workspace?}`，响应是 `text/event-stream`（事件名与 qtcloud-pi 一致：`token` / `thinking` / `tool_start` / `tool_output` / `tool_end` / `done` / `error`）。`token` 文本逐块印到标准输出（不换行），`tool_start` / `tool_end` 各印标准错误一行；`--json` 时不在标准输出流式印字，`data` 给 `{"conversation":"…","reply":"…"}`。`--workspace` 缺省取本地工作区身份，本地也不在时不带工作区上下文。

## 工作区名

`message create` 的 `--workspace` 缺省取本地工作区身份（`<账本>/workspace.yaml`）里的 `name`；`--workspace` 另指；两者都没有时不带工作区上下文，直接续发言。`message list` 不需要工作区。

## 输出与错误

照本仓结果信封 `ok` / `lines` / `columns` / `rows` / `data`，`data` 托 provider 响应原文（`create` 为 `{conversation,reply}`）；`--json` 与 `--out` 照全局规矩，退出码只有 0 与 1。provider 的错误体是 `{"error":{"code":"…","message":"…"}}`（HTTP 400 / 401 / 403 / 404 / 413 / 502 / 500），报错把状态码、错误码与原因一起印出来并给出下一步。
