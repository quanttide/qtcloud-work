# cli CONTRIBUTING

本文件集中 CLI 的固定规则：规划分工、业务纪律、破坏性边界、验收闸门与代码约定。正式版见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级固定规则见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。

## 规划文件分工

- 本文件：CLI 固定规则（规划分工、业务纪律、破坏性边界、验收闸门与代码约定）。
- [ROADMAP.md](ROADMAP.md)：只写 CLI 正式版业务结果、正式版序列与准入。
- [TODO.md](TODO.md)：只写 CLI 预发布版本规划（alpha / beta 批次）与实现任务。
- 产品与接口文档是规格：[接口参考](docs/api-references/index.md)、[开发指南](docs/dev-guide/adapter.md)；表单与表格约定见 [form 开发指南](../../docs/dev-guide/form.md) 与 [table 开发指南](../../docs/dev-guide/table.md)。

## 规划正本关系

本文件是 CLI 固定规则；正式版规划见 [ROADMAP.md](ROADMAP.md)，预发布版本规划见 [TODO.md](TODO.md)，根级约束见 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。命令与字段细节见 [接口参考](docs/api-references/index.md)；位置装载与适配见 [开发指南](docs/dev-guide/adapter.md)。分歧以用户最新拍板与已发布 tag 为准。

## 业务纪律

1. **资源 + 动作**：一律 `<资源> <动作> [定位]`；动作只用 `list` / `get` / `create` / `update` / `delete`，非 CRUD 动作只进入白名单（如 `workflow check`、`order next/done`、`change apply`、`artifact move`、`auth login/logout/status`、`form publish/close`、`record export` 等，最终以接口参考为准）。
2. **输出契约稳定**：`--json` 结果信封（`ok` / `lines` / `columns` / `rows` / `data`）与退出码 0 / 1 是脚本契约；写动作支持 `--dry-run`。
3. **一处能力一处文档**：每个资源有接口参考与导览；帮助里的接口参考路径与仓库实际目录一致；契约测试覆盖全部子命令。
4. **本地与远端不混账**：本地位置不进领域模型；远端调用明确 `--server`、令牌与工作区参数；缺令牌时给出可操作修法，不静默退回本地。
5. **版本号归用户**：所有号都是建议；正式 tag、crates.io 发布与生产相关操作由用户发令。

## 破坏性边界（留 `v0.2.0`，启动需用户确认）

- 删除或改名既有命令 / 动作，不再保留历史别名；
- 把 `chat` / `health` 等单条命令并入资源 + 动作；
- 鉴权从 `X-Qtcloud-Work-Token` 切换到身份云 JWT 并改变令牌配置方式；
- 远端装载改变本地默认行为；
- `--json` 信封字段、退出码或 `--dry-run` 语义变更。

新增 `form`、`record` 资源命令、远端装载与只读查询为兼容增量，走 `v0.1.x`。

## 验收闸门

```bash
cd src/cli
cargo fmt --check
cargo clippy --all-targets --locked -- -D warnings
cargo test --locked
sh scripts/validate-usecases.sh
sh scripts/validate-line-count.sh
sh scripts/validate-changelog.sh
```

## 代码约定

横切约束集中在这一处。目录与文件怎么分、名字怎么取、依赖朝哪边走、单文件多长、测试怎么组织，都看这一份。

### 三类归类

`src/` 顶层按三类落位，判据是**有没有自己的定义**：

| 类 | 判据 | 落位 |
| :-- | :-- | :-- |
| **聚合** | 有自己的定义：身份、生命周期、字段规矩 | 一个聚合一个目录：`order/`、`workflow/`、`catalog/`、`artifact/`、`material/`、`workspace/` |
| **领域服务** | 没有自己的定义，跨聚合只做一件事 | `search/`、`audit/` |
| **适配** | 边界外的东西与入口 | `cli.rs`、`cli/`（子命令分派与发射）、`help.rs`、`prompts.rs`（给智能体的话术）、`workers/`（交给智能体的执行器：造话术、调 pi、审）、`health.rs`、`events.rs`（事件落盘） |

举例：`catalog` 有自己的定义（条目与快照语义），所以是聚合；`search` 只用 `catalog` 建的名字索引做一件事，所以是服务。`artifact` 是**定义型聚合**——它定的是有哪些标准产物、各落在哪，改它即改规范。

聚合件不与适配件同层：`src/` 顶层只剩目录、少量适配件、领域模型与 `main.rs`。

领域模型随聚合并回本仓：每个聚合目录里，模型在 `model.rs`（`order/`、`workflow/`、`workspace/`、`artifact/`），
读法与校验在 `read.rs`（`workflow/`），自己的领域事件在 `events.rs`（`order/`、`workflow/`、`workspace/` 各一件），
本聚合的规则与推导用独立文件（`order/` 的 `progress.rs`、`workflow/` 的 `check.rs`、`artifact/` 的 `place.rs`）。跨聚合的中立件在根下：`criterion/`（判据）与
`outcome.rs`（结果）、`error.rs`（定义错误）、`executor.rs`（执行者取值）、`paths.rs`（占位）、
`fields.rs`（字段表）。

### 命名

用能力名，不造 `-er`：`search` 而不是 `searcher`，`audit` 而不是 `auditor`。目录名用代码实际结构，不用抽象概念；有实体才建目录，但预留目录也是有效的架构声明。

### 依赖单向

服务可依赖聚合，聚合不得依赖服务；聚合与服务都不得依赖入口层（`crate::cli`）。`search → catalog` 是允许的，`catalog → search` 是零。这条有测试钉住（`tests/contract.rs` 的「动作层不依赖入口层」）。

装载（`workspace/local.rs` 的 `LocalWorkspace`）另算：它不吃聚合的定义，聚合可以调它落盘——`order → workspace`、`workflow → workspace` 单向。反过来它认聚合类型（`order_file` 收 `&WorkOrder`），这是容器与内件的互认——`workspace` 是 `workorder` 的上级容器，容器认内件、内件认容器是常态，不是聚合环。`order` 与 `prompts` 也不再互引：话术在 `prompts.rs`、把它交给 `pi` 的执行器在 `workers/`，聚合两件都不碰。

新增一件东西先问一句：**它说的是谁的事？** 谁的事住谁家；判据与逐件去处见 [docs/dev-guide/workspace.md](docs/dev-guide/workspace.md)·归属。

### 单文件 ≤250 行

任一件超阈即触发转聚合：把长文件按**事**拆成同目录多件，`mod.rs` 只留类型与出口。拆的时候行为不变——命令面、输出信封（`ok` / `lines` / `columns` / `rows` / `data`）、报错文字都不许改。

### 与 studio 对表

cli 与 studio 是同一件事的两侧，算出的结果要能对得上。对表只比 `ok` / `columns` / `rows` / `data` 四样，不比 `lines`——`lines` 是给人看的那一栏，两侧措辞与排版可以不同。

### 测试按用例组织

测试不是按模块组织的，是按**用例**组织的：`tests/` 下按用例切文件（`agent_step` / `state_machine` / `task_start` …），共用夹具在 `tests/common/`。每个测试上面一行 `// 用例：<号>`，使用指南 `docs/user-guide/*.md` 里标题形如 `## 用例 <号>、…`；两边的用例号集合必须相等，由 `scripts/validate-usecases.sh` 对账。

这与「`src` 与 `tests` 不同构」是故意的——用例即切口，不是违规，别按模块去「修正」它。
