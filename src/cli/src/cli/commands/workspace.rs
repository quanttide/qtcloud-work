//! 工作区一组的子命令：审计资产表与工作区（核对动作，保留 audit 一词）。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum WorkspaceCommand {
    /// 审计工作区：资产表有而工作区无、工作区有而未登记
    #[command(
        after_help = "例子：\n  qtcloud-work workspace audit\n  qtcloud-work workspace audit --make --dry-run\n细节看 docs/api-references/workspace.md"
    )]
    Audit {
        /// 补建缺的文档格
        #[arg(long)]
        make: bool,
    },
}
