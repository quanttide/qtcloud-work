//! 场景：命令面换代的几处参数搬运——`workflow get --out` 原样带走、`workflow create --from`
//! 导入、`order record create` 记日志，以及 `workflow create` 名字与 `--from` 二者取一的挡法。

mod common;

use common::{Fixture, read};

const FLOW: &str = "name: 试一条\ndescription: 试\nsteps:\n- name: 甲\n  description: 第一步\n";

#[test]
fn workflow_get带out原样导出() {
    let fix = Fixture::new("get-out");
    fix.workflow("试一条", FLOW);
    let target = fix.root.join("带走的.yaml");
    let exported = fix.run_ledger(&[
        "workflow",
        "get",
        "试一条",
        "--out",
        target.to_str().unwrap(),
    ]);
    assert!(exported.ok(), "{}", exported.crop());
    assert_eq!(
        read(&target),
        FLOW,
        "--out 是导出落点：文件里是工作流原文，不是结果信封"
    );
}

#[test]
fn workflow_create带from导入并可另起名字() {
    let fix = Fixture::new("create-from");
    let source = fix.root.join("来源.yaml");
    common::write(
        &source,
        "name: 来源\ndescription: 试\nsteps:\n- name: 甲\n  description: 第一步\n",
    );
    let imported = fix.run_ledger(&[
        "workflow",
        "create",
        "--from",
        source.to_str().unwrap(),
        "--as",
        "另一条",
    ]);
    assert!(imported.ok(), "{}", imported.crop());
    assert!(
        fix.flows.join("另一条.yaml").is_file(),
        "导入后落工作流目录"
    );

    let neither = fix.run_ledger(&["workflow", "create"]);
    assert!(!neither.ok(), "{}", neither.crop());
    assert!(neither.crop().contains("--from"), "{}", neither.crop());

    let both = fix.run_ledger(&[
        "workflow",
        "create",
        "甲",
        "--from",
        source.to_str().unwrap(),
    ]);
    assert!(!both.ok(), "{}", both.crop());
    assert!(both.crop().contains("二者取一"), "{}", both.crop());
}

#[test]
fn order_record_create记日志() {
    let fix = Fixture::new("record-create");
    fix.workflow("试一条", FLOW);
    let made = fix.run_ledger(&["order", "create", "试单", "--workflow", "试一条"]);
    assert!(made.ok(), "{}", made.crop());
    let recorded = fix.run_ledger(&["order", "record", "create", "试单", "这次为什么这么做"]);
    assert!(recorded.ok(), "{}", recorded.crop());
    let journal = read(&fix.root.join("artifacts/journal/试单.md"));
    assert!(
        journal.contains("这次为什么这么做"),
        "日志收叙事：{journal}"
    );
}
