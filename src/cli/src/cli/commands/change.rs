//! 变更一组的子命令：对话写下的工作区产物变更（列与写回）。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum ChangeCommand {
    /// 列出工作区里待写回的产物变更
    #[command(
        after_help = "例子：\n  qtcloud-work change list 01J对话\n  qtcloud-work change list 01J对话 --workspace daily\n细节看 src/cli/docs/api-references/change.md"
    )]
    List {
        /// 对话标识
        conversation: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
    /// 把工作区变更写回产物；--dry-run 只列不写
    #[command(
        after_help = "例子：\n  qtcloud-work change apply 01J对话\n  qtcloud-work change apply 01J对话 --workspace daily --dry-run\n细节看 src/cli/docs/api-references/change.md"
    )]
    Apply {
        /// 对话标识
        conversation: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
}
