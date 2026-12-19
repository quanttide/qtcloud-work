//! 对话：provider 的 `/chat*` 接口（适配：远端 HTTP）。
//!
//! 调用链 qtcloud-work CLI → qtcloud-work provider `/chat*`。基址、令牌与请求封装
//! 走共用层 [`crate::remote`]；动作按资源分三组——`chat` 建/列/看/删对话（`conversations`）、
//! `message` 看历史与发言（`messages`）、`change` 列变更与写回（`workspace`）。

mod conversations;
mod messages;
mod workspace;

pub use conversations::{create, delete, list, show};
pub use messages::{messages, send};
pub use workspace::{apply, changes};
