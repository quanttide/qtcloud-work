//! 文档一组的子命令：按资产类别列条目、按名找文档，合在 `document list` 一个动作上。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum DocumentCommand {
    /// 不给名字按资产类别列全部条目；给名字按名找文档
    #[command(
        after_help = "例子：\n  qtcloud-work document list\n  qtcloud-work document list 材料\n  qtcloud-work document list 材料 --show\n细节看 src/cli/docs/api-references/document.md"
    )]
    List {
        /// 要找的名字；不给就按资产类别列工作区里的全部条目
        name: Option<String>,
        /// 连正文一起打印（只在给了名字时用）
        #[arg(long, requires = "name")]
        show: bool,
    },
}
