# adapter：适配

`src/` 顶层的适配件与入口，边界外的东西都落在这里。

- `main.rs`——入口：一行，把命令行交给 `cli`；
- `cli.rs` 与 `cli/`——clap 定义、定位（根 / 账本 / 工作流目录 / 产物落点）、命令树、子命令分派（`handlers/`）、发射（`emit.rs`）；`chat` 是单一动作，其余资源按动作分组；
- `help.rs`——导览：按用途分组列命令、给话题要点；
- `prompts.rs`——给智能体的两段话（走一步要它做什么、审一遍按什么判）；
- `workers/`——交给智能体的执行器：`agent.rs` 把工单现场凑成话术要的数据、判、记；
- `adapters/`——边界外的东西：`pi.rs` 非交互起命令行 AI `pi`、读回结论；
- `health.rs`——provider 探活：`GET /healthz`，基地址优先级 `--server` > 环境变量 `QTCLOUD_WORK_API_BASE_URL` > 默认网关；
- `config.rs`——本地配置：令牌落 `$XDG_CONFIG_HOME/qtcloud-work/config.yaml`，与 `auth` 命令配合；
- `chat/`——provider 对话接口：按资源分三组——`chat` 单一动作（`single.rs`：新建对话并发第一条消息）、`message` 看历史与续发言（`messages.rs`）、`change` 列变更与写回（`workspace.rs`）；请求走 `remote` 公共请求层；
- `remote/`——provider 公共请求层：令牌装载（环境变量 `QTCLOUD_WORK_TOKEN` 优先，没设读本地配置，放 `X-Qtcloud-Work-Token` 头）、基地址（沿用 `health::resolve_base`）、JSON / 正文请求与错误映射；`chat` / `message` / `change` / `workspace list` / `category list` / `artifact` 共用；工作区与类别读取在 `workspace.rs` / `category.rs`，产物接口：`artifact.rs` 管读（`Target` / `parse_target` / `fetch` / `list`），`upload.rs` 管写（`put` / `create` / `remove`，`If-Match` 乐观锁），`transfer.rs` 管跨工作区搬运（`move_artifact`）。

## 入口的边界

入口不写算法，只解析参数、定位路径、把结果印出来。唯一例外是 `order next`：走一步的编排（开单、认下一步、判人 / AI、打发人做的）落在 `cli/handlers/`，执行那一段交给 [`workers`](workers/index.md)。发射一处：`--out` 落 `data` 那一栏，`--json` 印信封（`ok` / `lines` / `columns` / `rows` / `data`），人看的走 `lines`。

聚合与服务不得依赖入口层（`crate::cli`）。

## 扩展

- 加动作：在对应聚合写一个函数返回 `Outcome`，在这里注册子命令与选项。算法只落一次。
- 接 provider：另一条轴，落在入口、`health`、`chat` 与 `remote`，不动本地的定义、工单与判据。
- 开窗口：窗口与命令行共用动作算出的 `Outcome`，窗口只负责画，不重写算法。

## 测试

契约快照在 `tests/contract.rs`——子命令清单、`--json` 字段、依赖方向。

## 待定

`src/prompts.rs` 与 studio 的 `prompts.dart` 各有一份给智能体的两段话，头注释互相矛盾。合一还是各留一份，待定。
