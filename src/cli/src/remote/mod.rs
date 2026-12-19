//! provider 公共请求层：基址、令牌、JSON / 正文请求、SSE 与错误映射；
//! `chat` / `message` / `change` 与 `artifact` / `category` / `workspace` 几组远端动作共用这一层。
//!
//! 基地址沿用 [`crate::health::resolve_base`]（`--server` > `QTCLOUD_WORK_API_BASE_URL` >
//! 默认网关）；令牌优先取环境变量 `QTCLOUD_WORK_TOKEN`，没设再读本地配置
//! （`auth login` 保存），放 `X-Qtcloud-Work-Token` 头。

mod artifact;
mod category;
mod client;
mod error;
mod stream;
mod transfer;
mod upload;
mod workspace;

pub use artifact::{Fetched, Target, fetch, list, parse_target};
pub use category::list as list_categories;
pub use client::{Client, encode_component};
pub use transfer::move_artifact;
pub use upload::{create, put, remove};
pub use workspace::{list as list_workspaces, resolve_workspace, resolve_workspace_optional};
