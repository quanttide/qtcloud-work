# Changelog

本文件仅记录 **cli（量潮办公云 CLI，Rust）** 的版本变更。

## [Unreleased]

## [0.1.1-beta.2] - 2026-12-19

按易用性评审先落地两项帮助改动，并对齐命令文档。

### Changed

- `--help` 与 `help` 的动作词说明改成「五个 CRUD 词 + 白名单」，白名单按资源列出（`workspace audit`、`workflow check`、`order next` / `done`、`change apply`、`artifact move`、`auth login` / `logout` / `status`）；`order record` 是工单下的子资源，动作用 `create`。
- `help` 末尾加术语表：工作区、类别、产物、材料、工作流、工单、封面、流水、判据、闸门。
- 接口参考按实际命令补齐：`artifact` 六个动作（补 `move`）、`workflow` 四个动作、`message` 的 `--workspace` 可缺省、`help` 分组补类别与登录；用户指南的工作区页补 provider 只读寻址与产物读写，README 与 ROADMAP 同步。
- 契约测试新增「接口参考覆盖全部子命令」，并钉住导览里的动作词白名单与术语表。

## [0.1.1-beta.1] - 2026-12-19

按一次真实任务复盘收紧命令面：chat 改为单一动作，补令牌本地配置、只读寻址与跨工作区搬运。

### Changed

- `chat` 从四个 CRUD 动作（create / list / get / delete）改成单一动作：`chat <消息> [--workspace <工作区>]`，新建对话并发第一条消息，SSE 流式印回复；对话标识印在标准错误，`--json` 的 `data` 给 `{conversation, reply}`；支持 `--dry-run`。后续消息继续用 `message create`，历史用 `message list`，变更用 `change`。
- 命令帮助里的接口参考路径从 `docs/api-references/<资源>.md` 改为 `src/cli/docs/api-references/<资源>.md`，与仓库实际目录一致。
- 令牌装载改为环境变量 `QTCLOUD_WORK_TOKEN` 优先、本地配置文件兜底；缺令牌的报错同时给出 `auth login` 与 `export` 两种修法。

### Added

- `auth login <令牌>` / `auth logout` / `auth status`：把访问令牌保存到 `$XDG_CONFIG_HOME/qtcloud-work/config.yaml`（缺省 `$HOME/.config/qtcloud-work/config.yaml`，Unix 0600）；`status` 只报来源与基地址，不回显令牌。
- `workspace list`：`GET /workspaces`，列 provider 上可见的工作区；`category list [--workspace <工作区>]`：`GET /workspaces/{workspace}/categories`，列工作区内的类别。两者与 `artifact list` 构成“工作区 → 类别 → 产物”只读寻址链；当前没有 org 层。
- `artifact move <类别>/<产物> [--workspace <源工作区>] --to <目标工作区>`：跨工作区搬运，先读源、确认目标不存在、写目标再删源；目标已存在报错不覆盖；删源失败时说明两边状态；支持 `--dry-run`；跨区搬运不再塞进单区对话模型。
- 接口参考新增 `docs/api-references/auth.md` 与 `category.md`，更新 `chat.md`、`workspace.md`、`artifact.md`、`health.md`（`/healthz` 路径修正）与索引；测试新增 `tests/auth.rs`，`tests/chat.rs` / `tests/artifact.rs` / `tests/contract.rs` 覆盖单一 chat、令牌配置、工作区与类别列举、跨工作区搬运。

### Removed

- `chat create` / `chat list` / `chat get` / `chat delete` 四个对话管理动作从 CLI 移除；对话记录管理由 Lite 与 provider 接口承担，命令行只保留单一 `chat` 动作。

## [0.1.1-alpha.3] - 2026-12-19

命令面从动词式换代成「资源 + 动作」：一律 `<资源> <动作> [定位]`，动作只用五个词 `list` / `get` / `create` / `update` / `delete`；非 CRUD 的动作（核对、流转）保留原动词，归到所属资源下。旧名不留别名（alpha 期一次改净）。`--json` 结果信封（`ok` / `lines` / `columns` / `rows` / `data`）、退出码（0 通过 / 1 运行错误）、`--dry-run` 语义、四处位置装载与 `--server` / 令牌环境变量语义一律不动，业务逻辑不变。

### Changed

命令面换代（旧 → 新迁移表，逐条）：

