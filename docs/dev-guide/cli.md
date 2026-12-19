# cli 开发指南

CLI 的设计边界与一轮真实任务复盘后的处理结果。源码在 `src/cli`，命令参考在 `src/cli/docs/api-references/`。

## 命令面原则

- 资源 + 动作：一律 `<资源> <动作> [定位]`；动作只用 `list` / `get` / `create` / `update` / `delete` 五个词，非 CRUD 动作保留原动词归到所属资源下。
- `chat` 是单一动作：`chat <消息> [--workspace <工作区>]` 新建对话并发第一条消息，不做对话的增删改查。`health` 与 `help` 也是单条命令。

后续消息用 `message create`，历史用 `message list`，变更用 `change`。
- 跨工作区搬运直接走 `artifact move <类别>/<产物> --to <目标工作区>`，不进入单区的对话模型。
- 写动作支持 `--dry-run`；`--json` 结果信封与退出码 0 / 1 是契约，只加不改。

## 寻址与令牌

远端寻址链是“工作区 → 类别 → 产物”：`workspace list` → `category list --workspace <工作区>` → `artifact list <类别> --workspace <工作区>` → `artifact get`。当前 provider 与 CLI 都没有组织（org）层，工作区直接挂在账号下。

令牌优先级：环境变量 `QTCLOUD_WORK_TOKEN` > 本地配置 `$XDG_CONFIG_HOME/qtcloud-work/config.yaml`（缺省 `$HOME/.config/qtcloud-work/config.yaml`）。令牌用 `auth login <令牌>` 保存，文件权限在 Unix 下为 0600；`auth logout` 清除；`auth status` 只报来源与基地址，不回显令牌。基地址优先级：`--server` > `QTCLOUD_WORK_API_BASE_URL` > 默认网关。

## 已处理的问题

0.1.1-beta.1 按这次复盘处理了以下问题：

- 任务缺少直接动作且已有能力不可发现：补 `artifact move`、`workspace list`、`category list`，并把跨工作区搬运写进导览、README 与接口参考。
- 令牌管理缺失：补 `auth login / logout / status` 与本地配置，远端命令未设环境变量时也能读到令牌；缺令牌的错误同时给出 `auth login` 与 `export` 两种修法。
- 帮助文档路径不一致：命令帮助统一指向 `src/cli/docs/api-references/<资源>.md`，与仓库实际目录一致。
- 只读探路缺位：`workspace list` 与 `category list` 可在写路径之前验证连接、查看可见工作区与内容分组。
- 概念歧义：帮助、README 与接口参考写明没有 org 层，并给出“工作区 → 类别 → 产物”的寻址链。

## 未纳入本轮

- 组织（org）层：provider 与 CLI 都没有这层资源，是否引入需要先定模型再补命令。
- `change` 保持单工作区语义；跨工作区搬运由 `artifact move` 承担，`change apply` 不做跨区编排。
- CLI 仍用 `X-Qtcloud-Work-Token` 静态令牌头；provider 鉴权迁到身份云服务 JWT 的部分另案跟进。
