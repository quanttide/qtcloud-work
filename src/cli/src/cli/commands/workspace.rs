//! 工作区一组的子命令：远端列工作区与本地审计（核对动作，保留 audit 一词）。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum WorkspaceCommand {
    /// 列出 provider 上可见的工作区（需设 QTCLOUD_WORK_TOKEN）
    #[command(
        after_help = "例子：\n  qtcloud-work workspace list\n  qtcloud-work workspace list --json\n细节看 src/cli/docs/api-references/workspace.md"
    )]
    List,
    /// 审计工作区：资产表有而工作区无、工作区有而未登记
    #[command(
        after_help = "例子：\n  qtcloud-work workspace audit\n  qtcloud-work workspace audit --make --dry-run\n细节看 src/cli/docs/api-references/workspace.md"
    )]
    Audit {
        /// 补建缺的文档格
        #[arg(long)]
        make: bool,
    },
}
