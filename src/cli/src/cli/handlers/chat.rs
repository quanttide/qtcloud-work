//! 对话那一组的子命令分派：令牌装载与工作区名解析在入口层，四个动作为建、列、看、删。

use super::super::{ChatCommand, Cli, emit};
use super::remote::connect;
use crate::chat;

pub(crate) fn chat(args: &ChatCommand, cli: &Cli) -> i32 {
    let client = match connect(cli) {
        Ok(client) => client,
        Err(code) => return code,
    };
    match args {
        ChatCommand::Create { title } => emit(chat::create(&client, title.as_deref()), cli),
        ChatCommand::List => emit(chat::list(&client), cli),
        ChatCommand::Get { conversation } => emit(chat::show(&client, conversation), cli),
        ChatCommand::Delete { conversation } => emit(chat::delete(&client, conversation), cli),
    }
}
