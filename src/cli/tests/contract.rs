//! 契约快照：重构不该改掉人说得出、机器读得到的接口。
//!
//! 用例：一（起一件任务并走一步）、用例：二（三类判据）

mod common;

use common::{Fixture, bin};
use std::process::Command;

fn help(args: &[&str]) -> String {
    let out = Command::new(bin())
        .args(args)
        .output()
        .expect("跑 qtcloud-work --help");
    String::from_utf8_lossy(&out.stdout).into_owned()
}

/// 子命令清单：重构时增删子命令，快照会红，改的时候必须是有意的。
#[test]
fn 子命令清单是契约() {
    let text = help(&["--help"]);
    let mut names: Vec<String> = Vec::new();
    let mut inside = false;
    for line in text.lines() {
        if line.starts_with("Commands:") {
            inside = true;
            continue;
        }
        if !inside {
            continue;
        }
        if line.trim().is_empty() || line.starts_with("Options:") {
            break;
        }
        if let Some(name) = line.split_whitespace().next() {
            names.push(name.to_string());
        }
    }
    let want = [
        "document",
        "workspace",
        "category",
        "material",
        "workflow",
        "order",
        "chat",
        "auth",
        "message",
        "change",
        "artifact",
        "health",
        "help",
    ];
    for name in want {
        assert!(
            names.iter().any(|n| n == name),
            "少了子命令：{name}（现有 {names:?}）"
        );
    }
    assert_eq!(
        names.len(),
        want.len(),
        "子命令多了或少了，快照该跟着改（现有 {names:?}）"
    );
}

/// 命令面是「资源 + 动作」：导览里每条命令都写成 `<资源> <动作> [定位]`，动作只用五个词
/// 加保留的动词（audit / check / next / done / apply / record）。
#[test]
fn 导览按资源到动作的写法() {
    let fix = Fixture::new("help-shape");
    let out = fix.run(false, &["help"]);
    assert!(out.ok(), "{}", out.crop());
    let resources = [
        "document",
        "workspace",
        "category",
        "material",
        "workflow",
        "order",
        "chat",
        "auth",
        "message",
        "change",
        "artifact",
        "health",
        "help",
    ];
    let actions = [
        "list", "get", "create", "update", "delete", "audit", "check", "next", "done", "apply",
        "record", "login", "logout", "status", "move",
    ];
    let mut rows = 0;
    for line in out.stdout().lines() {
        if !line.starts_with("  ") {
            continue;
        }
        let mut words = line.split_whitespace();
        let Some(resource) = words.next() else {
            continue;
        };
        assert!(
            resources.contains(&resource),
            "导览里的资源名认不得：{line}"
        );
        // health / help / chat 是单条命令，没有动作词。
        if !matches!(resource, "health" | "help" | "chat") {
            let Some(action) = words.next() else {
                continue;
            };
            assert!(
                actions.contains(&action),
                "导览里的动作不是约定的那几个：{line}"
            );
        }
        rows += 1;
    }
    assert!(rows >= 30, "导览该列出全部命令，现有 {rows} 行");
}

/// 导览（`help`）列出全部命令：加命令忘了写进导览，这条会红。
#[test]
fn 导览列出全部命令() {
    let fix = Fixture::new("help");
    let out = fix.run(false, &["help"]);
    assert!(out.ok(), "help 没跑通: {}", out.crop());
    for name in [
        "document",
        "workspace",
        "category",
        "material",
        "workflow",
        "order",
        "chat",
        "auth",
        "message",
        "change",
        "artifact",
        "health",
        "help",
    ] {
        assert!(out.crop().contains(name), "导览少了 {name}: {}", out.crop());
    }
    let bad = fix.run(false, &["help", "查无此命令"]);
    assert!(!bad.ok(), "认不出的名字该报错: {}", bad.crop());
    assert!(
        out.crop().contains("白名单"),
        "导览要列出动作词白名单: {}",
        out.crop()
    );
    assert!(
        out.crop().contains("术语："),
        "导览末尾要有术语表: {}",
        out.crop()
    );
}

/// 每条命令的帮助里要有例子：加命令忘了写例子，这条会红。
#[test]
fn 每条命令的帮助都有例子() {
    let fix = Fixture::new("help-examples");
    for name in [
        "document",
        "workspace",
        "category",
        "material",
        "workflow",
        "order",
        "chat",
        "auth",
        "message",
        "change",
        "artifact",
        "help",
        "health",
    ] {
        let out = fix.run(false, &[name, "--help"]);
        assert!(out.ok(), "{name} --help 没跑通: {}", out.crop());
        let shown = format!("{}{}", out.crop(), out.crop());
        assert!(
            shown.contains("例子：") && shown.contains("qtcloud-work"),
            "{name} 的帮助里没有例子: {}",
            out.crop()
        );
    }
}

