//! provider 产物接口：按 `<类别>/<产物>` 读正文、整份上传。
//!
//! 路径 `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`：
//! 读 200 时正文原样回来（不是 JSON），响应头带 `ETag`；写带 `If-Match` 时按
//! 乐观锁比 ETag，不符回 409。

use super::client::{Client, encode_component};
use crate::outcome::Outcome;
use serde_json::{Value as Json, json};
use std::path::Path;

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

/// 整份上传一个产物；`--dry-run` 时只说要写什么，不发请求。
pub fn put(
    client: &Client,
    workspace: &str,
    target: &Target,
    file: &Path,
    if_match: Option<&str>,
    dry_run: bool,
) -> Outcome {
    let bytes = match std::fs::read(file) {
        Ok(bytes) => bytes,
        Err(error) => {
            return Outcome::lines(
                false,
                vec![format!("读不了要上传的文件 {}：{error}", file.display())],
            );
        }
    };
    let bytes_len = bytes.len();
    if dry_run {
        let mut result = Outcome::new(true);
        result.lines = vec![
            format!(
                "预演：将上传产物 {}/{}（{bytes_len} 字节，工作区 {workspace}）",
                target.category, target.artifact
            ),
            "不调用 provider（--dry-run）".to_string(),
        ];
        if let Some(etag) = if_match {
            result.lines.push(format!("  If-Match：{etag}"));
        }
        result.data = Some(json!({
            "workspace": workspace,
            "category": target.category,
            "artifact": target.artifact,
            "size": bytes_len,
            "ifMatch": if_match,
            "dryRun": true,
        }));
        return result;
    }
    match client.put_body(&path(workspace, target), &bytes, if_match) {
        Ok(value) => {
            let etag = text(&value, "etag");
            let size = value
                .get("size")
                .and_then(Json::as_u64)
                .unwrap_or(bytes_len as u64);
            let updated_at = text(&value, "updatedAt");
            let mut line = format!(
                "已上传产物：{}/{}（工作区 {workspace}，{size} 字节）",
                target.category, target.artifact
            );
            if !etag.is_empty() {
                line.push_str(&format!("，ETag {etag}"));
            }
            let mut result = Outcome::new(true);
            result.lines = vec![line];
            result.data = Some(json!({
                "workspace": workspace,
                "category": target.category,
                "artifact": target.artifact,
                "etag": etag,
                "size": size,
                "updatedAt": updated_at,
            }));
            result
        }
        Err(error) if error.contains("HTTP 409") => {
            Outcome::lines(false, vec![format!("产物上传冲突：{error}")])
        }
        Err(error) => Outcome::lines(false, vec![error]),
    }
}

fn path(workspace: &str, target: &Target) -> String {
    format!(
        "/workspaces/{}/categories/{}/artifacts/{}",
        encode_component(workspace),
        encode_component(&target.category),
        encode_component(&target.artifact)
    )
}

fn text(value: &Json, key: &str) -> String {
    value
        .get(key)
        .and_then(Json::as_str)
        .unwrap_or_default()
        .to_string()
}