| 旧 | 新 |
| :-- | :-- |
| `search <名字> [--show]` | `document list <名字> [--show]` |
| `catalog` | `document list`（不给名字，按资产类别列全部条目） |
| `audit [--make]` | `workspace audit [--make]` |
| `material [<路径>…]` | `material list [<路径>…]` |
| `workflow show <名字>` | `workflow get <名字>` |
| `workflow export <名字> <文件>` | `workflow get <名字> --out <文件>` |
| `workflow import <文件> [--as <名字>]` | `workflow create --from <文件> [--as <名字>]` |
| `workflow create <名字> --steps 甲,乙 [--note]` | 名不变（位置参数名字与 `--from` 二者取一） |
| `workflow list` / `workflow check <名字>` | 名不变 |
| `order show <名字>` | `order get <名字>` |
| `order journal <名字> <一段话>` | `order record create <名字> <一段话>`（工单下的子资源 `record`） |
| `order create` / `list` / `next` / `done` / `delete` | 名不变 |
| `chat show <对话>` | `chat get <对话>` |
| `chat messages <对话>` | `message list <对话>` |
| `chat send <对话> <消息> [--workspace]` | `message create <对话> <消息> [--workspace]` |
| `chat changes <对话> [--workspace]` | `change list <对话> [--workspace]` |
| `chat apply <对话> [--workspace]` | `change apply <对话> [--workspace]`（`apply` 保留原动词） |
| `chat create` / `chat list` / `chat delete` | 名不变 |
| `artifact put <类别>/<产物> <文件> [--workspace] [--if-match ETag]` | `artifact update <类别>/<产物> <文件> [--workspace] [--if-match ETag]` |
| `artifact get <类别>/<产物> [--workspace]` | 名不变 |
| `help [话题]` / `health` | 名不变 |

- 顶层资源由「工作区四动词 + 工作流 / 工单 / 对话 / 产物」换为 `document` / `workspace` / `material` / `workflow` / `order` / `chat` / `message` / `change` / `artifact`（外加 `help` / `health`）；`search` 与 `catalog` 合并成 `document list` 两种形态，`audit` 归进 `workspace audit`，`material` 补 `list` 动作。
- `workflow get --out <文件>` 的 `--out` 是导出落点本身（不再另存一份结果信封）；`workflow create` 的位置参数名字与 `--from` 二者取一，`--as` 只跟 `--from` 一起用；两者都缺或都给即报错（退出码 1）。
- 导览、接口参考（`search.md` 与 `catalog.md` 合并进 `document.md`，`audit.md` 改名 `workspace.md`）、README 命令表与依赖表同步；`docs/api-references/index.md` 清单更新。

### Added

- 顶层资源 `message`：`message list <对话>`（原 `chat messages`，历史正序）与 `message create <对话> <消息> [--workspace]`（原 `chat send`，SSE 流式印 token、工具事件走标准错误）；对应 provider 的 `GET` / `POST /chat/{conversationId}/messages`。接口参考新增 `docs/api-references/message.md`。
- 顶层资源 `change`：`change list <对话> [--workspace]`（原 `chat changes`）与 `change apply <对话> [--workspace]`（原 `chat apply`，`--dry-run` 只列不写），非 CRUD 动作 `apply` 保留原动词；对应 provider 的 `/chat/{conversationId}/workspace/changes` 与 `/workspace/apply`。接口参考新增 `docs/api-references/change.md`。
- `artifact` 补三个动作，对应 provider 原本就有的产物端点：`artifact list <类别> [--workspace]`（`GET …/categories/{category}/artifacts`，列 `{name,size,etag,updated_at}`）；`artifact create <类别>/<产物> <文件> [--workspace]`（先读一次确认不存在，存在则报冲突并提示改用 `artifact update`，不存在再整份上传）；`artifact delete <类别>/<产物> [--workspace]`（`DELETE`，回 204 幂等）；`create` / `delete` 支持 `--dry-run`。
- 测试：新增 `tests/command_face.rs`（`workflow get --out`、`workflow create --from`、`order record create` 与二者取一的挡法）；`tests/artifact.rs` 补 `list` / `create`（不存在与已存在）/ `delete`（含 `--dry-run`）；`tests/contract.rs` 钉住 `--help` 与导览不再出现旧命令名。

## [0.1.1-alpha.2] - 2026-12-19

补上工作区产物的远端读写：两个动作走 provider 的产物接口，现有命令一条不动。

### Added

