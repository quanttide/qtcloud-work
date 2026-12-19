//! 远端动作共用的工作区名缺省解析。

use crate::workspace::LocalWorkspace;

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
