//! 错误映射：把 provider 的状态码与错误体翻成人话，并给出下一步。

use serde_json::Value as Json;

/// 把 ureq 的失败翻成统一报错：状态码、错误码与原因，加一句下一步。
pub(super) fn failure(url: &str, error: ureq::Error) -> String {
    match error {
        ureq::Error::Status(code, response) => {
            let text = response.into_string().unwrap_or_default();
            let detail = detail_of(&text);
            let hint = match code {
                400 => "查参数、消息体与工作区名是否合法",
                401 | 403 => "查环境变量 QTCLOUD_WORK_TOKEN 是否与 provider 的共享令牌一致",
                404 => "查标识、工作区名或产物名是否还在",
                409 => "产物已被改写：先重读拿到最新 ETag，再带 --if-match 重写（重读再写）",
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
