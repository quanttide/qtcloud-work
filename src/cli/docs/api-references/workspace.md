# workspace

工作区：远端列 provider 工作区，本地审计资产表与工作区。核对动作保留 `audit` 一词，归在 `workspace` 资源下。

```bash
qtcloud-work [--server <基地址>] workspace list
qtcloud-work workspace audit [--json] [--out <文件>] [--make]
```

## workspace list

列出 provider 上可见的工作区：`GET /workspaces`，回 `{workspaces:[{id,name,title,description,created_at,updated_at}]}`，按 `name` 升序。基地址与令牌同 [`chat`](chat.md)：令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`，没设读本地配置（[`auth login`](auth.md) 保存）。

当前没有 org 层，工作区直接挂在账号下；远端寻址链是“工作区 → 类别 → 产物”（见 [`category list`](category.md) 与 [`artifact`](artifact.md)）。

## workspace audit

审计两件事：资产表有而工作区无的格子，工作区有而未登记的顶层目录。`--make` 补建缺的文档格（在 `data/<名>` 或 `docs/<名>` 下建目录与 README），独立仓库那三格不凭空建；`--make` 也吃 `--dry-run`。`--out` 落 `{root, result, missing, unregistered}`。本地动作不依赖 provider 与令牌。
