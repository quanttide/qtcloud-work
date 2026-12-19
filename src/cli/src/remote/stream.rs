//! SSE 流：按事件名与 `data` 原文逐事件回调。

use super::client::Client;
use super::error::failure;
use serde_json::Value as Json;
use std::io::{BufRead, BufReader};

impl Client {
    /// 发一条消息：按 SSE 逐事件回调（`event` 名与 `data` 原文）。
    pub fn stream(
        &self,
        path: &str,
        body: &Json,
        on_event: &mut dyn FnMut(&str, &str) -> Result<(), String>,
    ) -> Result<(), String> {
        let url = self.url(path);
        let response = self
            .request("POST", path)
            .set("Content-Type", "application/json")
            .set("Accept", "text/event-stream")
            .send_string(&body.to_string())
            .map_err(|error| failure(&url, error))?;
        let mut reader = BufReader::new(response.into_reader());
        let mut event = String::new();
        let mut data_lines: Vec<String> = Vec::new();
        let mut line = String::new();
        loop {
            line.clear();
            let read = reader
                .read_line(&mut line)
                .map_err(|error| format!("读 SSE 流失败：{error}"))?;
            if read == 0 {
                break;
            }
            let text = line.trim_end_matches(['\r', '\n']);
            if text.is_empty() {
                dispatch(&event, &data_lines, on_event)?;
                event.clear();
                data_lines.clear();
                continue;
            }
            if let Some(rest) = text.strip_prefix("event:") {
                event = rest.trim().to_string();
            } else if let Some(rest) = text.strip_prefix("data:") {
                data_lines.push(rest.strip_prefix(' ').unwrap_or(rest).to_string());
            }
        }
        dispatch(&event, &data_lines, on_event)
    }
}

fn dispatch(
    event: &str,
    data_lines: &[String],
    on_event: &mut dyn FnMut(&str, &str) -> Result<(), String>,
) -> Result<(), String> {
    if event.is_empty() && data_lines.is_empty() {
        return Ok(());
    }
    let name = if event.is_empty() { "message" } else { event };
    let data = data_lines.join("\n");
    on_event(name, &data)
}
