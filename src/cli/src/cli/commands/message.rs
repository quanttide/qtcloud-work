//! 消息一组的子命令：对话里的消息历史与发言（两个动作对应 provider 的 `/messages` 端点）。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum MessageCommand {
    /// 看消息历史
    #[command(
        after_help = "例子：\n  qtcloud-work message list 01J对话\n细节看 src/cli/docs/api-references/message.md"
    )]
    List {
        /// 对话标识
        conversation: String,
    },
    /// 发一条消息：流式印 token，工具事件走标准错误
    #[command(
        after_help = "例子：\n  qtcloud-work message create 01J对话 总结一下\n  qtcloud-work message create 01J对话 总结一下 --workspace daily\n细节看 src/cli/docs/api-references/message.md"
    )]
    Create {
        /// 对话标识
        conversation: String,
        /// 发给对话的消息
        message: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name；两者都没有就不带工作区上下文）
        #[arg(long)]
        workspace: Option<String>,
    },
}