- `artifact` 一组两个动作，对应 provider 的产物接口（`/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`）：`artifact get <类别>/<产物> [--workspace]` 默认把正文原样印到标准输出（`… > 文件` 直接用），`--json` 的 `data` 给 `{workspace,category,artifact,etag,content}`（`etag` 取响应头原值）；`artifact put <类别>/<产物> <文件> [--workspace] [--if-match <ETag>]` 整份上传，带 `If-Match` 时按 ETag 乐观锁比较（409 时提示重读再写），成功 `data` 给 `{workspace,category,artifact,etag,size,updatedAt}`，支持 `--dry-run` 只说不传。批量脚本与插件可以用它读写工作区产物，替代直接写对象存储。
- 抽取 provider 公共请求层（基址、令牌 `X-Qtcloud-Work-Token`、JSON / 正文请求与错误映射），`chat` 与 `artifact` 共用。
- 文档与测试：新增接口参考 `docs/api-references/artifact.md` 并在索引登记；README 命令表加「产物」一行；导览与开发指南同步；新增 `tests/artifact.rs`（假 provider 覆盖读正文、`--json`、404、上传、`If-Match`、409 与 `--dry-run`）。

## [0.1.1-alpha.1] - 2026-12-19

接上 provider 的对话接口：修订位只加不改，既有八条命令一条不动。

### Added

- `chat` 一组八个动作，逐条对应 qtcloud-work provider 的 `/chat*` 八个端点：`chat create [--title]`、`list`、`show <对话>`、`delete <对话>`、`messages <对话>`、`send <对话> <消息> [--workspace]`、`changes <对话> [--workspace]`、`apply <对话> [--workspace]`；`send` 把 SSE 的 `token` 逐块印到标准输出、`tool_start` / `tool_end` 印标准错误，`--json` 的 `data` 给 `{conversation,reply}`；`apply --dry-run` 只列变更不写回。
- 令牌装载：环境变量 `QTCLOUD_WORK_TOKEN` 放 `X-Qtcloud-Work-Token` 头；缺令牌时 `chat` 一组退出码非 0，标准错误写明环境变量与配法，不静默退回本地。基地址沿用 `--server` > `QTCLOUD_WORK_API_BASE_URL` > 默认网关，与 `health` 共用。
- 文档与测试：新增接口参考 `docs/api-references/chat.md` 并在索引登记；README 命令表加「对话」一组、依赖表 `ureq` 用途扩到对话；导览与开发指南同步；新增 `tests/chat.rs`（假 provider 回 JSON / SSE）。

## [0.1.0] - 2026-10-23

出 beta 转正式：命令面与 `--json` 字段与 beta.2 一致，不再变；至下一次主版本前只加不改、不破面。

### Fixed

- 要打或核对凭证的读命令（`workflow show`、`order list` / `show`）开账本：身份缺时首跑补写 `workspace.yaml` 并落一条 `WorkspaceCreated`，身份已在就不重复写。工作区的四个只读动作（`search` / `catalog` / `audit` / `material`）仍不落盘。

### Changed

- 内部重组，命令面不变：AI 执行收拢为 `AgentWorker`（plan / execute / evaluate / record 四步），`pi` 移入 `adapters/`；一步的编排归调用方，适配层不再驱动聚合状态；判据执行拆到 `order/rules.rs`。

## [0.1.0-beta.2] - 2026-09-24

按新规格对表：模型拆分、凭证分层、位置归位、命令面动词式。命令面与 `--json` 字段都是破坏性变更。

### Added

- 工单进度条：`order show` / `order list` 与走一步、人记一笔的结果印十格进度条（如 `[███░░░░░░░] 1/3`），只落 `lines`。
- 工作区选定接口：环境变量 `QTCLOUD_WORK_ROOT`——装载顺序 命令行 > 环境变量 > 向上搜索。
- 领域事件：`WorkflowCreated` / `WorkOrderCreated` / `WorkRecorded` 各落一行 JSONL 到账本仓 `events.jsonl`，去重由下游按 `id` 做。
- `order delete`：删白纸——流水非空即拒，有账不销。
- 定义核对补两条：判据写下的路径须在区内；描述点到的小节须有 `contains` 覆盖（占位运行时展开，不核）。

### Changed

