//! 对话那一组的子命令分派：令牌装载与工作区名解析在入口层，八个动作落 `src/chat`。

use super::super::{ChatCommand, Cli, emit};
use crate::chat::{self, Client};
use crate::outcome::Outcome;
use crate::workspace::LocalWorkspace;

fn locate(cli: &Cli) -> LocalWorkspace {
    LocalWorkspace::resolve(
        cli.root.as_deref(),
        cli.data.as_deref(),
        cli.workflows.as_deref(),
        cli.artifacts.as_deref(),
    )
}

fn with_workspace<F>(cli: &Cli, workspace: &Option<String>, action: F) -> i32
where
    F: FnOnce(&str) -> Outcome,
{
    let locate = locate(cli);
    match chat::resolve_workspace(&locate, workspace.as_deref()) {
        Ok(name) => emit(action(&name), cli),
        Err(error) => emit(Outcome::lines(false, vec![error]), cli),
    }
}

pub(crate) fn chat(args: &ChatCommand, cli: &Cli) -> i32 {
    let client = match Client::from_env(&cli.server) {
        Ok(client) => client,
        Err(error) => {
            eprintln!("错误：{error}");
            return 1;
        }
    };
    match args {
        ChatCommand::Create { title } => emit(chat::create(&client, title.as_deref()), cli),
        ChatCommand::List => emit(chat::list(&client), cli),
        ChatCommand::Show { conversation } => emit(chat::show(&client, conversation), cli),
        ChatCommand::Delete { conversation } => emit(chat::delete(&client, conversation), cli),
        ChatCommand::Messages { conversation } => emit(chat::messages(&client, conversation), cli),
        ChatCommand::Send {
            conversation,
            message,
            workspace,
        } => with_workspace(cli, workspace, |name| {
            chat::send(&client, conversation, message, name, !cli.json)
        }),
        ChatCommand::Changes {
            conversation,
            workspace,
        } => with_workspace(cli, workspace, |name| {
            chat::changes(&client, conversation, name)
        }),
        ChatCommand::Apply {
            conversation,
            workspace,
        } => with_workspace(cli, workspace, |name| {
            chat::apply(&client, conversation, name, cli.dry_run)
        }),
    }
}
