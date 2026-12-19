//! 对话一组的子命令：四个动作逐条对应 provider 的对话端点（建、列、看、删）。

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
        after_help = "例子：\n  qtcloud-work chat get 01J对话\n细节看 docs/api-references/chat.md"
    )]
    Get {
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
}
