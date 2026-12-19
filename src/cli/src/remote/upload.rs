//! provider 产物接口（写）：整份上传、新建（先确认不存在）与删除。
//!
//! 写带 `If-Match` 时按乐观锁比 ETag，不符回 409；删除幂等，回 204。

use super::artifact::{Target, fetch, path, text};
use super::client::Client;
use crate::outcome::Outcome;
use serde_json::{Value as Json, json};
use std::path::Path;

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

/// 新建一个产物：先读一次确认不存在（存在就报冲突并提示改用 `artifact update`），
/// 再整份上传；`--dry-run` 时不读也不传，只说要建什么。
pub fn create(
    client: &Client,
    workspace: &str,
    target: &Target,
    file: &Path,
    dry_run: bool,
) -> Outcome {
    if !dry_run {
        match fetch(client, workspace, target) {
            Ok(_) => {
                return Outcome::lines(
                    false,
                    vec![format!(
                        "产物已存在：{}/{}（工作区 {workspace}）——要整份替换改用 `qtcloud-work artifact update {}/{} <文件>`",
                        target.category, target.artifact, target.category, target.artifact
                    )],
                );
            }
            Err(error) if error.contains("HTTP 404") => {}
            Err(error) => return Outcome::lines(false, vec![error]),
        }
    }
    put(client, workspace, target, file, None, dry_run)
}

/// 删除一个产物（幂等，回 204）；`--dry-run` 时只说要删什么，不发请求。
pub fn remove(client: &Client, workspace: &str, target: &Target, dry_run: bool) -> Outcome {
    if dry_run {
        let mut result = Outcome::new(true);
        result.lines = vec![
            format!(
                "预演：将删除产物 {}/{}（工作区 {workspace}）",
                target.category, target.artifact
            ),
            "不调用 provider（--dry-run）".to_string(),
        ];
        result.data = Some(json!({
            "workspace": workspace,
            "category": target.category,
            "artifact": target.artifact,
            "dryRun": true,
        }));
        return result;
    }
    match client.delete(&path(workspace, target)) {
        Ok(()) => {
            let mut result = Outcome::new(true);
            result.lines = vec![format!(
                "已删产物：{}/{}（工作区 {workspace}）",
                target.category, target.artifact
            )];
            result.data = Some(json!({
                "workspace": workspace,
                "category": target.category,
                "artifact": target.artifact,
                "deleted": true,
            }));
            result
        }
        Err(error) => Outcome::lines(false, vec![error]),
    }
}
