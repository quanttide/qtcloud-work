# artifact

provider 的工作区产物接口，六个动作对应 `/workspaces/{workspace}/categories/{category}/artifacts*` 的列、读、建、改、搬、删。

```bash
qtcloud-work [--server <基地址>] artifact list <类别> [--workspace <工作区>]
qtcloud-work [--server <基地址>] artifact get <类别>/<产物> [--workspace <工作区>]
qtcloud-work [--server <基地址>] artifact create <类别>/<产物> <文件> [--workspace <工作区>]
qtcloud-work [--server <基地址>] artifact update <类别>/<产物> <文件> [--workspace <工作区>] [--if-match <ETag>]
qtcloud-work [--server <基地址>] artifact move <类别>/<产物> [--workspace <源工作区>] --to <目标工作区>
qtcloud-work [--server <基地址>] artifact delete <类别>/<产物> [--workspace <工作区>]
```

基地址优先级 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关 `https://api.quanttide.com/qtcloud-work`（与 [`health`](health.md) 共用）。令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`，没设再读本地配置（[`auth login`](auth.md) 保存），放在请求头 `X-Qtcloud-Work-Token`；缺令牌时 `artifact` 一组退出码非 0，标准错误写明环境变量与修法，不静默退回本地。

## 动作

- `artifact list <类别> [--workspace <工作区>]`——`GET /workspaces/{workspace}/categories/{category}/artifacts`，列类别下的产物元信息 `{artifacts:[{name,size,etag,updated_at}]}`，按 `name` 升序；`data` 托 provider 响应原文。
- `artifact get <类别>/<产物> [--workspace <工作区>]`——`GET /workspaces/{workspace}/categories/{category}/artifacts/{artifact}`，200 时正文原样印到标准输出（不加话、不加换行装饰，`… > 文件` 直接用）；`--json` 时不印正文，`data` 给 `{workspace,category,artifact,etag,content}`，`etag` 取响应头 `ETag` 的原值（带引号）；产物不存在（404）时退出码 1 并说清产物不存在。
- `artifact create <类别>/<产物> <文件> [--workspace <工作区>]`——先 `GET` 一次确认不存在：存在就报冲突（退出码 1）并提示改用 `artifact update`；不存在（404）再 `PUT` 整份上传。`--dry-run` 时不读也不传，只说要建什么。
- `artifact update <类别>/<产物> <文件> [--workspace <工作区>] [--if-match <ETag>]`——`PUT` 同一路径，请求体是文件的整份正文（上限 16 MiB，超了回 413 `payload_too_large`）；给了 `--if-match` 就带 `If-Match` 头按乐观锁比 ETag，不符回 409（`etag_mismatch`）时报错退出码 1 并说清先重读再写；成功 200 响应体 `{name,size,etag,updatedAt}`，`data` 给 `{workspace,category,artifact,etag,size,updatedAt}`。支持全局 `--dry-run`：只说要写什么，不上传。
- `artifact delete <类别>/<产物> [--workspace <工作区>]`——`DELETE` 同一路径，成功（含本就不存在）回 `204`，幂等；`data` 给 `{workspace,category,artifact,deleted}`；支持全局 `--dry-run`：只说要删什么，不发请求。
- `artifact move <类别>/<产物> [--workspace <源工作区>] --to <目标工作区>`——跨工作区搬运：先读源正文（源不存在报错），确认目标工作区没有同名产物（已存在报错、不覆盖），再 `PUT` 写入目标，最后 `DELETE` 源。provider 没有原子搬运接口；如果目标写入成功但删源失败，退出码非 0 并说明两边状态（`data` 的 `moved` 为 `false`）。`--workspace` 缺省取本地工作区身份；`--to` 必填且不能与源工作区相同。支持全局 `--dry-run`：只说明搬运计划，不发请求。跨工作区搬运直接用这条命令，不经过对话模型。

## 名称与工作区名

`<类别>/<产物>` 里第一个 `/` 前是类别，后面整段是产物名（产物名允许点和连字符）；`artifact list <类别>` 只给类别。`--workspace` 缺省取本地工作区身份（`<账本>/workspace.yaml`）里的 `name`；另指用 `--workspace`；两者都没有时报错说清缺的是工作区名、该给 `--workspace` 或先开账本。

## 输出与错误

照本仓结果信封 `ok` / `lines` / `columns` / `rows` / `data`；`--json` 与 `--out` 照全局规矩，退出码只有 0 与 1。provider 的错误体是 `{"error":{"code":"…","message":"…"}}`（HTTP 400 / 401 / 403 / 404 / 409 / 413 / 502 / 500），报错把状态码、错误码与原因一起印出来并给出下一步。
