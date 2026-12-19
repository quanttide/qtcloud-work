//! 工作流与工单那一组的子命令分派。

use super::super::{Cli, OrderCommand, RecordCommand, WorkflowCommand, emit, emit_export};
use crate::outcome::Outcome;
use crate::workspace::{LocalWorkspace, short};

/// 装载：三处位置由启动参数定，写动作另开账本。
fn locate(cli: &Cli) -> LocalWorkspace {
    LocalWorkspace::resolve(
        cli.root.as_deref(),
        cli.data.as_deref(),
        cli.workflows.as_deref(),
        cli.artifacts.as_deref(),
    )
}

/// 走下一步：开单、认下一步，人做的让开，其余交给执行器。
fn order_next(locate: &LocalWorkspace, name: &str, note: &str) -> Outcome {
    let mut order = match crate::order::open(locate, name) {
        Ok(order) => order,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let Some(step) = order.next_step().cloned() else {
        return Outcome::lines(true, vec!["所有步骤都走过了".to_string()]);
    };
    // 人做的步骤程序不抢着做：轮到人，做完用 `order done` 记一笔。
    if step.executor == crate::executor::HUMAN {
        return Outcome::lines(
            true,
            vec![
                format!("{}：这一步轮到你（人做的不替你做）", step.name),
                format!("做完记一笔：qtcloud-work order done {name} {}", step.name),
            ],
        );
    }
    let worker = crate::workers::agent::AgentWorker::new(&locate.root);
    worker.run(&mut order, &step, note)
}

pub(crate) fn workflow(args: &WorkflowCommand, cli: &Cli) -> i32 {
    let locate = locate(cli);
    match args {
        WorkflowCommand::Create {
            name,
            steps,
            note,
            from,
            as_name,
        } => match (name, from) {
            (Some(name), None) => {
                if !as_name.is_empty() {
                    return emit(
                        Outcome::lines(false, vec!["--as 只跟 --from 一起用".to_string()]),
                        cli,
                    );
                }
                let split: Vec<String> = steps
                    .split(',')
                    .map(|item| item.trim().to_string())
                    .filter(|item| !item.is_empty())
                    .collect();
                if cli.dry_run {
                    return emit(
                        Outcome::lines(
                            true,
                            vec![format!(
                                "预演：会写 {}（步骤 {}）",
                                locate
                                    .workflows_dir()
                                    .join(format!("{name}.yaml"))
                                    .display(),
                                split.join("、")
                            )],
                        ),
                        cli,
                    );
                }
                emit(
                    crate::workflow::workflow_create(&locate, name, &split, note),
                    cli,
                )
            }
            (None, Some(file)) => {
                if cli.dry_run {
                    return emit(
                        Outcome::lines(true, vec![format!("预演：会导入 {}", file.display())]),
                        cli,
                    );
                }
                emit(
                    crate::workflow::workflow_import(&locate, file, as_name),
                    cli,
                )
            }
            (Some(_), Some(_)) => emit(
                Outcome::lines(
                    false,
                    vec![
                        "工作流名与 --from 二者取一：给名字造步骤骨架，给 --from 从文件导入"
                            .to_string(),
                    ],
                ),
                cli,
            ),
            (None, None) => emit(
                Outcome::lines(
                    false,
                    vec!["要给工作流起个名字，或用 --from <文件> 导进来".to_string()],
                ),
                cli,
            ),
        },
        WorkflowCommand::Get { name, out } => match out {
            Some(target) => {
                if cli.dry_run {
                    return emit_export(
                        Outcome::lines(true, vec![format!("预演：会导出到 {}", target.display())]),
                        cli,
                    );
                }
                emit_export(crate::workflow::workflow_export(&locate, name, target), cli)
            }
            None => emit(crate::workflow::workflow_show(&locate, name), cli),
        },
        WorkflowCommand::List => emit(crate::workflow::workflow_list(&locate), cli),
        WorkflowCommand::Check { name } => {
            emit(crate::workflow::workflow_check(&locate, name), cli)
        }
    }
}

pub(crate) fn order(args: &OrderCommand, cli: &Cli) -> i32 {
    let locate = locate(cli);
    match args {
        OrderCommand::Create {
            name,
            workflow,
            description,
        } => {
            let flow = crate::workflow::open(&locate, workflow.trim());
            if !flow.exists() {
                return emit(
                    Outcome::lines(
                        false,
                        vec![format!(
                            "没有这条工作流：{}（qtcloud-work workflow list 看有哪些）",
                            short(&locate.root, &flow.file())
                        )],
                    ),
                    cli,
                );
            }
            if cli.dry_run {
                return emit(
                    Outcome::lines(
                        true,
                        vec![format!(
                            "预演：会开工单 {name}（账本 {}）",
                            locate.workorders_dir().display()
                        )],
                    ),
                    cli,
                );
            }
            emit(
                crate::order::order_create(&locate, name, workflow, description),
                cli,
            )
        }
        OrderCommand::Get { name } => emit(crate::order::order_show(&locate, name), cli),
        OrderCommand::List { workflow } => emit(crate::order::order_list(&locate, workflow), cli),
        OrderCommand::Next { name, note } => {
            if cli.dry_run {
                return emit(
                    Outcome::lines(true, vec![format!("预演：会走 {name} 的下一步")]),
                    cli,
                );
            }
            emit(order_next(&locate, name, note), cli)
        }
        OrderCommand::Done { name, step, note } => {
            if cli.dry_run {
                return emit(
                    Outcome::lines(true, vec![format!("预演：会记 {name} 的 {step}")]),
                    cli,
                );
            }
            emit(crate::order::order_done(&locate, name, step, note), cli)
        }
        OrderCommand::Record(RecordCommand::Create { name, words }) => {
            if cli.dry_run {
                return emit(
                    Outcome::lines(true, vec![format!("预演：会给 {name} 记日志")]),
                    cli,
                );
            }
            emit(crate::order::order_journal(&locate, name, words), cli)
        }
        OrderCommand::Delete { name } => {
            if cli.dry_run {
                return emit(
                    Outcome::lines(true, vec![format!("预演：会删白纸 {name}")]),
                    cli,
                );
            }
            emit(crate::order::order_delete(&locate, name), cli)
        }
    }
}
