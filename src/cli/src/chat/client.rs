//! 对话接口的请求封装：令牌装载、基地址、JSON 与 SSE。
//!
//! 基地址沿用 [`crate::health::resolve_base`]（`--server` > 环境变量
//! `QTCLOUD_WORK_API_BASE_URL` > 默认网关）；令牌取环境变量 `QTCLOUD_WORK_TOKEN`，
//! 放在 `X-Qtcloud-Work-Token` 头里。缺令牌当场报，不静默退回本地。

use crate::health::resolve_base;
use serde_json::Value as Json;
use std::io::{BufRead, BufReader};

/// 令牌环境变量名。
pub const TOKEN_ENV: &str = "QTCLOUD_WORK_TOKEN";

/// 读令牌：缺或空白就报错，给出该设哪个环境变量与敲什么。
pub fn resolve_token() -> Result<String, String> {
    match std::env::var(TOKEN_ENV) {
        Ok(value) if !value.trim().is_empty() => Ok(value.trim().to_string()),
        _ => Err(format!(
            "缺令牌：环境变量 {TOKEN_ENV} 没设——先 `export {TOKEN_ENV}=<provider 共享令牌>` 再跑（请求头 X-Qtcloud-Work-Token 取它的值）"
        )),
    }
}

/// 对话客户端：基地址 + 令牌。
pub struct Client {
    base: String,
    token: String,
}

impl Client {
    /// 从环境装载：基地址见 [`resolve_base`]，令牌见 [`resolve_token`]。
    pub fn from_env(cli_server: &Option<String>) -> Result<Client, String> {
        Ok(Client {
            base: resolve_base(cli_server),
            token: resolve_token()?,
        })
    }

    fn url(&self, path: &str) -> String {
        format!("{}{}", self.base, path)
    }

    fn request(&self, method: &str, path: &str) -> ureq::Request {
        ureq::request(method, &self.url(path)).set("X-Qtcloud-Work-Token", &self.token)
    }

    pub fn get_json(&self, path: &str) -> Result<Json, String> {
        let url = self.url(path);
        let response = self
            .request("GET", path)
            .call()
            .map_err(|error| failure(&url, error))?;
        decode(&url, response)
    }

    pub fn post_json(&self, path: &str, body: &Json) -> Result<Json, String> {
        let url = self.url(path);
        let response = self
            .request("POST", path)
            .set("Content-Type", "application/json")
            .send_string(&body.to_string())
            .map_err(|error| failure(&url, error))?;
        decode(&url, response)
    }

    pub fn delete(&self, path: &str) -> Result<(), String> {
        let url = self.url(path);
        let response = self
            .request("DELETE", path)
            .call()
            .map_err(|error| failure(&url, error))?;
        let _ = response;
        Ok(())
    }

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

fn decode(url: &str, response: ureq::Response) -> Result<Json, String> {
    let text = response
        .into_string()
        .map_err(|error| format!("读响应失败（{url}）：{error}"))?;
    if text.trim().is_empty() {
        return Ok(serde_json::json!({}));
    }
    serde_json::from_str(&text)
        .map_err(|error| format!("响应不是合法 JSON（{url}）：{error}：{}", text.trim()))
}

fn failure(url: &str, error: ureq::Error) -> String {
    match error {
        ureq::Error::Status(code, response) => {
            let text = response.into_string().unwrap_or_default();
            let detail = detail_of(&text);
            let hint = match code {
                400 => "查参数、消息体与工作区名是否合法",
                401 | 403 => "查环境变量 QTCLOUD_WORK_TOKEN 是否与 provider 的共享令牌一致",
                404 => "查对话标识与工作区名是否还在",
                413 => "单产物上限 16 MiB",
                500 | 502 => "provider 或上游临时出错，稍后重试",
                _ => "看清错误信息后再试",
            };
            let body = if detail.is_empty() {
                "（无错误体）".to_string()
            } else {
                detail
            };
            format!("provider 报错（HTTP {code}）：{body}。{hint}（请求 {url}）")
        }
        other => format!("请求 {url} 失败：{other}"),
    }
}

fn detail_of(text: &str) -> String {
    if let Ok(value) = serde_json::from_str::<Json>(text)
        && let Some(err) = value.get("error")
    {
        let code = err.get("code").and_then(Json::as_str).unwrap_or_default();
        let message = err
            .get("message")
            .and_then(Json::as_str)
            .unwrap_or_default();
        if !code.is_empty() || !message.is_empty() {
            return format!("{code}：{message}");
        }
    }
    text.trim().to_string()
}

/// 路径段或查询值转义：只留 RFC 3986 的 unreserved 字符。
pub fn encode_component(value: &str) -> String {
    let mut encoded = String::new();
    for byte in value.as_bytes() {
        match byte {
            b'A'..=b'Z' | b'a'..=b'z' | b'0'..=b'9' | b'-' | b'_' | b'.' | b'~' => {
                encoded.push(*byte as char);
            }
            _ => encoded.push_str(&format!("%{byte:02X}")),
        }
    }
    encoded
}
