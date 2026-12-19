//! 变更那一组的子命令分派：列工作区变更与写回产物，逻辑落 `src/chat`。

use super::super::{ChangeCommand, Cli};
use super::remote::{connect, with_workspace};
use crate::chat;

pub(crate) fn change(args: &ChangeCommand, cli: &Cli) -> i32 {
    let client = match connect(cli) {
        Ok(client) => client,
        Err(code) => return code,
    };
    match args {
        ChangeCommand::List {
            conversation,
            workspace,
        } => with_workspace(cli, workspace, |name| {
            chat::changes(&client, conversation, name)
        }),
        ChangeCommand::Apply {
            conversation,
            workspace,
        } => with_workspace(cli, workspace, |name| {
            chat::apply(&client, conversation, name, cli.dry_run)
        }),
    }
}
