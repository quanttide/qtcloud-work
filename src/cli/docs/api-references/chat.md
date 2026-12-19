# chat

provider 的对话接口，四个动作对应 `/chat` 与 `/chat/{conversationId}`（消息与工作区变更各归 [`message`](message.md) 与 [`change`](change.md)）。

```bash
qtcloud-work [--server <基地址>] chat create [--title <标题>]
qtcloud-work [--server <基地址>] chat list
qtcloud-work [--server <基地址>] chat get <对话>
qtcloud-work [--server <基地址>] chat delete <对话>
```

基地址优先级 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关 `https://api.quanttide.com/qtcloud-work`（与 [`health`](health.md) 共用）。令牌取环境变量 `QTCLOUD_WORK_TOKEN`，放在请求头 `X-Qtcloud-Work-Token`；缺令牌时 `chat` 一组退出码非 0，标准错误写明要设哪个环境变量，不静默退回本地。

## 动作

- `chat create [--title <标题>]`——`POST /chat`，请求体可空或 `{"title":"…"}`；返回 `201` 对话对象 `{id,title,createdAt,updatedAt}`。
- `chat list`——`GET /chat`，列 `{conversations:[…]}`，按 `updatedAt` 倒序。
- `chat get <对话>`——`GET /chat/{conversationId}`，看一个对话的元信息。
- `chat delete <对话>`——`DELETE /chat/{conversationId}`，成功 `204`，删对话与消息历史。

## 输出与错误

照本仓结果信封 `ok` / `lines` / `columns` / `rows` / `data`，`data` 托 provider 响应原文；`--json` 与 `--out` 照全局规矩，退出码只有 0 与 1。provider 的错误体是 `{"error":{"code":"…","message":"…"}}`（HTTP 400 / 401 / 403 / 404 / 413 / 502 / 500），报错把状态码、错误码与原因一起印出来并给出下一步。