- **命令面动词式**：`task --new / <名字> / --next / --done / --journal / --list` 改 `order create / show / list / next / done / journal / delete`；`workflow --new / --list / <名字> / --check` 改 `workflow create / list / show / check`。与规格端点表一一对应——端点表里没有的操作，命令行里也没有。
- **模型对表**：`Task` 拆成工单（封面）与工作记录（流水）；`gates` 不落字段，由定义加流水推导；封面落笔即封；进度与完结只由推导得出。人做的步骤 `order next` 不抢做，轮到 `order done`。
- **凭证分层**：定义不写 `id`，按「工作区 id + 名字」派生（uuid5，命名空间钉死，各平台一致）；工单与工作记录的凭证由程序发。
- **位置归位**：位置不进模型；账本归 CLI（缺省 `$XDG_DATA_HOME/qtcloud-work/workspaces/<工作区键>/`），产物归工作区（缺省 `<工作区根>/artifacts/`，新增 `--artifacts`）；工作区身份 `workspace.yaml` 首跑生成，`id` 供凭证派生用。
- 提示词带流水：执行者与复查者都看得到前面已被裁决的内容，不再重复执行已裁决的判据。
- **收回领域模型**：取消对 crates.io `quanttide-work` 的依赖，领域模型并回本仓自持，按减法删掉用不到的公开项。
- 产物类别的字段与 JSON 键 `kind` 改 `category`（`catalog --json` 每条、`audit --json` 的 `missing` 每条）；中文标签「种类」改「类别」。
- 命令 `find` 改名 `search`（按名找文档）。
- `--json` 统一为结果信封：`ok` / `lines` / `columns` / `rows`，原文托在 `data`；`order` 的 `data` 带 `id` / `workflow_id` / `records`，不再有 `log` / `gates` / `start`。

### Removed

- 工单文件里的 `root` / `data` / `workflows` 上下文字段与 `gates` / `start` 字段；判据占位 `{{log}}`。

## [0.1.0-beta.1] - 2026-09-11

从 alpha 进 beta：功能齐了，等反馈。

- 新增 `help` 导览（`src/help.rs`）：按用途列出命令；`help <话题>` 说那一条要点；`-h/--help` 说明统一成中文。
- 每条命令的帮助补齐例子、标志配套与文档指引，并用测试钉住「帮助里必须有例子」。
- 文档：接口参考以 API 为单位重排（一个 API 一篇：find / catalog / audit / material / workflow / task / help / health，另有入口与工作区）；使用指南与开发指南各拆成几篇；删去过时的用例篇。
- 测试：新增定义核对、导览与帮助两类契约测试。

## [0.1.0-alpha.4] - 2026-09-11

- CI（`release-cli`）：crates.io 预检带上 User-Agent（不带会被 403 挡回，与 token 无关）；token 同时认 `CRATES_API_TOKEN` 与 `CARGO_REGISTRY_TOKEN` 两个名字。

## [0.1.0-alpha.3] - 2026-09-11

- CI（`release-cli`）：预发布也推 crates.io（撤掉 alpha 跳过那一条）——`0.1.0-alpha.N` 是合法的 crates.io 版本，够格就推。

## [0.1.0-alpha.2] - 2026-09-11

- 修：机器判据不过时这一步不算走过——机器判据的结果单记一笔（`<步骤>·判`），「走过了」认所有后缀判定；重走一次通过即算过，上一笔失败不再压着它。
- 修：定义核对别把版本号写法（`## [X.Y.Z]`）当报告小节——小节名得是中文短词。
- CI（`release-cli`）：预发布（tag 带 `-`）不推 crates.io；版本从 tag 现取（`cli/v0.1.0` → `0.1.0`）修正原先取空值的问题；tag 带 `-` 时自动把 Release 标成预发布。

## [0.1.0-alpha.1] - 2026-09-11

首个预发布。把实验室 `kg` 那套本地知识工作做法扶正为平台侧命令行，provider 探活 `health` 保留。

### 新增

- 工作流与任务两族动作：`workflow --list / --new / --export / --import / --check`，`task --list / --new / --next / --done / --journal`；定义写成 YAML，任务是一次执行实例，落在数据仓
- `--next` 按执行者分派：`agent` 交给 `pi` 跑完自动核判据；`human` 不代做，用 `--done` 记一笔
- 判据三类：`rule`（存在 / 不存在 / 含文 / 跑命令四种判法）、`agent`（照说明审）、`human`（进闸门）；一步算过＝rule 全过且 agent 全通过
- 工作区四个只读动作：`find` / `catalog` / `audit` / `material`
- 全局上下文 `--root` / `--data` / `--workflows` 随任务走；`--json` 与 `--out` 分家；写入型动作支持 `--dry-run`；退出码 0 / 1
- 三部分文档（使用指南、开发指南、接口参考）与场景测试、用例对账脚本
- provider 探活 `health`，仍带全局 `--server` / `--json`

### 变更

- 源码按「动作与对象同住」分模块：`cli` / `outcome` / `artifact` / `audit` / `catalog` / `material` / `workflow` / `task`
- 任务与产物分家：程序不写产物，闸门项记在任务文件，产物落点由任务声明
- 数据仓默认取当前目录下的 `data/`（开发环境，不进版本库），用哪个印到标准错误

### 修复

- 人的步骤挂 agent 判据时不再被挡住：没跑智能体算待判，进闸门项
- 审查判 ✗ 时这一步不算走过；判定只看最近一次尝试
