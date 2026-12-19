# health

```bash
qtcloud-work [--server <基地址>] health
```

探活已部署的 provider：`GET /healthz`。基地址优先级 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关 `https://api.quanttide.com/qtcloud-work`（与 [`chat`](chat.md) / [`artifact`](artifact.md) 共用）。`--json` 时透传服务端响应。探活不需要令牌；本地知识工作（`document` / `workspace audit` / `material` / `workflow` / `order`）不依赖它。
