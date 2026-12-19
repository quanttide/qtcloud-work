//! 对话创建：单一动作 `chat` 的第一步。

use crate::remote::Client;
use serde_json::{Value as Json, json};

/// 新建一个对话并返回它的标识；标题省略时由首条消息生成。
pub fn create(client: &Client, title: Option<&str>) -> Result<String, String> {
    let body = match title.map(str::trim).filter(|text| !text.is_empty()) {
        Some(title) => json!({ "title": title }),
        None => json!({}),
    };
    let value = client.post_json("/chat", &body)?;
    let id = text(&value, "id");
    if id.is_empty() {
        return Err("provider 没返回对话标识".to_string());
    }
    Ok(id)
}

fn text(value: &Json, key: &str) -> String {
    value
        .get(key)
        .and_then(Json::as_str)
        .unwrap_or_default()
        .to_string()
}
