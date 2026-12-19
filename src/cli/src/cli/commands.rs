//! clap 的命令树：资源 + 动作——一律 `<资源> <动作> [定位]`，动作只用五个词
//! list / get / create / update / delete；非 CRUD 动作只留白名单（见 `help` 导览），
//! 不用新的动作词。
//!
//! 命令面与规格端点表一一对应（端点表里没有的操作，命令行里也没有）；
//! 全局选项（位置装载）在 [`super::Cli`]。

use clap::Subcommand;

mod artifact;
mod auth;
mod category;
mod change;
mod chat;
mod document;
mod material;
mod message;
mod workspace;

pub(crate) use artifact::ArtifactCommand;
pub(crate) use auth::AuthCommand;
pub(crate) use category::CategoryCommand;
pub(crate) use change::ChangeCommand;
pub(crate) use chat::ChatCommand;
pub(crate) use document::DocumentCommand;
pub(crate) use material::MaterialCommand;
pub(crate) use message::MessageCommand;
pub(crate) use workspace::WorkspaceCommand;

#[derive(Subcommand)]
pub(crate) enum Command {
    /// 文档：按资产类别列条目，或按名字找文档
    #[command(
        after_help = "例子：\n  qtcloud-work document list\n  qtcloud-work document list 材料 --show\n细节看 src/cli/docs/api-references/document.md",
        subcommand
    )]
    Document(DocumentCommand),
    /// 工作区：列 provider 工作区，或审计本地资产表与工作区
    #[command(
        after_help = "例子：\n  qtcloud-work workspace audit\n  qtcloud-work workspace audit --make --dry-run\n细节看 src/cli/docs/api-references/workspace.md",
        subcommand
    )]
    Workspace(WorkspaceCommand),
    /// 材料：列材料的四字段与阶段
    #[command(
        after_help = "例子：\n  qtcloud-work material list\n  qtcloud-work material list data/journal/iGuo/2026-09-11.md\n细节看 src/cli/docs/api-references/material.md",
        subcommand
    )]
    Material(MaterialCommand),
    /// 工作流：过程的定义——一串有序的步骤，每步写着谁做与怎么算完
    #[command(
        after_help = "例子：\n  qtcloud-work workflow create 试一条 --steps 甲,乙\n细节看 src/cli/docs/api-references/workflow.md",
        subcommand
    )]
    Workflow(WorkflowCommand),
    /// 工单：一次行程的账本——封面落笔即封，流水只增不改
    #[command(
        after_help = "例子：\n  qtcloud-work order create 试一条 --workflow 试一条\n细节看 src/cli/docs/api-references/order.md",
        subcommand
    )]
    Order(OrderCommand),
    /// 对话：新建对话并发一条消息（需设 QTCLOUD_WORK_TOKEN）
    #[command(
        after_help = "例子：\n  qtcloud-work chat 帮我整理本周进展\n  qtcloud-work chat 总结一下 --workspace daily\n细节看 src/cli/docs/api-references/chat.md"
    )]
    Chat(ChatCommand),
    /// 类别：列 provider 工作区内的类别（需设 QTCLOUD_WORK_TOKEN）
    #[command(
        after_help = "例子：\n  qtcloud-work category list\n  qtcloud-work category list --workspace daily\n细节看 src/cli/docs/api-references/category.md",
        subcommand
    )]
    Category(CategoryCommand),
    /// 登录：保存或查看 provider 访问令牌
    #[command(
        after_help = "例子：\n  qtcloud-work auth login my-token\n  qtcloud-work auth status\n细节看 src/cli/docs/api-references/auth.md",
        subcommand
    )]
    Auth(AuthCommand),
    /// 消息：对话里的消息历史与发言（需设 QTCLOUD_WORK_TOKEN）
    #[command(
        after_help = "例子：\n  qtcloud-work message list 01J对话\n  qtcloud-work message create 01J对话 总结一下\n细节看 src/cli/docs/api-references/message.md",
        subcommand
    )]
    Message(MessageCommand),
    /// 变更：对话写下的工作区产物变更（需设 QTCLOUD_WORK_TOKEN）
    #[command(
        after_help = "例子：\n  qtcloud-work change list 01J对话\n  qtcloud-work change apply 01J对话 --dry-run\n细节看 src/cli/docs/api-references/change.md",
        subcommand
    )]
    Change(ChangeCommand),
    /// 产物：provider 的工作区产物读写接口（需设 QTCLOUD_WORK_TOKEN）
    #[command(
        after_help = "例子：\n  qtcloud-work artifact get report/review.md\n  qtcloud-work artifact update report/review.md ./review.md\n细节看 src/cli/docs/api-references/artifact.md",
        subcommand
    )]
    Artifact(ArtifactCommand),
    /// 导览：按用途列出命令；给了话题就说那一条的要点
    #[command(
        after_help = "例子：\n  qtcloud-work help\n  qtcloud-work help order\n细节看 src/cli/docs/api-references/help.md"
    )]
    Help {
        /// 要看要点的话题（命令名）
        topic: Option<String>,
    },
    /// 探活已部署的 provider
    #[command(
        after_help = "例子：\n  qtcloud-work health\n  qtcloud-work --server http://localhost:8080 health\n细节看 src/cli/docs/api-references/health.md"
    )]
    Health,
}

