//! 消息那一组的子命令分派：消息历史与发言落 `src/chat`。

use super::super::{Cli, MessageCommand, emit};
use super::remote::{connect, with_workspace};
use crate::chat;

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
        } => with_workspace(cli, workspace, |name| {
            chat::send(&client, conversation, message, name, !cli.json)
        }),
    }
}
