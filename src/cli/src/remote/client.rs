//! provider 公共请求层：令牌装载、基地址与 JSON / 正文请求。
//!
//! 基地址沿用 [`crate::health::resolve_base`]（`--server` > 环境变量
//! `QTCLOUD_WORK_API_BASE_URL` > 默认网关）；令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`，
//! 没设再读本地配置（`auth login` 保存），放在 `X-Qtcloud-Work-Token` 头里。
//! 缺令牌当场报，不静默退回本地。

use super::error::failure;
use crate::health::resolve_base;
use serde_json::Value as Json;
use std::io::Read;

/// 令牌环境变量名。
pub const TOKEN_ENV: &str = "QTCLOUD_WORK_TOKEN";

/// 读令牌：环境变量优先，没设再读本地配置；两者都没有就报错，给出两条修法。
pub fn resolve_token() -> Result<String, String> {
    if let Ok(value) = std::env::var(TOKEN_ENV)
        && !value.trim().is_empty()
    {
        return Ok(value.trim().to_string());
    }
    let config = crate::config::load()?;
    if let Some(token) = config
        .token
        .as_deref()
        .map(str::trim)
        .filter(|token| !token.is_empty())
    {
        return Ok(token.to_string());
    }
    let file = crate::config::path();
    Err(format!(
        "缺令牌：环境变量 {TOKEN_ENV} 没设，配置文件 {} 里也没有——先 `qtcloud-work auth login <令牌>` 保存，或 `export {TOKEN_ENV}=<provider 令牌>` 再跑（请求头 X-Qtcloud-Work-Token 取它的值）",
        file.display()
    ))
}

/// 远端客户端：基地址 + 令牌。
pub struct Client {
    base: String,
    token: String,
}

/// 原样响应的正文与响应头里的 ETag（取原值，带引号）。
pub struct BodyResponse {
    pub etag: Option<String>,
    pub body: Vec<u8>,
}

impl Client {
    /// 从环境装载：基地址见 [`resolve_base`]，令牌见 [`resolve_token`]。
    pub fn from_env(cli_server: &Option<String>) -> Result<Client, String> {
        Ok(Client {
            base: resolve_base(cli_server),
            token: resolve_token()?,
        })
    }

    pub(super) fn url(&self, path: &str) -> String {
        format!("{}{}", self.base, path)
    }

    pub(super) fn request(&self, method: &str, path: &str) -> ureq::Request {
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

    /// 读正文：200 时正文原样带回，响应头 `ETag` 取原值（带引号）。
    pub fn get_body(&self, path: &str) -> Result<BodyResponse, String> {
        let url = self.url(path);
        let response = self
            .request("GET", path)
            .call()
            .map_err(|error| failure(&url, error))?;
        let etag = response.header("ETag").map(str::to_string);
        let mut body = Vec::new();
        response
            .into_reader()
            .read_to_end(&mut body)
            .map_err(|error| format!("读响应失败（{url}）：{error}"))?;
        Ok(BodyResponse { etag, body })
    }

    /// 整份上传正文：给了 `if_match` 就带 `If-Match` 头；响应是 JSON。
    pub fn put_body(
        &self,
        path: &str,
        body: &[u8],
        if_match: Option<&str>,
    ) -> Result<Json, String> {
        let url = self.url(path);
        let mut request = self
            .request("PUT", path)
            .set("Content-Type", "application/octet-stream");
        if let Some(etag) = if_match {
            request = request.set("If-Match", etag);
        }
        let response = request
            .send_bytes(body)
            .map_err(|error| failure(&url, error))?;
        decode(&url, response)
    }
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
