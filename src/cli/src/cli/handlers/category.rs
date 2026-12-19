//! 类别那一组的子命令分派：列 provider 工作区内的类别。

use super::super::{CategoryCommand, Cli};
use super::remote::{connect, with_workspace};
use crate::remote;

pub(crate) fn category(args: &CategoryCommand, cli: &Cli) -> i32 {
    let client = match connect(cli) {
        Ok(client) => client,
        Err(code) => return code,
    };
    match args {
        CategoryCommand::List { workspace } => with_workspace(cli, workspace, |name| {
            remote::list_categories(&client, name)
        }),
    }
}