/// 接口参考覆盖全部子命令：加命令忘了写文档，这条会红。
#[test]
fn 接口参考覆盖全部子命令() {
    let docs = std::path::Path::new(env!("CARGO_MANIFEST_DIR")).join("docs/api-references");
    let index = std::fs::read_to_string(docs.join("index.md")).expect("读接口参考索引");
    let cases: [(&str, &[&str]); 13] = [
        ("document", &["document list"]),
        ("workspace", &["workspace list", "workspace audit"]),
        ("category", &["category list"]),
        ("material", &["material list"]),
        (
            "workflow",
            &[
                "workflow create",
                "workflow get",
                "workflow list",
                "workflow check",
            ],
        ),
        (
            "order",
            &[
                "order create",
                "order get",
                "order list",
                "order next",
                "order done",
                "order record create",
                "order delete",
            ],
        ),
        ("chat", &["chat "]),
        ("auth", &["auth login", "auth logout", "auth status"]),
        ("message", &["message list", "message create"]),
        ("change", &["change list", "change apply"]),
        (
            "artifact",
            &[
                "artifact list",
                "artifact get",
                "artifact create",
                "artifact update",
                "artifact move",
                "artifact delete",
            ],
        ),
        ("help", &["help "]),
        ("health", &["health"]),
    ];
    for (resource, usages) in cases {
        let file = docs.join(format!("{resource}.md"));
        let text = std::fs::read_to_string(&file)
            .unwrap_or_else(|_| panic!("缺接口参考：{}", file.display()));
        assert!(
            index.contains(&format!("[{resource}]({resource}.md)")),
            "接口参考索引里没列 {resource}.md"
        );
        for usage in usages {
            assert!(text.contains(usage), "{resource}.md 少了 `{usage}`");
        }
    }
}

/// --json 的字段是脚本依赖的契约，只加不改。
#[test]
fn json字段是契约() {
    let fix = Fixture::new("contract");
    fix.file("data/journal/README.md", "# 日志\n");

    let catalog = fix.run(false, &["document", "list", "--json"]);
    assert!(catalog.ok(), "{}", catalog.crop());
    for key in ["\"root\"", "\"count\"", "\"entries\""] {
        assert!(
            catalog.crop().contains(key),
            "document list --json 少了 {key}: {}",
            catalog.crop()
        );
    }

    // 缺资产时 audit 的退出码是 1，JSON 照样是契约
    let audit = fix.run(false, &["workspace", "audit", "--json"]);
    for key in ["\"root\"", "\"result\""] {
        assert!(
            audit.crop().contains(key),
            "workspace audit --json 少了 {key}: {}",
            audit.crop()
        );
    }

    let material = fix.run(false, &["material", "list", "--json"]);
    for key in ["\"count\"", "\"materials\""] {
        assert!(
            material.crop().contains(key),
            "material list --json 少了 {key}: {}",
            material.crop()
        );
    }

    // order 的 data 是新模型的契约：有 id / workflow_id / records，没有 v1 的 log / gates / start。
    let made = fix.run_ledger(&["workflow", "create", "试一条", "--steps", "一步"]);
    assert!(made.ok(), "{}", made.crop());
    let made = fix.run_ledger(&["order", "create", "试一条", "--workflow", "试一条"]);
    assert!(made.ok(), "{}", made.crop());
    let shown = fix.run_ledger(&["order", "get", "试一条", "--json"]);
    assert!(shown.ok(), "{}", shown.crop());
    for key in ["\"id\"", "\"workflow_id\"", "\"records\""] {
        assert!(
            shown.stdout().contains(key),
            "order --json 少了 {key}: {}",
            shown.crop()
        );
    }
    for gone in ["\"log\"", "\"gates\"", "\"start\""] {
        assert!(
            !shown.stdout().contains(gone),
            "order --json 不该再有 v1 字段 {gone}: {}",
            shown.crop()
        );
    }
}

/// 依赖方向：聚合、服务与装载都不依赖入口层（重构搬家时最容易被顺手破坏的一条）。
/// 分层只认一件事：一件东西是不是入口——`main.rs` / `cli.rs` / `cli/` / `help.rs` /
/// `prompts.rs` 之外，一件都不许引 `crate::cli`。扫 `src/` 自动收集，新增文件即入检。
#[test]
fn 动作层不依赖入口层() {
    let src = std::path::Path::new(env!("CARGO_MANIFEST_DIR")).join("src");
    for file in rust_files(&src) {
        let rel = file
            .strip_prefix(&src)
            .expect("在 src 下")
            .to_string_lossy()
            .replace('\\', "/");
        if 是入口(&rel) {
            continue;
        }
        let text = std::fs::read_to_string(&file).expect("读源码");
        assert!(
            !text.contains("crate::cli"),
            "{rel} 不该依赖入口模块 cli（聚合与服务要和入口层分开）"
        );
    }
}

fn 是入口(rel: &str) -> bool {
    matches!(rel, "main.rs" | "cli.rs" | "help.rs" | "prompts.rs") || rel.starts_with("cli/")
}

fn rust_files(dir: &std::path::Path) -> Vec<std::path::PathBuf> {
    let mut found = Vec::new();
    let Ok(entries) = std::fs::read_dir(dir) else {
        return found;
    };
    for entry in entries.flatten() {
        let path = entry.path();
        if path.is_dir() {
            found.extend(rust_files(&path));
        } else if path.extension().is_some_and(|ext| ext == "rs") {
            found.push(path);
        }
    }
    found
}
