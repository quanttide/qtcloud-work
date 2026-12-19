//! 导览：按用途把命令分组，列成一张人读得懂的清单。
//!
//! 与 `--help` 的分工：`--help` 是某个命令的选项全集（机器生成的用法），
//! `help` 是这份导览——先告诉你有哪些命令、各属于哪一组，再看细节。
//! 命令面是「资源 + 动作」：按资源分组，动作只用 list / get / create / update / delete
//! 五个词，非 CRUD 动作只留白名单（见 [`guide`]）。

use crate::outcome::Outcome;

/// 一组命令：分组名 + 组里每条的「名字、一句话」。
const GROUPS: &[(&str, &[(&str, &str)])] = &[
    (
        "文档（工作区）",
        &[
            ("document list", "按资产类别列工作区里的全部条目"),
            (
                "document list <名字> [--show]",
                "按名找文档（--show 连正文一起看）",
            ),
        ],
    ),
    (
        "工作区",
        &[
            ("workspace list", "列出 provider 上可见的工作区"),
            ("workspace audit [--make]", "审计资产表与工作区"),
            ("material list [<路径>…]", "材料的四字段与阶段"),
        ],
    ),
    (
        "类别（provider）",
        &[("category list [--workspace 工作区]", "列工作区内的类别")],
    ),
    (
        "工作流（定义侧）",
        &[
            ("workflow create <名字> --steps 甲,乙", "写一条工作流"),
            (
                "workflow create --from <文件> [--as 名字]",
                "导进来一条工作流文件",
            ),
            ("workflow list", "有哪些工作流"),
            (
                "workflow get <名字> [--out <文件>]",
                "看步骤、谁执行、几条判据；给 --out 存成文件带走",
            ),
            (
                "workflow check <名字>",
                "定义核对：路径在区内、小节有判据覆盖",
            ),
        ],
    ),
    (
        "工单（执行侧）",
        &[
            ("order list", "有哪些工单、进度、下一步"),
            ("order create <名字> --workflow <工作流>", "开工单"),
            ("order get <名字>", "封面加全量流水"),
            ("order next <名字>", "走下一步"),
            ("order done <名字> <步骤>", "人记一笔（闸门放行走这里）"),
            ("order record create <名字> <一段话>", "日志收叙事"),
            ("order delete <名字>", "删一张白纸（有账不销）"),
        ],
    ),
    (
        "对话（provider）",
        &[(
            "chat <消息> [--workspace 工作区]",
            "新建对话并发一条消息（SSE 流式）",
        )],
    ),
    (
        "登录（provider）",
        &[
            ("auth login <令牌>", "保存访问令牌到本地配置"),
            ("auth logout", "清除本地保存的令牌"),
            ("auth status", "查看令牌与基地址配置"),
        ],
    ),
    (
        "消息（provider）",
        &[
            ("message list <对话>", "看消息历史"),
            (
                "message create <对话> <消息> [--workspace 工作区]",
                "发消息（SSE 流式）",
            ),
        ],
    ),
    (
        "变更（provider）",
        &[
            (
                "change list <对话> [--workspace 工作区]",
                "列工作区待写回的变更",
            ),
            (
                "change apply <对话> [--workspace 工作区]",
                "写回产物（--dry-run 只列不写）",
            ),
        ],
    ),
    (
        "产物（provider）",
        &[
            (
                "artifact list <类别> [--workspace 工作区]",
                "列类别下的产物元信息",
            ),
            (
                "artifact get <类别>/<产物> [--workspace 工作区]",
                "读产物正文到标准输出（--json 走信封）",
            ),
            (
                "artifact create <类别>/<产物> <文件> [--workspace 工作区]",
                "新建产物（已存在即冲突，改用 update）",
            ),
            (
                "artifact update <类别>/<产物> <文件> [--workspace 工作区] [--if-match ETag]",
                "整份替换产物（--dry-run 只说不传）",
            ),
            (
                "artifact move <类别>/<产物> --to <目标工作区> [--workspace 源工作区]",
                "把产物从源工作区移到目标工作区",
            ),
            (
                "artifact delete <类别>/<产物> [--workspace 工作区]",
                "删除产物（幂等，回 204）",
            ),
        ],
    ),
    (
        "其他",
        &[("health", "探活已部署的 provider"), ("help", "这份导览")],
    ),
];

/// 按话题给一句要点；认不出的话题就说没有这条。
pub fn topic(name: &str) -> Option<Vec<String>> {
    let name = name.trim();
    for (group, items) in GROUPS {
        for (usage, what) in *items {
            if usage.split_whitespace().next() == Some(name) {
                return Some(vec![
                    format!("{usage}——{what}（{group}）"),
                    format!(
                        "细则看 `qtcloud-work {name} --help`，契约看 src/cli/docs/api-references/{name}.md"
                    ),
                ]);
            }
        }
    }
    None
}

/// 导览：四处位置、按资源分组的命令、下一步。
pub fn guide() -> Outcome {
    let mut result = Outcome::new(true);
    result.lines = vec![
        "量潮工作云命令行——把知识工作做成可执行的编排。".to_string(),
        "命令面：资源 + 动作（list / get / create / update / delete 五个词）。".to_string(),
        String::new(),
    ];
    result.columns = vec!["组".to_string(), "命令".to_string(), "做什么".to_string()];
    for (group, items) in GROUPS {
        result.lines.push((*group).to_string());
        for (usage, what) in *items {
            result.lines.push(format!("  {usage:56} {what}"));
            result
                .rows
                .push(vec![group.to_string(), usage.to_string(), what.to_string()]);
        }
        result.lines.push(String::new());
    }
    result.lines.push(
        "四处位置：--root 工作区 / --data 账本 / --workflows 工作流目录 / --artifacts 产物落点（缺省见 `--help`）。"
            .to_string(),
    );
    result.lines.push(
        "令牌：`qtcloud-work auth login <令牌>` 存本地配置，或设环境变量 QTCLOUD_WORK_TOKEN；基地址 `--server` > QTCLOUD_WORK_API_BASE_URL > 默认网关。"
            .to_string(),
    );
    result.lines.push(
        "动作词：五个 CRUD 词之外只留白名单——workspace audit、workflow check、order next、order done、change apply、artifact move、auth login、auth logout、auth status；order record 是工单下的子资源，动作用 create。"
            .to_string(),
    );
    result.lines.push(
        "术语：工作区——一次工作的边界；类别——工作区内的内容分组；产物——报告与日志等落产物落点的内容；材料——data/journal 与 data/profile 下的 md。"
            .to_string(),
    );
    result.lines.push(
        "术语：工作流——过程的定义；工单——一次行程的账本；封面——工单开头写死的凭证与时刻；流水——只增不改的记录；判据——挂在步骤上的完成条件；闸门——等人类放行的判据项。"
            .to_string(),
    );
    result.lines.push("话题：`qtcloud-work help <资源>` 看它一句话要点；`qtcloud-work <命令> --help` 看全部选项。".to_string());
    result
}
