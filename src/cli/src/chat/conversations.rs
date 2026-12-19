//! 对话的四个管理动作：建、列、看、删。

use super::client::{Client, encode_component};
use crate::outcome::Outcome;
use serde_json::{Value as Json, json};

/// 新建对话：可带标题，不带就由首条消息生成。
pub fn create(client: &Client, title: Option<&str>) -> Outcome {
    let body = match title.map(str::trim).filter(|text| !text.is_empty()) {
        Some(title) => json!({ "title": title }),
        None => json!({}),
    };
    let value = match client.post_json("/chat", &body) {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let id = text(&value, "id");
    let name = text(&value, "title");
    let mut result = Outcome::new(true);
    result.lines = vec![format!("已建对话：{name}（{id}）")];
    result.columns = columns();
    result.rows = vec![vec![
        id,
        name,
        text(&value, "createdAt"),
        text(&value, "updatedAt"),
    ]];
    result.data = Some(value);
    result
}

/// 列对话：按 `updatedAt` 倒序由 provider 排好。
pub fn list(client: &Client) -> Outcome {
    let value = match client.get_json("/chat") {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let conversations = value
        .get("conversations")
        .and_then(Json::as_array)
        .cloned()
        .unwrap_or_default();
    let mut result = Outcome::new(true);
    result.columns = columns();
    for conversation in &conversations {
        let id = text(conversation, "id");
        let title = text(conversation, "title");
        let updated = text(conversation, "updatedAt");
        result.rows.push(vec![
            id.clone(),
            title.clone(),
            text(conversation, "createdAt"),
            updated.clone(),
        ]);
        result.lines.push(format!("{id}  {title}  {updated}"));
    }
    if conversations.is_empty() {
        result.lines = vec!["还没有对话：qtcloud-work chat create --title <标题>".to_string()];
    }
    result.data = Some(value);
    result
}

/// 看一个对话的元信息。
pub fn show(client: &Client, conversation: &str) -> Outcome {
    let path = format!("/chat/{}", encode_component(conversation));
    let value = match client.get_json(&path) {
        Ok(value) => value,
        Err(error) => return Outcome::lines(false, vec![error]),
    };
    let mut result = Outcome::new(true);
    result.lines = vec![
        format!("对话：{}（{}）", text(&value, "title"), text(&value, "id")),
        format!("  创建：{}", text(&value, "createdAt")),
        format!("  更新：{}", text(&value, "updatedAt")),
    ];
    result.columns = vec!["字段".to_string(), "值".to_string()];
    for (field, key) in [
        ("id", "id"),
        ("title", "title"),
        ("createdAt", "createdAt"),
        ("updatedAt", "updatedAt"),
    ] {
        result.rows.push(vec![field.to_string(), text(&value, key)]);
    }
    result.data = Some(value);
    result
}

/// 删一个对话与它的消息历史。
pub fn delete(client: &Client, conversation: &str) -> Outcome {
    let path = format!("/chat/{}", encode_component(conversation));
    match client.delete(&path) {
        Ok(()) => Outcome {
            ok: true,
            lines: vec![format!("已删对话：{conversation}")],
            data: Some(json!({ "deleted": conversation })),
            ..Default::default()
        },
        Err(error) => Outcome::lines(false, vec![error]),
    }
}

fn columns() -> Vec<String> {
    vec![
        "对话".to_string(),
        "标题".to_string(),
        "创建".to_string(),
        "更新".to_string(),
    ]
}

pub(super) fn text(value: &Json, key: &str) -> String {
    value
        .get(key)
        .and_then(Json::as_str)
        .unwrap_or_default()
        .to_string()
}
