# cli ROADMAP

qtcloud-work CLI（`src/cli/`，Rust）。当前版本 `0.1.1-alpha.3`：本地文件驱动——读 YAML 与 Markdown、写记录、跑判据，不启服务；`health` / `chat` / `message` / `change` / `artifact` 走远端。`v0.1.1` 接上 provider 的 `/chat*` 与产物接口，并把命令面从动词式换代成「资源 + 动作」：一律 `<资源> <动作> [定位]`，动作只用 `list` / `get` / `create` / `update` / `delete` 五个词，非 CRUD 的动作（核对、流转）保留原动词归到所属资源下；旧名不留别名（alpha 期一次改净）。远端装载（工作区与产物）排在 `v0.1.2`。命令与字段见[接口参考](docs/api-references/index.md)，位置装载见[开发指南·适配层](docs/dev-guide/adapter.md)。

## v0.1.1：接上 provider 的对话接口，命令面换代成「资源 + 动作」

调用链：qtcloud-work CLI → qtcloud-work provider `/chat*`（只打本服务那套，不走 qtcloud provider 的；两份 `/chat*` 并存，对话记录各归各的，标识不通用）。基址仍是 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关。

### 做

| 项 | 对应位置 | 验收 |
|:---|:---------|:-----|
| 令牌与基址 | `cli.rs`、`health.rs`、令牌装载 | 令牌取 `QTCLOUD_WORK_TOKEN`，放 `X-Qtcloud-Work-Token` 头；缺令牌时远端几组退出码非 0，标准错误给出环境变量名与配法，不静默退回本地；`--server` 说明由「探活用」改为远端动作共用 |
| 对话命令（`0.1.1-alpha.1` 起，`alpha.3` 按资源拆开） | `src/chat/`、`src/cli/commands/`、`src/cli/handlers/` | 按资源归位：`chat list` / `create --title` / `get <对话>` / `delete <对话>`；`message list <对话>` / `message create <对话> <消息> [--workspace]`；`change list <对话> [--workspace]` / `change apply <对话> [--workspace]`（`apply` 保留原动词）。工作区名缺省取本地工作区身份（`workspace.yaml`）里的 `name`，`--workspace` 另指，两者都无时说清缺什么；`message create` 把 SSE 的 `token` / `tool_end` 逐块印出来 |
| 产物接口（`0.1.1-alpha.2` 起，`alpha.3` 补齐五个动作） | `src/remote/`（`artifact.rs` 读、`upload.rs` 写）、`src/cli/commands/artifact.rs` | 五个动作对应 provider 的产物接口：`artifact list <类别>`（`GET …/artifacts`）、`artifact get <类别>/<产物>`（`GET`，不带 `--json` 时正文原样印到标准输出）、`artifact create <类别>/<产物> <文件>`（先读一次确认不存在，存在即报冲突并提示改用 `artifact update`）、`artifact update <类别>/<产物> <文件> [--if-match <ETag>]`（`PUT`，409 报「重读再写」）、`artifact delete <类别>/<产物>`（`DELETE`，回 204 幂等）；写动作都支持 `--dry-run` |
| 命令面换代（`0.1.1-alpha.3`） | `src/cli/commands.rs` 与 `src/cli/commands/`、`src/cli/handlers/`、`src/help.rs` | 一律 `<资源> <动作> [定位]`，动作只用五个词：`document list [<名字>] [--show]`；`workspace audit [--make]`；`material list [<路径>…]`；`workflow create / get / list / check`（`get --out` 带走、`create --from` 导进来）；`order create / get / list / next / done / delete` 加 `order record create`；`chat create / list / get / delete`；`message list / create`；`change list / apply`；`artifact list / get / create / update / delete`；`help` / `health` 不变。旧名不留别名 |
| 契约与文档 | `--json` 信封、退出码、导览与三份文档 | 结果信封仍是 `ok` / `lines` / `columns` / `rows` / `data`，退出码仍是 0 / 1，`--dry-run`、四处位置装载与 `--server` / 令牌语义不动；新命令照信封；`help` 导览按新命令重排并由测试钉住「不再出现旧命令名」；接口参考新增 `document.md` / `workspace.md` / `message.md` / `change.md` 并删去 `search.md` / `catalog.md` / `audit.md`；README 命令表与依赖表同步 |

### 不做

- 不改工作区、产物、工作流、工单、判据的落点：本轮全是本地文件，远端装载排 `v0.1.2`；
- 不接身份云 JWT 与租户（provider 这一侧只有共享令牌）；
- 旧命令不留别名、不做过渡期兼容层（alpha 期一次改净；迁移表见 `CHANGELOG.md` 的 `0.1.1-alpha.3` 一节）；
- 不把 `order next` 的智能体调用换成远端，本地 `pi` 照旧。

### 约束

- 破面说明（`0.1.1-alpha.3`）：本轮就是破面，四类——① 改名：`workflow` / `order` / `chat` 的 `show` 改 `get`，`artifact put` 改 `update`；② 合并：`search` 与 `catalog` 合并成 `document list`，`audit` 归进 `workspace audit`，`material` 与 `workflow export` / `import` 归到列表/`get --out`/`create --from`，`order journal` 归到 `order record create`；③ 拆分：`chat` 的消息与变更拆到 `message` 与 `change` 两个新资源；④ 补动作：`artifact` 补 `list` / `create` / `delete`。既有命令名的入参、`--json` 字段与退出码仍是同一套信封与 0 / 1，不动的只有这两样；
- 位置不进模型这条不变：`--root` / `--data` / `--workflows` / `--artifacts` 语义不动，远端动作只多 `--workspace` 一个指向 provider 工作区名的参数；`workflow get --out` 里的 `--out` 是导出落点本身，不另存结果文件；
- `change apply` 照写动作的规矩支持 `--dry-run`：给了就只算并印将要写回的变更，不调 provider 的 `apply`；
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

- `qtcloud-work chat create` → `message create` 拿到流式回复，`message list` 读得到完整对话，`change list` 与 `change apply` 把产物写回工作区；
- 缺 `QTCLOUD_WORK_TOKEN` 时远端几组退出码非 0，提示里给出配法；
- `--json` 结果信封（`ok` / `lines` / `columns` / `rows` / `data`）与退出码 0 / 1 与 `0.1.0` 逐字一致（命令名换代见 `CHANGELOG.md` 迁移表）。
