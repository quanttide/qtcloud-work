//! 对话：单一动作——新建对话并发第一条消息，流式印回复。

use clap::Args;

#[derive(Args)]
pub(crate) struct ChatCommand {
    /// 发给助理的消息
    pub(crate) message: String,
    /// provider 工作区名（缺省取本地 workspace.yaml 的 name；两者都没有就不带工作区上下文）
    #[arg(long)]
    pub(crate) workspace: Option<String>,
}
