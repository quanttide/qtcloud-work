//! provider 产物跨工作区搬运：先读源正文、确认目标不存在、写目标，最后删源。
//!
//! provider 没有原子搬运接口，目标写入后删源失败会说明两边状态；`--dry-run` 时不发请求。

use super::artifact::{Target, fetch, path, text};
use super::client::Client;
use crate::outcome::Outcome;
use serde_json::{Value as Json, json};

/// 把一个产物从源工作区移到目标工作区。
pub fn move_artifact(
    client: &Client,
    source: &str,
    destination: &str,
    target: &Target,
    dry_run: bool,
) -> Outcome {
    if source == destination {
        return Outcome::lines(false, vec![format!("源工作区和目标工作区相同：{source}")]);
    }
    if dry_run {
        let mut result = Outcome::lines(
            true,
            vec![
                format!(
                    "预演：将产物 {}/{} 从工作区 {source} 移到 {destination}",
                    target.category, target.artifact
                ),
                "不调用 provider（--dry-run）".to_string(),
            ],
        );
        result.data = Some(json!({
            "source": source,
            "destination": destination,
            "category": target.category,
            "artifact": target.artifact,
            "dryRun": true,
        }));
        return result;
    }
    let fetched = match fetch(client, source, target) {
        Ok(fetched) => fetched,
        Err(error) if error.contains("HTTP 404") => {
            return Outcome::lines(
                false,
                vec![format!(
                    "源产物不存在：{}/{}（工作区 {source}）",
                    target.category, target.artifact
                )],
            );
        }
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    match fetch(client, destination, target) {
        Ok(_) => {
            return Outcome::lines(
                false,
                vec![format!(
                    "目标产物已存在：{}/{}（工作区 {destination}）——先删除或换一个名字",
                    target.category, target.artifact
                )],
            );
        }
        Err(error) if error.contains("HTTP 404") => {}
        Err(error) => return Outcome::lines(false, vec![error]),
    }
    let written = match client.put_body(&path(destination, target), &fetched.body, None) {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let etag = text(&written, "etag");
    let size = written
        .get("size")
        .and_then(Json::as_u64)
        .unwrap_or(fetched.body.len() as u64);
    match client.delete(&path(source, target)) {
        Ok(()) => {
            let mut result = Outcome::lines(
                true,
                vec![format!(
                    "已移动产物：{}/{}（工作区 {source} → {destination}，{size} 字节）",
                    target.category, target.artifact
                )],
            );
            result.data = Some(json!({
                "source": source,
                "destination": destination,
                "category": target.category,
                "artifact": target.artifact,
                "size": size,
                "etag": etag,
                "moved": true,
            }));
            result
        }
        Err(error) => {
            let mut result = Outcome::lines(
                false,
                vec![
                    format!(
                        "已把产物写入目标工作区 {destination}，但删除源工作区 {source} 的产物失败：{error}"
                    ),
                    "源产物还在，目标已有同一份内容；清理源产物后即可完成移动。".to_string(),
                ],
            );
            result.data = Some(json!({
                "source": source,
                "destination": destination,
                "category": target.category,
                "artifact": target.artifact,
                "size": size,
                "etag": etag,
                "moved": false,
            }));
            result
        }
    }
}
