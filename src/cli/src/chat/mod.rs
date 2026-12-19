//! 对话：provider 的 `/chat*` 接口（适配：远端 HTTP）。
//!
//! 调用链 qtcloud-work CLI → qtcloud-work provider `/chat*`。基址、令牌与请求封装
//! 走共用层 [`crate::remote`]；八个动作逐条对应 provider 的八个端点，见
//! `docs/api-references/chat.md`。

mod conversations;
mod messages;
mod workspace;

pub use conversations::{create, delete, list, show};
pub use messages::{messages, send};
pub use workspace::{apply, changes};
