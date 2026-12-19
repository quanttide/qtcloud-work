//! 单一动作的对话：新建对话并发第一条消息（SSE 流式）。

use super::conversations;
use super::messages::send;
use crate::outcome::Outcome;
use crate::remote::Client;
use serde_json::json;

/// 新建对话并发一条消息；`--dry-run` 时只说会做什么，不发请求。
pub fn chat(
    client: &Client,
    message: &str,
    workspace: Option<&str>,
    stream: bool,
    dry_run: bool,
) -> Outcome {
    if message.trim().is_empty() {
        return Outcome::lines(false, vec!["消息不能为空".to_string()]);
    }
    if dry_run {
        let mut lines = vec![
            "预演：会新建对话并发一条消息".to_string(),
            format!("消息：{message}"),
        ];
        if let Some(name) = workspace {
            lines.push(format!("工作区：{name}"));
        }
        lines.push("不调用 provider（--dry-run）".to_string());
        let mut result = Outcome::lines(true, lines);
        result.data = Some(json!({
            "message": message,
            "workspace": workspace,
            "dryRun": true,
        }));
        return result;
    }
    let conversation = match conversations::create(client, None) {
        Ok(id) => id,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    if stream {
        eprintln!("对话：{conversation}");
    }
    send(
        client,
        &conversation,
        message,
        workspace.unwrap_or_default(),
        stream,
    )
}
