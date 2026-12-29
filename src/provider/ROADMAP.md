# provider ROADMAP（正式版规划）

> **文件分工与固定规则**：本文件只写 provider 正式版规划；预发布版本规划见 [TODO.md](TODO.md)；规划分工、业务与安全纪律、破坏性边界与验收闸门见 [CONTRIBUTING.md](CONTRIBUTING.md)；全局正式版见根 [ROADMAP.md](../../ROADMAP.md)。

qtcloud-work provider（`src/provider/`，Go，根路径 REST）是办公云四端（Studio、Lite、CLI 与外部集成）共享的领域与数据服务；自身不提供界面。

## 1. 业务定位

provider 把办公云的工作区、产物、助理对话以及表单与表格沉淀为权威且可授权访问的记录：Studio 的图形界面、Lite 的轻量入口与 CLI 的远端操作都由它承载数据与契约。

边界：不提供界面与交互；不实现工作流/工单执行；不实现表单填写页与表格展示；MVP 不引入数据库或独立索引服务。

## 2. 为谁创造价值

| 调用方 | provider 提供的业务价值 |
| :-- | :-- |
| **Studio** | 表单定义、发布状态、表格元信息、记录与导出；工作区与产物读写；对话与变更写回 |
| **Lite** | 助理对话、空间读接口、公开表单读取与提交；不需要服务 JWT 的公开填写接口 |
| **CLI 与 AI/开发者** | 远端工作区、产物、对话、变更以及表单、发布、记录查询与导出接口 |
| **外部集成** | 稳定的根路径 REST 契约与统一错误体 `{"error":{"code","message"}}`；后续只做兼容增量 |

## 3. 已发布正式版（事实基线）

- `provider/v0.1.0`（2026-12-18）：工作区与产物接口、file/oss 双存储驱动、鉴权与基础持久化。
- 当前预发布版本、已有 assistant/`/chat*` 与鉴权实现进度见 [TODO.md](TODO.md) 与 [CHANGELOG.md](CHANGELOG.md)；接口与数据布局见 [README.md](README.md) 与 [provider 接口参考](../../docs/api-references/provider.md)。

## 4. 正式版规划（业务结果）

> provider 不单独为发版而发版：正式号与根 ROADMAP 的业务结果对齐。预发布版本规划见 [TODO.md](TODO.md)。
>
> **版本号事实**：`provider/v0.1.1` 仅有 `v0.1.1-alpha.*` 历史 tag（未切正式版），不补发；`provider/v0.1.2` 未切正式版，表单与表格 MVP 续 `v0.1.2` 的 alpha/beta 序列（`v0.1.2-alpha.6`、`alpha.7`、`beta.1`），不另起 `v0.1.3`。

| 正式版（建议） | 支撑的办公云业务结果 | provider 在其中承担的业务职责 | 业务验收 |
| :-- | :-- | :-- | :-- |
| **`v0.1.2`** | **办公云 MVP 可用：基础工作台与表单收集、表格结果**（根 `v0.1.0`） | 工作区与产物服务、assistant 会话、`/chat*` 与 SSE、服务 JWT 鉴权；`/forms*` 管理与发布、`/public/forms/{token}*` 公开读取/上传/提交、`/forms/{formId}/table*` 记录查询/读取/删除/导出、附件与对象存储；保持现有接口兼容 | 现有 workspace/assistant/chat/auth 测试全绿（鉴权 401/403 与 SSE 回归通过）；表单与表格领域、存储、接口集成测试全绿；公开接口不要求服务 JWT；状态流、字段校验、分页、导出、附件绑定与删除、索引重建覆盖；版本、tag、README、CHANGELOG 一致；发布后完成一次真实收集 |
| **`v0.2.0`**（远景，需发令） | **办公云团队协作与规模化**（根 `v0.2.0`） | 身份与租户权限接入；记录量扩大时独立索引服务；附件清理与更大规模查询；必要时收口历史过渡鉴权 | 多租户权限与独立索引服务集成测试通过；既有表单表格契约不改或兼容迁移；第二个真实团队场景验证 |


## 5. 固定规则与规划正本

业务与安全纪律、破坏性边界、验收闸门与规划分工见 [CONTRIBUTING.md](CONTRIBUTING.md)。本文件是 provider 正式版规划；预发布版本规划见 [TODO.md](TODO.md)；接口细节见 [provider 接口参考](../../docs/api-references/provider.md)，表单与表格领域约定见 [form 开发指南](../../docs/dev-guide/form.md) 与 [table 开发指南](../../docs/dev-guide/table.md)。
