//! 工作区与导览那一组的子命令分派：文档（列与找）、工作区审计、材料、导览、探活。

use super::super::{Cli, DocumentCommand, MaterialCommand, WorkspaceCommand, emit};
use super::remote::connect;
use crate::artifact;
use crate::audit;
use crate::catalog;
use crate::health;
use crate::help;
use crate::material;
use crate::outcome::Outcome;
use crate::search;
use crate::workspace::local;

pub(crate) fn help(topic: Option<&str>, cli: &Cli) -> i32 {
    match topic {
        Some(name) => match help::topic(name) {
            Some(lines) => emit(Outcome::lines(true, lines), cli),
            None => emit(
                Outcome::lines(
                    false,
                    vec![format!(
                        "没有这条命令：{name}（`qtcloud-work help` 看全部）"
                    )],
                ),
                cli,
            ),
        },
        None => emit(help::guide(), cli),
    }
}

pub(crate) fn health(cli: &Cli) {
    health::health(&health::resolve_base(&cli.server), cli.json);
}

/// 文档：不给名字＝按资产类别列全部条目（原 catalog）；给名字＝按名找文档（原 search）。
pub(crate) fn document(args: &DocumentCommand, cli: &Cli) -> i32 {
    let root = local::root(cli.root.as_deref());
    match args {
        DocumentCommand::List { name, show } => match name {
            Some(name) => {
                let result = search::search(&root, name, *show)
                    .with_first(format!("工作区：{}", root.display()));
                emit(result, cli)
            }
            None => emit(
                catalog::catalog(&root).with_first(format!("工作区：{}", root.display())),
                cli,
            ),
        },
    }
}

/// 工作区：列 provider 上的工作区，或审计本地资产表与工作区。
pub(crate) fn workspace(args: &WorkspaceCommand, cli: &Cli) -> i32 {
    match args {
        WorkspaceCommand::List => {
            let client = match connect(cli) {
                Ok(client) => client,
                Err(code) => return code,
            };
            emit(crate::remote::list_workspaces(&client), cli)
        }
        WorkspaceCommand::Audit { make } => audit(*make, cli),
    }
}

fn audit(make: bool, cli: &Cli) -> i32 {
    let root = local::root(cli.root.as_deref());
    if cli.dry_run {
        let missing = artifact::missing(&root);
        let mut lines = vec![
            format!("工作区：{}", root.display()),
            "预演：不落盘".to_string(),
        ];
        lines.extend(
            missing
                .iter()
                .map(|a| format!("会补建：{}（{}）", a.category, a.name)),
        );
        return emit(Outcome::lines(true, lines), cli);
    }
    emit(
        audit::audit(&root, make).with_first(format!("工作区：{}", root.display())),
        cli,
    )
}

pub(crate) fn material(args: &MaterialCommand, cli: &Cli) -> i32 {
    let root = local::root(cli.root.as_deref());
    match args {
        MaterialCommand::List { paths } => {
            let paths = if paths.is_empty() {
                None
            } else {
                Some(paths.as_slice())
            };
            emit(
                material::material(&root, paths).with_first(format!("工作区：{}", root.display())),
                cli,
            )
        }
    }
}
