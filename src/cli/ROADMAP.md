# cli ROADMAP

qtcloud-work CLI（`src/cli/`，Rust）。当前版本 `0.1.0`：本地文件驱动——读 YAML 与 Markdown、写记录、跑判据，不启服务；只有 `health` 走远端。下一版 `v0.1.1` 接上 provider 接口：修订位只加不改——新开关、新命令、新端点，既有命令面与 `--json` 字段一条不动。命令与字段见[接口参考](docs/api-references/index.md)，位置装载见[开发指南·适配层](docs/dev-guide/adapter.md)。

## v0.1.1：适配 provider 接口

调用链：qtcloud-work CLI → qtcloud-work provider（`/workspaces*` 与 `/chat*`）；`chat` 一组只打本服务的 `/chat*`，不走 qtcloud provider 那条（两份 `/chat*` 并存，对话记录各归各的，标识不通用）。基址仍是 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关，补令牌 `QTCLOUD_WORK_TOKEN` 放 `X-Qtcloud-Work-Token` 头。位置不进模型这条不变：远端是另一种装载，本地装载（`LocalWorkspace`）照旧是缺省。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 令牌与基址 | `cli.rs`、`health.rs` | 基址三档优先级不变、`--server` 的说明由「探活用」改为远端动作共用；补令牌装载；缺令牌时远端动作退出码非 0，提示里给出环境变量名，不静默退回本地 |
| 远端工作区 | `workspace/` | 工作区身份读 `GET /workspaces/{workspace}`，`id` / `name` / `title` / `description` / `created_at` / `updated_at` 与本地 `workspace.yaml` 同名同义；本地开账（首跑生成身份）只在本地装载下发生 |
| 远端产物 | `artifact/`、`--artifacts` | 产物读写走 `/workspaces/{workspace}/categories/{category}/artifacts*`；`PUT` 带 `If-Match`，`409` 冲突时重读再定、不覆盖；单产物超 16 MiB 报错指回 provider 的限制 |
| 对话命令 | 新增 `chat` 一组 | 八个动作逐条对应 provider 的八个端点：`chat create / list / show / delete / messages / send / changes / apply`；工作区名缺省取本地工作区身份里的 `name`，`--workspace` 另指；`send` 把 SSE 的 `token` / `tool_end` 印出来，`--json` 收一份结构化结果；`apply` 照写动作规矩支持 `--dry-run` |
| 契约与文档 | `--json` 信封、退出码、三份文档 | 既有命令的 `--json` 字段与退出码只加不改，新命令照 `ok` / `lines` / `columns` / `rows` / `data` 信封；README 的「接口层等就位后再接」改掉；接口参考加 `chat.md`；依赖表里 `ureq` 用途由「provider 探活」扩到全部远端动作 |

### 不做

- 不把工作流定义、工单与判据搬到服务端（定义是本机的，provider 只存工作区、产物与对话）；
- 不接身份云 JWT 与租户（provider 这一侧只有共享令牌）；
- 不删、不改名既有命令：`search` / `catalog` / `audit` / `material` / `workflow` / `order` / `help` / `health` 一条不动；
- 不把 `order next` 的智能体调用换成远端，本地 `pi` 照旧。

### 约束

- 位置仍由 `--root` / `--data` / `--workflows` / `--artifacts` 装载，远端只作为另一条装载实现，不新起一套位置参数；远端装载由新增开关选定，缺省仍是本地装载；
- 修订位只装不破面：本轮全是新增（新开关、`chat` 一组、新环境变量），既有八条命令的入参与 `--json` 字段、退出码 0 / 1 一律不动；`0.1.0` 变更记录里「至下一次主版本前只修复」那句与本轮相抵，发版同一批改成「只加不改」；
- 版本节奏：等 provider `v0.1.3` 的 `/chat*` 上线后再发 cli `v0.1.1`（先预发布，正式版由人类确认）；provider 未就位时先发远端工作区与产物那半，`chat` 后补（补时走 `v0.1.2`）。

## 验证

```bash
cargo fmt --check
cargo clippy --all-targets --locked -- -D warnings
cargo test --locked
sh scripts/validate-usecases.sh
sh scripts/validate-line-count.sh
sh scripts/validate-changelog.sh
```

线上验收（`cli/v0.1.1` 之后）：

- 远端装载下 `catalog --json` 与本地装载同字段，`PUT` 冲突能报出并重读，不静默覆盖；
- `qtcloud-work chat create` → `send` 拿到流式回复，`changes` 与 `apply` 把产物写回工作区；
- 缺 `QTCLOUD_WORK_TOKEN` 时远端动作退出码非 0，提示里给出配法。
