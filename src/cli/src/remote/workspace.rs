//! 远端动作共用的工作区名缺省解析，以及列 provider 上的工作区。

use super::artifact::text;
use super::client::Client;
use crate::outcome::Outcome;
use crate::workspace::LocalWorkspace;
use serde_json::Value as Json;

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

/// 可选的工作区名：`--workspace` 另指；不给时本地身份在就用，不在就返回 `None`。
pub fn resolve_workspace_optional(
    locate: &LocalWorkspace,
    given: Option<&str>,
) -> Result<Option<String>, String> {
    if let Some(name) = given.map(str::trim).filter(|name| !name.is_empty()) {
        return Ok(Some(name.to_string()));
    }
    let file = locate.identity_file();
    if !file.is_file() {
        return Ok(None);
    }
    let text = std::fs::read_to_string(&file)
        .map_err(|error| format!("{} 读不了：{error}", file.display()))?;
    let workspace = crate::workspace::model::Workspace::parse(&text)
        .map_err(|error| format!("{}：{error}", file.display()))?;
    Ok(Some(workspace.name).filter(|name| !name.trim().is_empty()))
}

/// 列 provider 上的全部工作区（只读，带令牌）。
pub fn list(client: &Client) -> Outcome {
    let value = match client.get_json("/workspaces") {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let items = value
        .get("workspaces")
        .and_then(Json::as_array)
        .cloned()
        .unwrap_or_default();
    let mut result = Outcome::new(true);
    result.columns = vec![
        "工作区".to_string(),
        "标题".to_string(),
        "说明".to_string(),
        "更新时间".to_string(),
    ];
    result.lines = vec![format!("工作区（{} 个）", items.len())];
    for item in &items {
        let name = text(item, "name");
        let title = text(item, "title");
        let description = text(item, "description");
        let updated = text(item, "updated_at");
        result.rows.push(vec![
            name.clone(),
            title.clone(),
            description.clone(),
            updated.clone(),
        ]);
        result.lines.push(format!("  {name}  {title}  {updated}"));
    }
    if items.is_empty() {
        result.lines.push("还没有工作区".to_string());
    }
    result.data = Some(value);
    result
}
