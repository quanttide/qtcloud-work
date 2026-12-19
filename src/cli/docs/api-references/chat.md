# chat

provider 的对话接口，八个动作逐条对应 `/chat*` 的八个端点。

```bash
qtcloud-work [--server <基地址>] chat create [--title <标题>]
qtcloud-work [--server <基地址>] chat list
qtcloud-work [--server <基地址>] chat show <对话>
qtcloud-work [--server <基地址>] chat delete <对话>
qtcloud-work [--server <基地址>] chat messages <对话>
qtcloud-work [--server <基地址>] chat send <对话> <消息> [--workspace <工作区>]
qtcloud-work [--server <基地址>] chat changes <对话> [--workspace <工作区>]
qtcloud-work [--server <基地址>] chat apply <对话> [--workspace <工作区>]
```

基地址优先级 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关 `https://api.quanttide.com/qtcloud-work`（与 [`health`](health.md) 共用）。令牌取环境变量 `QTCLOUD_WORK_TOKEN`，放在请求头 `X-Qtcloud-Work-Token`；缺令牌时 `chat` 一组退出码非 0，标准错误写明要设哪个环境变量，不静默退回本地。

## 动作

- `chat create [--title <标题>]`——`POST /chat`，请求体可空或 `{"title":"…"}`；返回 `201` 对话对象 `{id,title,createdAt,updatedAt}`。
- `chat list`——`GET /chat`，列 `{conversations:[…]}`，按 `updatedAt` 倒序。
- `chat show <对话>`——`GET /chat/{conversationId}`，看一个对话的元信息。
- `chat delete <对话>`——`DELETE /chat/{conversationId}`，成功 `204`，删对话与消息历史。
- `chat messages <对话>`——`GET /chat/{conversationId}/messages`，正序列消息 `{messages:[{id,role,content,workspace?,createdAt}]}`。
- `chat send <对话> <消息> [--workspace <工作区>]`——`POST /chat/{conversationId}/messages`，请求体 `{message,workspace?}`，响应是 `text/event-stream`（事件名与 qtcloud-pi 一致：`token` / `thinking` / `tool_start` / `tool_output` / `tool_end` / `done` / `error`）。`token` 文本逐块印到标准输出（不换行），`tool_start` / `tool_end` 各印标准错误一行；`--json` 时不在标准输出流式印字，`data` 给 `{"conversation":"…","reply":"…"}`。
- `chat changes <对话> [--workspace <工作区>]`——`GET /chat/{conversationId}/workspace/changes?workspace=…`，列 `{workspace,changes:[{action,category,resource,path,size}]}`。
- `chat apply <对话> [--workspace <工作区>]`——`POST /chat/{conversationId}/workspace/apply`，请求体 `{workspace}`，响应 `{workspace,applied,changes:[…]}`。支持全局 `--dry-run`：给了就只调 `changes`，把将要写回的条目印出来，不调 provider 的 `apply`。

## 工作区名

`send` / `changes` / `apply` 的 `--workspace` 缺省取本地工作区身份（`<账本>/workspace.yaml`）里的 `name`；`--workspace` 另指；两者都没有时报错说清缺的是工作区名、该给 `--workspace` 或先开账本。

## 输出与错误

照本仓结果信封 `ok` / `lines` / `columns` / `rows` / `data`，`data` 托 provider 响应原文（`send` 为 `{conversation,reply}`）；`--json` 与 `--out` 照全局规矩，退出码只有 0 与 1。provider 的错误体是 `{"error":{"code":"…","message":"…"}}`（HTTP 400 / 401 / 403 / 404 / 413 / 502 / 500），报错把状态码、错误码与原因一起印出来并给出下一步。
