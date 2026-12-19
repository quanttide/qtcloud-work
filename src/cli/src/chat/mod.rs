//! 对话：provider 的 `/chat*` 接口（适配：远端 HTTP）。
//!
//! 调用链 qtcloud-work CLI → qtcloud-work provider `/chat*`。基地址沿用
//! [`crate::health::resolve_base`]（`--server` > `QTCLOUD_WORK_API_BASE_URL` >
//! 默认网关）；令牌取环境变量 `QTCLOUD_WORK_TOKEN`，放 `X-Qtcloud-Work-Token` 头。
//! 八个动作逐条对应 provider 的八个端点，见 `docs/api-references/chat.md`。

pub mod client;
mod conversations;
mod messages;
mod workspace;

pub use client::Client;
pub use conversations::{create, delete, list, show};
pub use messages::{messages, send};
pub use workspace::{apply, changes, resolve_workspace};
