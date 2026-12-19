//! provider 类别接口（读）：列工作区内的类别。

use super::artifact::text;
use super::client::{Client, encode_component};
use crate::outcome::Outcome;
use serde_json::Value as Json;

/// 列工作区内的类别：`GET /workspaces/{workspace}/categories`，回 `{categories:[{name}]}`。
pub fn list(client: &Client, workspace: &str) -> Outcome {
    let url = format!("/workspaces/{}/categories", encode_component(workspace));
    let value = match client.get_json(&url) {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let items = value
        .get("categories")
        .and_then(Json::as_array)
        .cloned()
        .unwrap_or_default();
    let mut result = Outcome::new(true);
    result.columns = vec!["类别".to_string()];
    result.lines = vec![format!("类别（工作区 {workspace}，{} 个）", items.len())];
    for item in &items {
        let name = text(item, "name");
        result.rows.push(vec![name.clone()]);
        result.lines.push(format!("  {name}"));
    }
    if items.is_empty() {
        result.lines.push(format!(
            "这个工作区还没有类别：qtcloud-work artifact create <类别>/<产物> <文件> --workspace {workspace}"
        ));
    }
    result.data = Some(value);
    result
}
