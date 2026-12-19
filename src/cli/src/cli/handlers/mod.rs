//! 子命令分派：把 clap 解析出的参数翻成聚合与服务的调用。
//!
//! 入口层只管「定位 + 发射」，业务调用都落在这里；业务本身在各自的聚合与服务里。
//! 一个资源一组：文档 / 工作区（含材料）/ 工作流 / 工单 / 对话 / 消息 / 变更 / 产物。

mod artifact;
mod auth;
mod category;
mod change;
mod chat;
mod command;
mod message;
mod remote;
mod workspace;

pub(crate) use artifact::artifact;
pub(crate) use auth::auth;
pub(crate) use category::category;
pub(crate) use change::change;
pub(crate) use chat::chat;
pub(crate) use command::{order, workflow};
pub(crate) use message::message;
pub(crate) use workspace::{document, health, help, material, workspace};
