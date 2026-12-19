//! 类别一组的子命令：列 provider 工作区内的类别。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum CategoryCommand {
    /// 列工作区内的类别（需设 QTCLOUD_WORK_TOKEN）
    #[command(
        after_help = "例子：\n  qtcloud-work category list\n  qtcloud-work category list --workspace daily\n细节看 src/cli/docs/api-references/category.md"
    )]
    List {
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
}
