//! provider 产物接口（读）：按 `<类别>/<产物>` 读正文，按类别列产物元信息。
//!
//! 路径 `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`：
//! 读 200 时正文原样回来（不是 JSON），响应头带 `ETag`；列目录是
//! `GET …/categories/{category}/artifacts`，回 `{artifacts:[{name,size,etag,updated_at}]}`。
//! 写动作（整份上传、新建、删除）在 [`super::upload`]。

use super::client::{Client, encode_component};
use crate::outcome::Outcome;
use serde_json::Value as Json;

/// 一个产物引用：类别与产物名。
pub struct Target {
    pub category: String,
    pub artifact: String,
}

/// 读到的产物：响应头里的 ETag 原值与正文。
pub struct Fetched {
    pub etag: Option<String>,
    pub body: Vec<u8>,
}

/// 解析 `<类别>/<产物>`：第一个 `/` 前是类别，后面整段是产物名。
pub fn parse_target(raw: &str) -> Result<Target, String> {
    let Some((category, artifact)) = raw.split_once('/') else {
        return Err(format!(
            "产物名要写成 <类别>/<产物>（如 report/review.md）：{raw}"
        ));
    };
    if category.is_empty() || artifact.is_empty() {
        return Err(format!(
            "产物名要写成 <类别>/<产物>（类别与产物名都不能空）：{raw}"
        ));
    }
    Ok(Target {
        category: category.to_string(),
        artifact: artifact.to_string(),
    })
}

/// 读一个产物：200 正文原样带回，ETag 取响应头原值。
pub fn fetch(client: &Client, workspace: &str, target: &Target) -> Result<Fetched, String> {
    let response = client.get_body(&path(workspace, target))?;
    Ok(Fetched {
        etag: response.etag,
        body: response.body,
    })
}

/// 列一个类别下的产物元信息：`GET …/categories/{category}/artifacts`。
pub fn list(client: &Client, workspace: &str, category: &str) -> Outcome {
    let url = format!(
        "/workspaces/{}/categories/{}/artifacts",
        encode_component(workspace),
        encode_component(category)
    );
    let value = match client.get_json(&url) {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let items = value
        .get("artifacts")
        .and_then(Json::as_array)
        .cloned()
        .unwrap_or_default();
    let mut result = Outcome::new(true);
    result.columns = vec![
        "产物".to_string(),
        "大小".to_string(),
        "ETag".to_string(),
        "更新时间".to_string(),
    ];
    result.lines = vec![format!(
        "产物类别：{category}（工作区 {workspace}，{} 个）",
        items.len()
    )];
    for item in &items {
        let name = text(item, "name");
        let size = item.get("size").and_then(Json::as_u64).unwrap_or(0);
        let etag = text(item, "etag");
        let updated = text(item, "updated_at");
        result.rows.push(vec![
            name.clone(),
            size.to_string(),
            etag.clone(),
            updated.clone(),
        ]);
        result
            .lines
            .push(format!("  {name}  {size} 字节  {etag}  {updated}"));
    }
    if items.is_empty() {
        result.lines.push(format!(
            "这个类别下还没有产物：qtcloud-work artifact create {category}/<产物> <文件>"
        ));
    }
    result.data = Some(value);
    result
}

pub(super) fn path(workspace: &str, target: &Target) -> String {
    format!(
        "/workspaces/{}/categories/{}/artifacts/{}",
        encode_component(workspace),
        encode_component(&target.category),
        encode_component(&target.artifact)
    )
}

pub(super) fn text(value: &Json, key: &str) -> String {
    value
        .get(key)
        .and_then(Json::as_str)
        .unwrap_or_default()
        .to_string()
}
