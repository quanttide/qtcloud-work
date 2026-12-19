# cli 开发指南

CLI 的设计边界，以及一轮真实任务复盘、一次易用性评审之后的处理结果。源码在 `src/cli`，命令参考在 `src/cli/docs/api-references/`。

## 命令面原则

- 资源 + 动作：一律 `<资源> <动作> [定位]`；动作用 `list` / `get` / `create` / `update` / `delete` 五个词，非 CRUD 动作只留白名单，清单由 `help` 导览列出。
- `chat` 是单一动作：`chat <消息> [--workspace <工作区>]` 新建对话并发第一条消息，不做对话的增删改查。`health` 与 `help` 也是单条命令。
- 跨工作区搬运直接走 `artifact move <类别>/<产物> --to <目标工作区>`，不进入单区的对话模型。
- 写动作支持 `--dry-run`；`--json` 结果信封与退出码 0 / 1 是契约，只加不改。

后续消息用 `message create`，历史用 `message list`，变更用 `change`。

## 寻址与令牌

远端寻址链是“工作区 → 类别 → 产物”：`workspace list` → `category list --workspace <工作区>` → `artifact list <类别> --workspace <工作区>` → `artifact get`。当前 provider 与 CLI 都没有组织（org）层，工作区直接挂在账号下。

令牌优先级：环境变量 `QTCLOUD_WORK_TOKEN` > 本地配置 `$XDG_CONFIG_HOME/qtcloud-work/config.yaml`（缺省 `$HOME/.config/qtcloud-work/config.yaml`）。令牌用 `auth login <令牌>` 保存，文件权限在 Unix 下为 0600；`auth logout` 清除；`auth status` 只报来源与基地址，不回显令牌。基地址优先级：`--server` > `QTCLOUD_WORK_API_BASE_URL` > 默认网关。

## 易用性评审（0.1.1-beta.1）

口径：评审只看二进制自身的输出——`--help`、各子命令的 `--help`、`qtcloud-work help`，不读源码。复核后按两类记：beta.1 上仍成立的问题，与评审时已不成立的问题。

| 评审点 | beta.1 实际 |
| :-- | :-- |
| 动作词约定与实际命令不符 | 成立 |
| `document list` 兼做按名查找 | 成立 |
| `chat`、`health` 不在资源分组 | 成立 |
| 帮助指向 `src/cli/docs/` 相对路径 | 成立 |
| 通用选项在每个子命令重印 | 成立 |
| `--dry-run` 出现在只读命令 | 成立 |
| 术语无释义 | 成立 |
| 顶层与导览自称不一致 | 成立 |
| `health --help` 缺例子 | 不成立：已有例子 |
| `order` 的 `done` 漏标 `<步骤>` | 不成立：`order done --help` 有 `<NAME> <STEP>`；`order --help` 只印子命令名与一句话，是 clap 的默认呈现 |

### 动作词约定

**背景**
`--help` 声明动作只用五个词，实际另有 `audit` / `check` / `next` / `done` / `apply` / `move` / `login` / `logout` / `status`，说明与实际集合对不上，用户无法据此预测新资源用什么动作名。

**选项**
- 保持现状，把说明改成「非 CRUD 动作按资源而定」：零改动，仍不可预测。
- 改成「五个 CRUD 词 + 白名单」，在 `--help` 与 `help` 列出白名单：只改文字，能预测。
- 把 `audit` / `check` / `move` 等归约成 CRUD：`check` 不是 `get`，部分语义会变模糊。

**影响**
白名单不改命令面，不破脚本契约；白名单本身会随命令面变化，要用契约测试钉住。

**建议**
取白名单，按资源列出：`workspace audit`、`workflow check`、`order next` / `done`、`order record create`、`change apply`、`artifact move`、`auth login` / `logout` / `status`。定义收紧为「核对、流转、搬运、凭证管理，且无法用五个词准确表达」。

### `document list` 的二义

**背景**
`document list` 不给名字就列条目，给名字就按名查找；`--show` 只在带名字时有意义。同一条命令随参数有无改变语义。

**选项**
- 保持，并在文档里说明二义：零改动。
- 拆成 `document list`（只列）与 `document get <名字> [--show]`：动作单一，且与 `workflow` / `order` / `artifact` 的 `get` 一致。

**影响**
拆分是破面，要改测试、帮助、README 与迁移表；alpha 期「一次改净」的做法到这里改为「minor 破面 + CHANGELOG 迁移表」。

**建议**
下一个 minor 拆分：`list` 只列，`get` 按名取一份。

### `chat` 与 `health` 的位置

**背景**
`chat <消息>` 与 `health` 是单条命令，不在资源 + 动作的分组里；`chat` 实际做两件事——新建对话、发第一条消息。

**选项**
- 保持单条命令，在 `--help` 与导览里明确「单条命令」这一类。
- 改成 `conversation create`：词法一致，但等于把「建对话」与「发第一条消息」塞进一个 `create`，且与 `chat` 收紧为单一动作的既定定位冲突。

**影响**
保持的代价是多记两个特例；改名的代价是回到资源 + 动作，名字仍不准确。

**建议**
保持。导览里单列「单条命令：chat、health、help」，`chat` 的一句话写明它做两件事。

### 帮助里的细则路径

**背景**
每个子命令结尾写「细节看 `src/cli/docs/api-references/xxx.md`」；二进制分发到用户手里后，工作目录里没有这个路径，指引落空。

