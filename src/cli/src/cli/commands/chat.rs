//! 对话一组的子命令：八个动作逐条对应 provider 的 `/chat*` 八个端点。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum ChatCommand {
    /// 新建一个对话
    #[command(
        after_help = "例子：\n  qtcloud-work chat create\n  qtcloud-work chat create --title 整理资料\n细节看 docs/api-references/chat.md"
    )]
    Create {
        /// 对话标题（可省；省了由首条消息生成）
        #[arg(long)]
        title: Option<String>,
    },
    /// 列出全部对话
    #[command(
        after_help = "例子：\n  qtcloud-work chat list\n  qtcloud-work chat list --json\n细节看 docs/api-references/chat.md"
    )]
    List,
    /// 看一个对话的信息
    #[command(
        after_help = "例子：\n  qtcloud-work chat show 01J对话\n细节看 docs/api-references/chat.md"
    )]
    Show {
        /// 对话标识
        conversation: String,
    },
    /// 删除对话与消息历史
    #[command(
        after_help = "例子：\n  qtcloud-work chat delete 01J对话\n细节看 docs/api-references/chat.md"
    )]
    Delete {
        /// 对话标识
        conversation: String,
    },
    /// 看消息历史
    #[command(
        after_help = "例子：\n  qtcloud-work chat messages 01J对话\n细节看 docs/api-references/chat.md"
    )]
    Messages {
        /// 对话标识
        conversation: String,
    },
    /// 发一条消息：流式印 token，工具事件走标准错误
    #[command(
        after_help = "例子：\n  qtcloud-work chat send 01J对话 总结一下\n  qtcloud-work chat send 01J对话 总结一下 --workspace daily\n细节看 docs/api-references/chat.md"
    )]
    Send {
        /// 对话标识
        conversation: String,
        /// 发给对话的消息
        message: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
    /// 列出工作区里待写回的产物变更
    #[command(
        after_help = "例子：\n  qtcloud-work chat changes 01J对话\n  qtcloud-work chat changes 01J对话 --workspace daily\n细节看 docs/api-references/chat.md"
    )]
    Changes {
        /// 对话标识
        conversation: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
    /// 把工作区变更写回产物；--dry-run 只列不写
    #[command(
        after_help = "例子：\n  qtcloud-work chat apply 01J对话\n  qtcloud-work chat apply 01J对话 --workspace daily --dry-run\n细节看 docs/api-references/chat.md"
    )]
    Apply {
        /// 对话标识
        conversation: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
}
