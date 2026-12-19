//! 本地配置：访问令牌落在 `$XDG_CONFIG_HOME/qtcloud-work/config.yaml`，
//! 缺省 `$HOME/.config/qtcloud-work/config.yaml`。
//!
//! 令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`；环境变量没设时读这里的 `token`。
//! 配置文件只放凭据，不放工作区内容；文件权限按 Unix 0600 写。

use serde::{Deserialize, Serialize};
use std::path::PathBuf;

/// 配置文件内容。现在只有令牌，后续连接设置在同一个文件里加键。
#[derive(Debug, Default, Serialize, Deserialize)]
pub struct Config {
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub token: Option<String>,
}

/// 配置文件路径：`$XDG_CONFIG_HOME/qtcloud-work/config.yaml`，退回 `$HOME/.config/...`。
pub fn path() -> PathBuf {
    if let Ok(xdg) = std::env::var("XDG_CONFIG_HOME") {
        let trimmed = xdg.trim();
        if !trimmed.is_empty() {
            return PathBuf::from(trimmed).join("qtcloud-work/config.yaml");
        }
    }
    if let Ok(home) = std::env::var("HOME") {
        let trimmed = home.trim();
        if !trimmed.is_empty() {
            return PathBuf::from(trimmed).join(".config/qtcloud-work/config.yaml");
        }
    }
    PathBuf::from(".qtcloud-work/config.yaml")
}

/// 读配置；文件不在或为空时给默认值（没有令牌）。
pub fn load() -> Result<Config, String> {
    let file = path();
    if !file.is_file() {
        return Ok(Config::default());
    }
    let text = std::fs::read_to_string(&file)
        .map_err(|error| format!("读不了配置文件 {}：{error}", file.display()))?;
    if text.trim().is_empty() {
        return Ok(Config::default());
    }
    serde_yaml::from_str(&text)
        .map_err(|error| format!("配置文件 {} 不是合法 YAML：{error}", file.display()))
}

/// 写配置；目录自动建，Unix 下文件权限设 0600。
pub fn save(config: &Config) -> Result<(), String> {
    let file = path();
    if let Some(parent) = file.parent() {
        std::fs::create_dir_all(parent)
            .map_err(|error| format!("建不了配置目录 {}：{error}", parent.display()))?;
    }
    let text = serde_yaml::to_string(config).map_err(|error| format!("序列化配置失败：{error}"))?;
    std::fs::write(&file, text)
        .map_err(|error| format!("写不了配置文件 {}：{error}", file.display()))?;
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        let mut perms = std::fs::metadata(&file)
            .map_err(|error| format!("读不了配置文件权限 {}：{error}", file.display()))?
            .permissions();
        perms.set_mode(0o600);
        std::fs::set_permissions(&file, perms)
            .map_err(|error| format!("改不了配置文件权限 {}：{error}", file.display()))?;
    }
    Ok(())
}