**选项**
- 指向仓库或文档站的在线地址。
- 把接口参考嵌进二进制，`help <资源>` 直接印全文。
- 保留源码相对路径。

**影响**
在线地址零成本，但依赖网络与地址稳定；内嵌要加构建步骤与二进制体积；源码路径对最终用户等于没有。

**建议**
近期换成在线地址，`help <资源>` 保留一句要点；中期再评估内嵌。

### 通用选项重印

**背景**
`--root` / `--data` / `--workflows` / `--artifacts` / `--json` / `--out` / `--dry-run` / `--server` 在每个子命令帮助里全量重印，子命令自己的选项被淹。

**选项**
- 保持：一页看全，复制单条命令不用翻顶层帮助。
- 给通用选项设帮助分组，排在子命令自己的选项之后。
- 在子命令里隐藏通用选项，只留一句指针。

**影响**
分组只改呈现，不改契约；隐藏会让人在单条命令上找不到 `--json`。

**建议**
先分组，不隐藏。

### 只读命令上的 `--dry-run`

**背景**
`--dry-run` 是全局选项，`list`、`get`、`health`、`auth status` 上也出现，语义为空。

**选项**
- 保持全局，在帮助里注明只对写动作生效。
- 改为每个写命令单独定义：更准确，但选项定义分散，且会变成破面。

**影响**
保持的代价是多一句说明；拆分会让 `--dry-run` 不再能统一放在命令前。

**建议**
保持，并在 `--help` 与接口参考里写明生效范围。

### 术语

**背景**
导览通篇用工单、流水、封面、判据、闸门、材料、产物，没有一处解释这些词指什么。

**选项**
- 在 `help` 末尾加一张短术语表。
- 让 `help <术语>` 也能查到：当前 topic 只按命令首词匹配，要扩展查找。
- 只在用户指南里解释。

**影响**
末尾加表成本最低；扩展 topic 要多一层匹配，且术语可能与命令名重名。

**建议**
先加末尾术语表，并指向用户指南的工作流、工单两篇。

### 自我命名

**背景**
顶层 `--help` 写「量潮办公云 CLI」，`help` 导览写「量潮工作云命令行」，同一产品两处名称与定位不同。

**选项**
- 统一为「量潮办公云 CLI」。
- 统一为「量潮工作云 CLI」。
- 两处都换成仓库名「qtcloud-work CLI」。

**影响**
只改文案，无破面。产品名归用户，改名要先对齐已定名。

**建议**
统一为「量潮办公云 CLI」，与「办公云 Lite」同源；若产品名另有定名，以定名为准。

### 细节

**背景**
`order --help` 的子命令清单只印名字与一句话，`done` 的参数要进 `order done --help` 才看得到。

**选项**
- 保持 clap 默认呈现。
- 在 `order` 组里 `done` 的一句话带上参数形态。

**影响**
只改文案。

**建议**
`done` 的一句话补 `<名字> <步骤>`，其余不动。

## 整改清单

可以直接动手的事项，按成本从低到高：

- 统一两处产品名。
- `help` 导览单列「单条命令」（`chat`、`health`、`help`）。
- 帮助里的细则路径换成在线地址；`--dry-run` 注明只对写动作生效。
- 通用选项设帮助分组，子命令自己的选项排前。
- `order` 的 `done` 一句话补参数形态。
- `document list` 拆分（下一个 minor，随迁移表）。

## 已处理的问题

0.1.1-beta.1 按这次复盘处理了以下问题：

- 任务缺少直接动作且已有能力不可发现：补 `artifact move`、`workspace list`、`category list`，并把跨工作区搬运写进导览、README 与接口参考。
- 令牌管理缺失：补 `auth login / logout / status` 与本地配置，远端命令未设环境变量时也能读到令牌；缺令牌的错误同时给出 `auth login` 与 `export` 两种修法。
- 帮助文档路径不一致：命令帮助统一指向 `src/cli/docs/api-references/<资源>.md`，与仓库实际目录一致。
- 只读探路缺位：`workspace list` 与 `category list` 可在写路径之前验证连接、查看可见工作区与内容分组。
- 概念歧义：帮助、README 与接口参考写明没有 org 层，并给出“工作区 → 类别 → 产物”的寻址链。

beta.1 之后又做了一轮文档对齐：接口参考按实际命令补齐 `artifact move`、`workflow` 动作数、`message` 的可缺省工作区与 `help` 的分组；用户指南补 provider 只读寻址；契约测试新增「接口参考覆盖全部子命令」。

按评审先落地两项：`--help` 与 `help` 的动作词说明改为「五个 CRUD 词 + 白名单」并列出白名单；`help` 末尾加术语表（工作区、类别、产物、材料、工作流、工单、封面、流水、判据、闸门）。

## 未纳入本轮

- 组织（org）层：provider 与 CLI 都没有这层资源，是否引入需要先定模型再补命令。
- `change` 保持单工作区语义；跨工作区搬运由 `artifact move` 承担，`change apply` 不做跨区编排。
- CLI 仍用 `X-Qtcloud-Work-Token` 静态令牌头；provider 鉴权迁到身份云服务 JWT 的部分另案跟进。
- 不把 `chat` 改成 `conversation create`：`chat` 的定位是单一动作，改名会与既定定位冲突。
