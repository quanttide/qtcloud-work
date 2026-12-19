//! 产物一组的子命令：两个动作对应 provider 产物接口的读与写。

use clap::Subcommand;
use std::path::PathBuf;

#[derive(Subcommand)]
pub(crate) enum ArtifactCommand {
    /// 读一个工作区产物：默认把正文原样印到标准输出
    #[command(
        after_help = "例子：\n  qtcloud-work artifact get report/review.md\n  qtcloud-work artifact get report/review.md --workspace daily --json\n细节看 docs/api-references/artifact.md"
    )]
    Get {
        /// <类别>/<产物>：第一个 / 前是类别，后面整段是产物名（允许点和连字符）
        target: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
    /// 上传一份产物正文（整份替换）；给了 --if-match 按 ETag 乐观锁比
    #[command(
        after_help = "例子：\n  qtcloud-work artifact put report/review.md ./review.md\n  qtcloud-work artifact put report/review.md ./review.md --if-match \"ABC123\"\n细节看 docs/api-references/artifact.md"
    )]
    Put {
        /// <类别>/<产物>：第一个 / 前是类别，后面整段是产物名（允许点和连字符）
        target: String,
        /// 要上传的文件（整份正文）
        file: PathBuf,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
        /// 乐观锁：带 If-Match 头比较 ETag，不符回 409
        #[arg(long = "if-match")]
        if_match: Option<String>,
    },
}
