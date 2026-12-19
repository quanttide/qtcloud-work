//! 对话那一组的子命令分派：单一动作——新建对话并发第一条消息。

use super::super::{ChatCommand, Cli, emit};
use super::remote::{connect, locate};
use crate::chat;
use crate::outcome::Outcome;
use crate::remote::resolve_workspace_optional;

pub(crate) fn chat(args: &ChatCommand, cli: &Cli) -> i32 {
    let client = match connect(cli) {
        Ok(client) => client,
        Err(code) => return code,
    };
    let workspace = match resolve_workspace_optional(&locate(cli), args.workspace.as_deref()) {
        Ok(workspace) => workspace,
        Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
    };
    emit(
        chat::chat(
            &client,
            &args.message,
            workspace.as_deref(),
            !cli.json,
            cli.dry_run,
        ),
        cli,
    )
}
