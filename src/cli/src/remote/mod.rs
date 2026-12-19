//! provider 公共请求层：基址、令牌、JSON / 正文请求、SSE 与错误映射；
//! `chat` / `message` / `change` 与 `artifact` 几组远端动作共用这一层。
//!
//! 基地址沿用 [`crate::health::resolve_base`]（`--server` > `QTCLOUD_WORK_API_BASE_URL` >
//! 默认网关）；令牌取环境变量 `QTCLOUD_WORK_TOKEN`，放 `X-Qtcloud-Work-Token` 头。

mod artifact;
mod client;
mod error;
mod stream;
mod upload;
mod workspace;

pub use artifact::{Fetched, Target, fetch, list, parse_target};
pub use client::{Client, encode_component};
pub use upload::{create, put, remove};
pub use workspace::resolve_workspace;