#[derive(Subcommand)]
pub(crate) enum WorkflowCommand {
    /// 写一条工作流：步骤各配一份判据骨架；给 --from 就从文件导入
    #[command(
        after_help = "例子：\n  qtcloud-work workflow create 试一条 --steps 甲,乙 --note 试\n  qtcloud-work workflow create --from /tmp/试一条.yaml --as 另一条\n细节看 src/cli/docs/api-references/workflow.md"
    )]
    Create {
        /// 工作流名（文件名即工作流名）；与 --from 二者取一
        name: Option<String>,
        /// 步骤，逗号分开：甲,乙,丙
        #[arg(long, default_value = "")]
        steps: String,
        /// 这条工作流是干什么的
        #[arg(long, default_value = "")]
        note: String,
        /// 从这份工作流文件导进来（先照 schema 验，重名挡）
        #[arg(long = "from")]
        from: Option<std::path::PathBuf>,
        /// 导入时另起名字（只跟 --from 一起用）
        #[arg(long = "as", default_value = "")]
        as_name: String,
    },
    /// 看这条工作流的步骤与判据；给 --out 就原样存成一份可带走的文件
    #[command(
        after_help = "例子：\n  qtcloud-work workflow get 试一条\n  qtcloud-work workflow get 试一条 --out /tmp/试一条.yaml\n细节看 src/cli/docs/api-references/workflow.md"
    )]
    Get {
        /// 工作流名
        name: String,
        /// 存成一份可带走的文件（导出；目录则落同名文件）
        #[arg(long)]
        out: Option<std::path::PathBuf>,
    },
    /// 有哪些工作流
    #[command(
        after_help = "例子：\n  qtcloud-work workflow list\n细节看 src/cli/docs/api-references/workflow.md"
    )]
    List,
    /// 定义核对：判据路径须在区内、描述点到的小节须有判据覆盖
    #[command(
        after_help = "例子：\n  qtcloud-work workflow check 试一条\n细节看 src/cli/docs/api-references/workflow.md"
    )]
    Check {
        /// 工作流名
        name: String,
    },
}

#[derive(Subcommand)]
pub(crate) enum OrderCommand {
    /// 开工单：凭证与时刻由账本查填，封面落笔即封
    #[command(
        after_help = "例子：\n  qtcloud-work order create 试一条 --workflow 试一条\n细节看 src/cli/docs/api-references/order.md"
    )]
    Create {
        /// 工单名（工作区内唯一）
        name: String,
        /// 跑哪条工作流
        #[arg(long)]
        workflow: String,
        /// 一句话任务，给执行的人看
        #[arg(long, default_value = "")]
        description: String,
    },
    /// 读全貌：封面加全量流水，进度照流水推导
    #[command(
        after_help = "例子：\n  qtcloud-work order get 试一条\n细节看 src/cli/docs/api-references/order.md"
    )]
    Get {
        /// 工单名
        name: String,
    },
    /// 列本工作区的工单
    #[command(
        after_help = "例子：\n  qtcloud-work order list\n  qtcloud-work order list --workflow 试一条\n细节看 src/cli/docs/api-references/order.md"
    )]
    List {
        /// 只列引着这条工作流的
        #[arg(long, default_value = "")]
        workflow: String,
    },
    /// 走下一步：AI 执行者交给 pi 跑，程序核 rule 判据
    #[command(
        after_help = "例子：\n  qtcloud-work order next 试一条 --note 一句话\n细节看 src/cli/docs/api-references/order.md"
    )]
    Next {
        /// 工单名
        name: String,
        /// 记一句这一步做了什么
        #[arg(long, default_value = "")]
        note: String,
    },
    /// 人记一笔：闸门放行，或人自己做完记一笔
    #[command(
        after_help = "例子：\n  qtcloud-work order done 试一条 甲 --note 人做的\n细节看 src/cli/docs/api-references/order.md"
    )]
    Done {
        /// 工单名
        name: String,
        /// 步骤名
        step: String,
        /// 记一句这一步做了什么
        #[arg(long, default_value = "")]
        note: String,
    },
    /// 记录：工单下的子资源——日志收叙事
    #[command(
        after_help = "例子：\n  qtcloud-work order record create 试一条 「这次为什么这么做」\n细节看 src/cli/docs/api-references/order.md",
        subcommand
    )]
    Record(RecordCommand),
    /// 删一张白纸：流水非空即拒
    #[command(
        after_help = "例子：\n  qtcloud-work order delete 试一条\n细节看 src/cli/docs/api-references/order.md"
    )]
    Delete {
        /// 工单名
        name: String,
    },
}

#[derive(Subcommand)]
pub(crate) enum RecordCommand {
    /// 日志：叙事落产物，不记流水
    #[command(
        after_help = "例子：\n  qtcloud-work order record create 试一条 「这次为什么这么做」\n细节看 src/cli/docs/api-references/order.md"
    )]
    Create {
        /// 工单名
        name: String,
        /// 要写进日志的一段话
        words: String,
    },
}
