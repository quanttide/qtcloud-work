//! 远端那几组共用的入口小件：定位本地工作区、按 `--workspace` 取工作区名、打包客户端。

use super::super::{Cli, emit};
use crate::outcome::Outcome;
use crate::remote::{Client, resolve_workspace};
use crate::workspace::LocalWorkspace;

pub(crate) fn locate(cli: &Cli) -> LocalWorkspace {
    LocalWorkspace::resolve(
        cli.root.as_deref(),
        cli.data.as_deref(),
        cli.workflows.as_deref(),
        cli.artifacts.as_deref(),
    )
}

pub(crate) fn with_workspace<F>(cli: &Cli, workspace: &Option<String>, action: F) -> i32
where
    F: FnOnce(&str) -> Outcome,
{
    let locate = locate(cli);
    match resolve_workspace(&locate, workspace.as_deref()) {
        Ok(name) => emit(action(&name), cli),
        Err(error) => emit(Outcome::lines(false, vec![error]), cli),
    }
}

/// 打包远端客户端：缺令牌时印错误并回退出码 1，不静默退回本地。
pub(crate) fn connect(cli: &Cli) -> Result<Client, i32> {
    Client::from_env(&cli.server).map_err(|error| {
        eprintln!("错误：{error}");
        1
    })
}
