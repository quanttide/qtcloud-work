//! 消息历史与发言（SSE 流式）。

use crate::outcome::Outcome;
use crate::remote::{Client, encode_component};
use serde_json::{Value as Json, json};

/// 列消息历史：正序。
pub fn messages(client: &Client, conversation: &str) -> Outcome {
    let path = format!("/chat/{}/messages", encode_component(conversation));
    let value = match client.get_json(&path) {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let items = value
        .get("messages")
        .and_then(Json::as_array)
        .cloned()
        .unwrap_or_default();
    let mut result = Outcome::new(true);
    result.columns = vec![
        "角色".to_string(),
        "内容".to_string(),
        "工作区".to_string(),
        "时间".to_string(),
    ];
    for item in &items {
        let role = text(item, "role");
        let content = text(item, "content");
        let workspace = text(item, "workspace");
        let created = text(item, "createdAt");
        result.rows.push(vec![
            role.clone(),
            content.clone(),
            workspace.clone(),
            created.clone(),
        ]);
        let suffix = if workspace.is_empty() {
            String::new()
        } else {
            format!("［工作区 {workspace}］")
        };
        result
            .lines
            .push(format!("{role}{suffix}  {created}  {content}"));
    }
    if items.is_empty() {
        result.lines = vec!["还没有消息：qtcloud-work message create <对话> <消息>".to_string()];
    }
    result.data = Some(value);
    result
}

/// 发一条消息：SSE 的 `token` 逐块印到标准输出（不换行），工具事件走标准错误；
/// `--json` 时不往标准输出流式印字，只在 `data` 里交 `{conversation, reply}`。
pub fn send(
    client: &Client,
    conversation: &str,
    message: &str,
    workspace: &str,
    stream: bool,
) -> Outcome {
    if message.trim().is_empty() {
        return Outcome::lines(false, vec!["消息不能为空".to_string()]);
    }
    let path = format!("/chat/{}/messages", encode_component(conversation));
    let body = json!({ "message": message, "workspace": workspace });
    let mut reply = String::new();
    let mut failed: Option<String> = None;
    let mut on_event = |event: &str, data: &str| -> Result<(), String> {
        match event {
            "token" => {
                let chunk = token_text(data);
                if !chunk.is_empty() {
                    reply.push_str(&chunk);
                    if stream {
                        use std::io::Write;
                        print!("{chunk}");
                        let _ = std::io::stdout().flush();
                    }
                }
            }
            "tool_start" => eprintln!("工具开始：{}", tool_target(data)),
            "tool_end" => eprintln!("工具结束：{}", tool_target(data)),
            "error" => failed = Some(error_text(data)),
            _ => {}
        }
        Ok(())
    };
    if let Err(error) = client.stream(&path, &body, &mut on_event) {
        return Outcome::lines(false, vec![error]);
    }
    if let Some(error) = failed {
        return Outcome::lines(false, vec![format!("消息处理失败：{error}")]);
    }
    let mut result = Outcome::new(true);
    if !stream {
        result.lines = vec![format!("对话：{conversation}"), format!("回复：{reply}")];
    }
    result.data = Some(json!({ "conversation": conversation, "reply": reply }));
    result
}

fn token_text(data: &str) -> String {
    match serde_json::from_str::<Json>(data) {
        Ok(Json::String(text)) => text,
        Ok(Json::Object(map)) => {
            for key in ["text", "delta", "content"] {
                if let Some(text) = map.get(key).and_then(Json::as_str) {
                    return text.to_string();
                }
            }
            String::new()
        }
        _ => String::new(),
    }
}

fn error_text(data: &str) -> String {
    match serde_json::from_str::<Json>(data) {
        Ok(Json::String(text)) if !text.trim().is_empty() => text.trim().to_string(),
        Ok(Json::Object(map)) => {
            for key in ["message", "error", "text"] {
                if let Some(value) = map.get(key) {
                    if let Some(text) = value.as_str()
                        && !text.trim().is_empty()
                    {
                        return text.trim().to_string();
                    }
                    if let Some(text) = value.get("message").and_then(Json::as_str)
                        && !text.trim().is_empty()
                    {
                        return text.trim().to_string();
                    }
                }
            }
            data.trim().to_string()
        }
        _ if !data.trim().is_empty() => data.trim().to_string(),
        _ => "消息处理失败".to_string(),
    }
}

fn tool_target(data: &str) -> String {
    if let Ok(Json::Object(map)) = serde_json::from_str::<Json>(data) {
        for key in ["path", "file", "name", "tool", "command"] {
            if let Some(text) = map.get(key).and_then(Json::as_str)
                && !text.trim().is_empty()
            {
                return text.trim().to_string();
            }
        }
    }
    "工具".to_string()
}

fn text(value: &Json, key: &str) -> String {
    value
        .get(key)
        .and_then(Json::as_str)
        .unwrap_or_default()
        .to_string()
}
