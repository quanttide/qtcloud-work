//! 工作区变更与写回，以及工作区名的缺省解析。

use super::client::{Client, encode_component};
use crate::outcome::Outcome;
use crate::workspace::LocalWorkspace;
use serde_json::{Value as Json, json};

/// 工作区名：`--workspace` 另指；不给就取本地工作区身份（`workspace.yaml`）的 `name`；
/// 两者都没有就把缺什么说清。
pub fn resolve_workspace(locate: &LocalWorkspace, given: Option<&str>) -> Result<String, String> {
    if let Some(name) = given.map(str::trim).filter(|name| !name.is_empty()) {
        return Ok(name.to_string());
    }
    let file = locate.identity_file();
    if !file.is_file() {
        return Err(format!(
            "缺工作区名：没给 `--workspace <工作区名>`，本地工作区身份 {} 也不在——用 `--workspace <工作区名>` 另指，或先跑一条会开账本的命令生成身份",
            file.display()
        ));
    }
    let text = std::fs::read_to_string(&file)
        .map_err(|error| format!("{} 读不了：{error}", file.display()))?;
    let workspace = crate::workspace::model::Workspace::parse(&text)
        .map_err(|error| format!("{}：{error}", file.display()))?;
    Ok(workspace.name)
}

/// 列工作区待确认变更。
pub fn changes(client: &Client, conversation: &str, workspace: &str) -> Outcome {
    match fetch_changes(client, conversation, workspace) {
        Ok(value) => render(&value, conversation, workspace, "工作区变更"),
        Err(error) => Outcome::lines(false, vec![error]),
    }
}

/// 写回产物；`--dry-run` 时只调 `changes`，把将要写回的条目印出来，不调 `apply`。
pub fn apply(client: &Client, conversation: &str, workspace: &str, dry_run: bool) -> Outcome {
    if dry_run {
        return match fetch_changes(client, conversation, workspace) {
            Ok(value) => {
                let mut result = render(&value, conversation, workspace, "预演（不调 apply）");
                let changes = value.get("changes").cloned().unwrap_or_else(|| json!([]));
                result.data = Some(json!({
                    "workspace": workspace,
                    "dryRun": true,
                    "changes": changes,
                }));
                result.lines.insert(
                    0,
                    format!(
                        "预演：只列将要写回的变更，不调 provider 的 apply（工作区：{workspace}）"
                    ),
                );
                result
            }
            Err(error) => Outcome::lines(false, vec![error]),
        };
    }
    let path = format!("/chat/{}/workspace/apply", encode_component(conversation));
    let body = json!({ "workspace": workspace });
    match client.post_json(&path, &body) {
        Ok(value) => {
            let applied = value.get("applied").and_then(Json::as_u64).unwrap_or(0);
            let mut result = render(&value, conversation, workspace, "已写回");
            result
                .lines
                .insert(0, format!("已写回 {applied} 项（工作区：{workspace}）"));
            result
        }
        Err(error) => Outcome::lines(false, vec![error]),
    }
}

fn fetch_changes(client: &Client, conversation: &str, workspace: &str) -> Result<Json, String> {
    let path = format!(
        "/chat/{}/workspace/changes?workspace={}",
        encode_component(conversation),
        encode_component(workspace)
    );
    client.get_json(&path)
}

fn render(value: &Json, conversation: &str, workspace: &str, heading: &str) -> Outcome {
    let items = value
        .get("changes")
        .and_then(Json::as_array)
        .cloned()
        .unwrap_or_default();
    let mut result = Outcome::new(true);
    result.columns = vec![
        "动作".to_string(),
        "类别".to_string(),
        "资源".to_string(),
        "路径".to_string(),
        "大小".to_string(),
    ];
    result.lines = vec![format!(
        "{heading}：工作区 {workspace}（对话 {conversation}）"
    )];
    for item in &items {
        let action = text(item, "action");
        let category = text(item, "category");
        let resource = text(item, "resource");
        let path = text(item, "path");
        let size = item
            .get("size")
            .map(|size| size.to_string())
            .unwrap_or_default();
        result.rows.push(vec![
            action.clone(),
            category.clone(),
            resource.clone(),
            path.clone(),
            size.clone(),
        ]);
        result.lines.push(format!(
            "  {action} {category}/{resource}（{size} 字节）{path}"
        ));
    }
    if items.is_empty() {
        result.lines.push("没有待写回的变更".to_string());
    }
    result.data = Some(value.clone());
    result
}

fn text(value: &Json, key: &str) -> String {
    value
        .get(key)
        .and_then(Json::as_str)
        .unwrap_or_default()
        .to_string()
}
