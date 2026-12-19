//! 消息那一组的子命令分派：消息历史与发言落 `src/chat`。

use super::super::{Cli, MessageCommand, emit};
use super::remote::{connect, locate};
use crate::chat;
use crate::outcome::Outcome;
use crate::remote::resolve_workspace_optional;

pub(crate) fn message(args: &MessageCommand, cli: &Cli) -> i32 {
    let client = match connect(cli) {
        Ok(client) => client,
        Err(code) => return code,
    };
    match args {
        MessageCommand::List { conversation } => emit(chat::messages(&client, conversation), cli),
        MessageCommand::Create {
            conversation,
            message,
            workspace,
        } => {
            let name = match resolve_workspace_optional(&locate(cli), workspace.as_deref()) {
                Ok(name) => name,
                Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
            };
            emit(
                chat::send(
                    &client,
                    conversation,
                    message,
                    name.as_deref().unwrap_or_default(),
                    !cli.json,
                ),
                cli,
            )
        }
    }
}
