//! 产物那一组的子命令分派：列、读、建、改、删都走 provider 的产物接口。

use super::super::{ArtifactCommand, Cli, emit};
use super::remote::{connect, locate, with_workspace};
use crate::outcome::Outcome;
use crate::remote::{self, Client};
use serde_json::json;
use std::io::Write;

pub(crate) fn artifact(args: &ArtifactCommand, cli: &Cli) -> i32 {
    let client = match connect(cli) {
        Ok(client) => client,
        Err(code) => return code,
    };
    match args {
        ArtifactCommand::List {
            category,
            workspace,
        } => with_workspace(cli, workspace, |name| remote::list(&client, name, category)),
        ArtifactCommand::Get { target, workspace } => get(&client, target, workspace, cli),
        ArtifactCommand::Create {
            target,
            file,
            workspace,
        } => write_target(&client, target, workspace, cli, |client, name, parsed| {
            remote::create(client, name, parsed, file, cli.dry_run)
        }),
        ArtifactCommand::Update {
            target,
            file,
            workspace,
            if_match,
        } => write_target(&client, target, workspace, cli, |client, name, parsed| {
            remote::put(client, name, parsed, file, if_match.as_deref(), cli.dry_run)
        }),
        ArtifactCommand::Move {
            target,
            workspace,
            to,
        } => {
            let parsed = match remote::parse_target(target) {
                Ok(parsed) => parsed,
                Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
            };
            let destination = to.trim();
            if destination.is_empty() {
                return emit(
                    Outcome::lines(false, vec!["要给目标工作区：--to <目标工作区>".to_string()]),
                    cli,
                );
            }
            with_workspace(cli, workspace, |name| {
                remote::move_artifact(&client, name, destination, &parsed, cli.dry_run)
            })
        }
        ArtifactCommand::Delete { target, workspace } => {
            write_target(&client, target, workspace, cli, |client, name, parsed| {
                remote::remove(client, name, parsed, cli.dry_run)
            })
        }
    }
}

/// 写动作共用的一段：解析 `<类别>/<产物>`、取工作区名，再交给动作。
fn write_target<F>(
    client: &Client,
    raw_target: &str,
    workspace: &Option<String>,
    cli: &Cli,
    action: F,
) -> i32
where
    F: FnOnce(&Client, &str, &remote::Target) -> Outcome,
{
    let parsed = match remote::parse_target(raw_target) {
        Ok(parsed) => parsed,
        Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
    };
    with_workspace(cli, workspace, |name| action(client, name, &parsed))
}

fn get(client: &Client, raw_target: &str, workspace: &Option<String>, cli: &Cli) -> i32 {
    let target: remote::Target = match remote::parse_target(raw_target) {
        Ok(target) => target,
        Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
    };
    let locate = locate(cli);
    let name = match remote::resolve_workspace(&locate, workspace.as_deref()) {
        Ok(name) => name,
        Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
    };
    let fetched: remote::Fetched = match remote::fetch(client, &name, &target) {
        Ok(fetched) => fetched,
        Err(error) => return emit(failed(error), cli),
    };
    if cli.json {
        let mut result = Outcome::new(true);
        result.lines = vec![format!(
            "产物：{}/{}（工作区 {name}）",
            target.category, target.artifact
        )];
        result.data = Some(json!({
            "workspace": name,
            "category": target.category,
            "artifact": target.artifact,
            "etag": fetched.etag,
            "content": String::from_utf8_lossy(&fetched.body).into_owned(),
        }));
        return emit(result, cli);
    }
    if let Some(out) = &cli.out {
        if let Some(parent) = out.parent() {
            let _ = std::fs::create_dir_all(parent);
        }
        if let Err(error) = std::fs::write(out, &fetched.body) {
            eprintln!("{} 写不了：{error}", out.display());
            return 1;
        }
    }
    let mut stdout = std::io::stdout();
    match stdout.write_all(&fetched.body).and_then(|_| stdout.flush()) {
        Ok(()) => 0,
        Err(error) => {
            eprintln!("写标准输出失败：{error}");
            1
        }
    }
}

fn failed(error: String) -> Outcome {
    if error.contains("HTTP 404") {
        Outcome::lines(false, vec![format!("产物不存在：{error}")])
    } else {
        Outcome::lines(false, vec![error])
    }
}
