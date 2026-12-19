//! 登录一组的子命令：保存、清除与查看访问令牌。

use clap::Subcommand;

#[derive(Subcommand)]
pub(crate) enum AuthCommand {
    /// 保存访问令牌到本地配置
    #[command(
        after_help = "例子：\n  qtcloud-work auth login my-token\n细节看 src/cli/docs/api-references/auth.md"
    )]
    Login {
        /// 访问令牌（provider 共享令牌或服务令牌）
        token: String,
    },
    /// 清除本地保存的访问令牌
    #[command(
        after_help = "例子：\n  qtcloud-work auth logout\n细节看 src/cli/docs/api-references/auth.md"
    )]
    Logout,
    /// 查看当前令牌与基地址配置
    #[command(
        after_help = "例子：\n  qtcloud-work auth status\n  qtcloud-work auth status --json\n细节看 src/cli/docs/api-references/auth.md"
    )]
    Status,
}
