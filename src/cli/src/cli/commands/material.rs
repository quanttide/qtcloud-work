//! 材料一组的子命令：列材料的四字段与阶段。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum MaterialCommand {
    /// 列材料的四字段与阶段
    #[command(
        after_help = "例子：\n  qtcloud-work material list\n  qtcloud-work material list data/journal/iGuo/2026-09-11.md\n细节看 src/cli/docs/api-references/material.md"
    )]
    List {
        /// 要看的路径；不给就扫 data/journal 与 data/profile 下的 md
        paths: Vec<String>,
    },
}
