# category

provider 的工作区类别接口：列工作区内的类别。

```bash
qtcloud-work [--server <基地址>] category list [--workspace <工作区>]
```

基地址与令牌同 [`chat`](chat.md)：令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`，没设读本地配置（[`auth login`](auth.md) 保存）。

## 动作

- `category list [--workspace <工作区>]`——`GET /workspaces/{workspace}/categories`，列 `{categories:[{name}]}`，按 `name` 升序；`data` 托 provider 响应原文。

工作区名缺省取本地工作区身份（`<账本>/workspace.yaml`）里的 `name`；另指用 `--workspace`；两者都没有时报错说清缺的是工作区名。

## 寻址链

远端内容按“工作区 → 类别 → 产物”寻址：`workspace list` 列工作区，`category list` 列类别，[`artifact list`](artifact.md) 列类别下的产物，[`artifact get`](artifact.md) 读正文。当前没有 org 层，工作区直接挂在账号下。

## 输出与错误

照本仓结果信封 `ok` / `lines` / `columns` / `rows` / `data`，`--json` 与 `--out` 照全局规矩，退出码只有 0 与 1。
