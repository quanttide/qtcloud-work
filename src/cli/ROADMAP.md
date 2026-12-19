# cli ROADMAP

qtcloud-work CLI（`src/cli/`，Rust）。当前版本 `0.1.0`：本地文件驱动——读 YAML 与 Markdown、写记录、跑判据，不启服务；只有 `health` 走远端。下一版 `v0.1.1` 接上 provider 的对话接口：修订位只加不改，加 `chat` 一组，既有命令面与 `--json` 字段一条不动；远端装载（工作区与产物）排在 `v0.1.2`。命令与字段见[接口参考](docs/api-references/index.md)，位置装载见[开发指南·适配层](docs/dev-guide/adapter.md)。

## v0.1.1：接上 provider 的对话接口

调用链：qtcloud-work CLI → qtcloud-work provider `/chat*`（只打本服务那套，不走 qtcloud provider 的；两份 `/chat*` 并存，对话记录各归各的，标识不通用）。基址仍是 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 令牌与基址 | `cli.rs`、`health.rs`、令牌装载 | 令牌取 `QTCLOUD_WORK_TOKEN`，放 `X-Qtcloud-Work-Token` 头；缺令牌时 `chat` 一组退出码非 0，标准错误给出环境变量名与配法，不静默退回本地；`--server` 说明由「探活用」改为远端动作共用 |
| 对话命令 | 新增 `chat` 一组（`src/chat/`、`src/cli/commands.rs`、`src/cli/handlers/`） | 八个动作逐条对应 provider 的八个端点：`chat create [--title]`、`list`、`show <对话>`、`delete <对话>`、`messages <对话>`、`send <对话> <消息> [--workspace]`、`changes <对话> [--workspace]`、`apply <对话> [--workspace]`；工作区名缺省取本地工作区身份（`workspace.yaml`）里的 `name`，`--workspace` 另指，两者都无时说清缺什么；`send` 把 SSE 的 `token` / `tool_end` 逐块印出来 |
| 产物读写（`0.1.1-alpha.2` 起） | 新增 `artifact` 一组：`artifact get <类别>/<产物>` 与 `artifact put <类别>/<产物> <文件>` | 对应 provider 的产物接口 `GET` / `PUT /workspaces/{workspace}/categories/{category}/artifacts/{artifact}`；`get` 不带 `--json` 时把正文原样印到标准输出、`--json` 的 `data` 给 `{workspace,category,artifact,etag,content}`；`put` 可带 `--if-match <ETag>` 做乐观锁，`409` 报「重读再写」，支持 `--dry-run`；批量脚本与 hermes 的 qtfounder-report 插件用它读写工作区产物，不再直接写对象存储 |
| 契约与文档 | `--json` 信封、退出码、导览与三份文档 | 既有八条命令的入参、`--json` 字段与退出码 0 / 1 一律不动；新命令照 `ok` / `lines` / `columns` / `rows` / `data` 信封；`help` 导览加 `chat` 一条；接口参考新增 `chat.md` 并在 `index.md` 登记；README 命令表与依赖表（`ureq` 用途扩到全部远端动作）同步 |

### 不做

- 不改工作区、产物、工作流、工单、判据的落点：本轮全是本地文件，远端装载排 `v0.1.2`；
- 不接身份云 JWT 与租户（provider 这一侧只有共享令牌）；
- 不删、不改名既有命令：`search` / `catalog` / `audit` / `material` / `workflow` / `order` / `help` / `health` 一条不动；
- 不把 `order next` 的智能体调用换成远端，本地 `pi` 照旧。

### 约束

- 修订位只装不破面：本轮全是新增（`chat` 一组、令牌环境变量），既有八条命令的入参与 `--json` 字段、退出码 0 / 1 一律不动；`0.1.0` 变更记录里「至下一次主版本前只修复」那句与本轮相抵，发版同一批改成「只加不改」；
- 位置不进模型这条不变：`--root` / `--data` / `--workflows` / `--artifacts` 语义不动，`chat` 只新增 `--workspace` 一个指向 provider 工作区名的参数；
- `apply` 照写动作的规矩支持 `--dry-run`：给了就只算并印将要写回的变更，不调 provider 的 `apply`；
- 版本节奏：等 provider `v0.1.2-alpha.2` 的 `/chat*` 上线后再发 cli `v0.1.1`（先发 `v0.1.1-alpha.1` 预发布，正式版由人类确认）。

## v0.1.2：远端装载（工作区与产物）

工作区身份与产物读写另一条装载：`--remote` 选定，缺省仍是本地装载（`LocalWorkspace`）。

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 远端工作区 | `workspace/` | 工作区身份读 `GET /workspaces/{workspace}`，`id` / `name` / `title` / `description` / `created_at` / `updated_at` 与本地 `workspace.yaml` 同名同义；`--remote` 下不再本地开账 |
| 远端产物 | `artifact/`、`--artifacts` | 产物读写走 `/workspaces/{workspace}/categories/{category}/artifacts*`；`PUT` 带 `If-Match`，`409` 冲突时重读再定、不覆盖；单产物超 16 MiB 报错指回 provider 的限制 |

不做：不改本地装载下的任何行为；不把工作流定义、工单与判据搬到服务端。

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

- `qtcloud-work chat create` → `chat send` 拿到流式回复，`chat messages` 读得到完整对话，`chat changes` 与 `chat apply` 把产物写回工作区；
- 缺 `QTCLOUD_WORK_TOKEN` 时 `chat` 一组退出码非 0，提示里给出配法；
- 既有八条命令的 `--json` 字段与退出码与 `0.1.0` 逐字一致。
