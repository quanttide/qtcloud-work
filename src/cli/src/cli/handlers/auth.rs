//! 登录那一组的子命令分派：本地配置文件里的令牌读写与状态查看。

use super::super::{AuthCommand, Cli, emit};
use crate::config;
use crate::health;
use crate::outcome::Outcome;
use serde_json::json;

pub(crate) fn auth(args: &AuthCommand, cli: &Cli) -> i32 {
    match args {
        AuthCommand::Login { token } => login(token, cli),
        AuthCommand::Logout => logout(cli),
        AuthCommand::Status => status(cli),
    }
}

fn login(token: &str, cli: &Cli) -> i32 {
    let token = token.trim();
    if token.is_empty() {
        return emit(Outcome::lines(false, vec!["令牌不能为空".to_string()]), cli);
    }
    let mut saved = match config::load() {
        Ok(config) => config,
        Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
    };
    saved.token = Some(token.to_string());
    if let Err(error) = config::save(&saved) {
        return emit(Outcome::lines(false, vec![error]), cli);
    }
    let file = config::path();
    let mut result = Outcome::lines(
        true,
        vec![format!("已保存令牌到 {}（已隐藏）", file.display())],
    );
    result.data = Some(json!({ "configPath": file.display().to_string(), "saved": true }));
    emit(result, cli)
}

fn logout(cli: &Cli) -> i32 {
    let mut saved = match config::load() {
        Ok(config) => config,
        Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
    };
    saved.token = None;
    if let Err(error) = config::save(&saved) {
        return emit(Outcome::lines(false, vec![error]), cli);
    }
    let file = config::path();
    let mut lines = vec![format!("已清除本地令牌：{}", file.display())];
    if env_token_set() {
        lines.push("环境变量 QTCLOUD_WORK_TOKEN 仍然设着，请求会继续优先用它".to_string());
    }
    let mut result = Outcome::lines(true, lines);
    result.data = Some(json!({ "configPath": file.display().to_string(), "cleared": true }));
    emit(result, cli)
}

fn status(cli: &Cli) -> i32 {
    let base = health::resolve_base(&cli.server);
    let file = config::path();
    let (source, detail) = if env_token_set() {
        ("env", "环境变量 QTCLOUD_WORK_TOKEN（已隐藏）".to_string())
    } else {
        match config::load() {
            Ok(saved) => match saved.token.as_deref().map(str::trim) {
                Some(token) if !token.is_empty() => {
                    ("config", format!("配置文件 {}（已隐藏）", file.display()))
                }
                _ => (
                    "none",
                    "未配置——用 `qtcloud-work auth login <令牌>` 保存，或设 QTCLOUD_WORK_TOKEN"
                        .to_string(),
                ),
            },
            Err(error) => return emit(Outcome::lines(false, vec![error]), cli),
        }
    };
    let mut result = Outcome::new(true);
    result.lines = vec![
        format!("基地址：{base}"),
        format!("令牌：{detail}"),
        format!("配置文件：{}", file.display()),
    ];
    result.data = Some(json!({
        "base": base,
        "tokenSource": source,
        "tokenConfigured": source != "none",
        "configPath": file.display().to_string(),
    }));
    emit(result, cli)
}

fn env_token_set() -> bool {
    std::env::var("QTCLOUD_WORK_TOKEN")
        .map(|value| !value.trim().is_empty())
        .unwrap_or(false)
}
