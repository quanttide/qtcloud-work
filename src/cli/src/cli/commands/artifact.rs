//! 产物一组的子命令：五个动作对应 provider 产物接口的列、读、建、改、删。

use clap::Subcommand;
use std::path::PathBuf;

#[derive(Subcommand)]
pub(crate) enum ArtifactCommand {
    /// 列一个类别下的产物元信息
    #[command(
        after_help = "例子：\n  qtcloud-work artifact list report\n  qtcloud-work artifact list report --workspace daily --json\n细节看 src/cli/docs/api-references/artifact.md"
    )]
    List {
        /// 类别：`<类别>/<产物>` 里第一个 / 前的那一段
        category: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
    /// 读一个工作区产物：默认把正文原样印到标准输出
    #[command(
        after_help = "例子：\n  qtcloud-work artifact get report/review.md\n  qtcloud-work artifact get report/review.md --workspace daily --json\n细节看 src/cli/docs/api-references/artifact.md"
    )]
    Get {
        /// <类别>/<产物>：第一个 / 前是类别，后面整段是产物名（允许点和连字符）
        target: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
    /// 新建一个产物：先读一次确认不存在，存在则报冲突并提示改用 artifact update
    #[command(
        after_help = "例子：\n  qtcloud-work artifact create report/review.md ./review.md\n  qtcloud-work artifact create report/review.md ./review.md --workspace daily\n细节看 src/cli/docs/api-references/artifact.md"
    )]
    Create {
        /// <类别>/<产物>：第一个 / 前是类别，后面整段是产物名（允许点和连字符）
        target: String,
        /// 要上传的文件（整份正文）
        file: PathBuf,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
    /// 整份替换一份产物正文；给了 --if-match 按 ETag 乐观锁比
    #[command(
        after_help = "例子：\n  qtcloud-work artifact update report/review.md ./review.md\n  qtcloud-work artifact update report/review.md ./review.md --if-match \"ABC123\"\n细节看 src/cli/docs/api-references/artifact.md"
    )]
    Update {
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
    /// 把产物从源工作区移到目标工作区
    #[command(
        after_help = "例子：\n  qtcloud-work artifact move report/review.md --workspace daily --to archive\n  qtcloud-work artifact move report/review.md --workspace daily --to archive --dry-run\n细节看 src/cli/docs/api-references/artifact.md"
    )]
    Move {
        /// <类别>/<产物>：第一个 / 前是类别，后面整段是产物名（允许点和连字符）
        target: String,
        /// 源工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
        /// 目标工作区名
        #[arg(long)]
        to: String,
    },
    /// 删除一个产物（幂等，回 204）
    #[command(
        after_help = "例子：\n  qtcloud-work artifact delete report/review.md\n  qtcloud-work artifact delete report/review.md --workspace daily --dry-run\n细节看 src/cli/docs/api-references/artifact.md"
    )]
    Delete {
        /// <类别>/<产物>：第一个 / 前是类别，后面整段是产物名（允许点和连字符）
        target: String,
        /// provider 工作区名（缺省取本地 workspace.yaml 的 name）
        #[arg(long)]
        workspace: Option<String>,
    },
}
