# qtcloud-work TODO（预发布版本规划）

> **文件分工**
> - **[ROADMAP.md](ROADMAP.md)**：正式版规划（业务目标、正式版业务结果、准入与版本序列）。
> - **本 TODO**：**预发布版本规划**（alpha / beta / rc 批次）、技术实现分解、工程闸门与跨端待办引用。各端预发布细单见 [provider](src/provider/TODO.md)、[studio](src/studio/TODO.md)、[lite](src/lite/TODO.md)、[cli](src/cli/TODO.md)。
>
> **授权边界**：已授权调整各 scope 的 ROADMAP/TODO（规划层）。本文件的版本号与预发布批次是**建议**；预发布批次本地闸门绿后可准备证据，正式版本字段、正式 tag、生产部署、terraform apply 与线上回读须用户发令。

## 0. 当前技术基线（磁盘与 tag 事实）

| 端 | 当前版本与最近 tag | 已有技术能力 |
| :-- | :-- | :-- |
| provider | `CHANGELOG.md` 与 tag 为 `provider/v0.1.2-alpha.5`（正式最新 `provider/v0.1.0`） | 工作区与产物接口、file/oss 双存储驱动、assistant 会话、`/chat*` 与 SSE、服务 JWT 鉴权（scope `work:provider`） |
| cli | `Cargo.toml` = `0.1.1-beta.2`；tag `cli/v0.1.1-beta.2`（正式最新 `cli/v0.1.0`） | 本地 YAML/Markdown 工作流与工单；远端 health/auth/workspace/category/chat/message/change/artifact；资源 + 动作命令面 |
| lite | `package.json` = `0.1.0-alpha.2`；tag `lite/v0.1.0-alpha.2`（无正式 tag） | 助理、空间、我的三个一级；对话与 SSE、工作区上下文、成果写回、空间浏览与阅读、服务连接设置 |
| studio | `pubspec.yaml` = `0.1.0`；无 tag；`CHANGELOG.md` 为 Unreleased | Flutter Web 工作台；任务、流程、设置三屏；与 CLI 对表的本地实现；`doc/` 原型文档 |
| 根 | 无正式 tag | 表单与表格产品与接口文档（规格，代码未实现）；`tests/e2e` 现有对话工作区计数用例 |

产品与接口规格：表单与表格文档见 [表单介绍](docs/intro/form.md)、[表格介绍](docs/intro/table.md)、[form 开发指南](docs/dev-guide/form.md)、[table 开发指南](docs/dev-guide/table.md)、[provider 接口参考](docs/api-references/provider.md)。

## 1. 目标技术架构

```
Studio(Flutter, 表单与表格管理/工作台) ──┐
Lite(React, 助理/空间 + 公开表单填写) ──┼──> provider(Go, 根路径 REST) ──> file / oss 双存储
CLI(Rust, 工作流/工单 + provider 管理入口) ──┘                        └──> qtcloud-pi（assistant / chat）
```

### 1.1 表单与表格契约摘要

- 对象：Form（标题、说明、字段、状态、填写链接）、Field（稳定 id、类型、选项、必填）、Table（与表单同 id 的元信息）、Record（提交时间与按字段 id 组织的值）、Attachment（对象存储正文与记录引用）。
- 字段类型：`text`、`textarea`、`number`、`select`、`multiselect`、`date`、`file`；字段 id 创建后不变，记录值以字段 id 为键。
- 状态：`draft` → `published` → `closed`；`publish` 从关闭恢复沿用同一链接；草稿至少有字段才可发布，草稿不能关闭。
- 管理接口：`/forms` 的表单 CRUD、发布与关闭；`/forms/{formId}/table` 与 `/table/records` 查询、读取、删除；`/table/export` 导出 CSV 与 JSONL；`/forms/{formId}/attachments/{attachmentId}` 读取附件。
- 公开接口：`GET /public/forms/{token}`、`POST /public/forms/{token}/attachments`、`POST /public/forms/{token}/submissions`，不挂在服务 JWT 中间件下。
- 存储：表单定义 `forms/<formId>.json`；表格元信息 `tables/<formId>/meta.json`、索引 `index.json`、记录 `records/<recordId>.json`；附件 `attachments/<formId>/<attachmentId>/{meta.json,content}`。记录对象为事实来源，索引与元信息可重建。
- 错误体沿用 `{"error":{"code":"…","message":"…"}}`；字段校验失败回 `400 invalid_request`，表单状态冲突回 `409 conflict`，未知令牌/记录回 `404`，附件超限回 `413 payload_too_large`。

### 1.2 鉴权与公开接口

管理接口沿用 provider 现有服务 JWT（`Authorization: Bearer`，audience `qtcloud-work`，scope `work:provider`；过渡期 `X-Qtcloud-Work-Token` 仍可用），缺失/无效回 `401`，scope 不足回 `403`。公开填写接口不要求服务 JWT，以填写令牌作为访问凭据；令牌在首次发布时生成，不泄露到日志。MVP 不接用户 JWT 与租户，表单与表格不按租户分目录。

### 1.3 端位技术边界

- **provider**：表单定义、发布状态、表格元信息、记录、附件、导出与公开提交；对象存储双驱动；不提供界面。
- **studio**：表单列表、创建、编辑、字段编辑、预览、发布与关闭、表格查看、记录详情、删除与导出；不提供表格创建/列编辑/记录编辑；表单模块通过 provider 管理接口读写。
- **lite**：助理、空间、我的保持现有边界；新增公开填写页，按填写链接解析令牌，不显示底部导航、不要求登录或服务连接令牌、不读取本地已保存的服务连接；不提供表格查看。
- **cli**：本地工作流/工单/判据保持；新增表单与记录命令，直接调用 provider 管理接口；命令面沿用“资源 + 动作”、`--json` 信封、退出码 0/1 与写动作 `--dry-run`。

## 2. 预发布版本批次总览

| 预发布版本组合（建议） | 技术目标 | 支撑的正式版（见 ROADMAP） |
| :-- | :-- | :-- |
| `provider/v0.1.2-beta.1`、`cli/v0.1.1-beta.3`、`lite/v0.1.0-beta.1`、`studio/v0.1.0-alpha.1` 与 `studio/v0.1.0-beta.1` | 基础工作台、助理对话与终端入口收口 | 根 `v0.1.0` |
| `provider/v0.1.3-alpha.1`、`provider/v0.1.3-alpha.2`、`provider/v0.1.3-beta.1`；`cli/v0.1.2-alpha.1`、`cli/v0.1.2-beta.1`；`lite/v0.1.1-alpha.1`、`lite/v0.1.1-beta.1`；`studio/v0.1.1-alpha.1`、`studio/v0.1.1-beta.1` | 表单收集与表格结果 MVP | 根 `v0.1.1` |

> 根 TODO 不重复各端实现细单；批次的实现任务在各 scope TODO 中，根只列该批次的待办引用与跨端验收。

## 3. 预发布批次：基础版收口（支撑根正式版 `v0.1.0`）

- [ ] provider：按 [src/provider/TODO.md](src/provider/TODO.md) 的 `provider/v0.1.2-beta.1` 批次推进（文档、测试与契约冻结）。
- [ ] cli：按 [src/cli/TODO.md](src/cli/TODO.md) 的 `cli/v0.1.1-beta.3` 批次推进（帮助、文档与契约测试收口）。
- [ ] lite：按 [src/lite/TODO.md](src/lite/TODO.md) 的 `lite/v0.1.0-beta.1` 批次推进（文档、测试与发布证据）。
- [ ] studio：按 [src/studio/TODO.md](src/studio/TODO.md) 的 `studio/v0.1.0-alpha.1` 与 `studio/v0.1.0-beta.1` 批次推进（工作台工程收口与发布线）。
- [ ] 根验收：各端上述预发布闸门全绿；`python3 -m pytest` 全绿；各端 CHANGELOG、README、产品文档与该批次版本事实一致；整理正式 `v0.1.0` 证据，正式 tag、部署与线上回读由用户发令。
- [ ] 根 README 补规划与产品文档入口：指向 `ROADMAP.md`、`TODO.md` 与表单/表格文档；保持目录树与发布说明同步。

## 4. 预发布批次：表单与表格 MVP（支撑根正式版 `v0.1.1`）

- [ ] provider：按 [src/provider/TODO.md](src/provider/TODO.md) 的 `provider/v0.1.3-alpha.1`、`provider/v0.1.3-alpha.2` 与 `provider/v0.1.3-beta.1` 批次推进。
- [ ] studio：按 [src/studio/TODO.md](src/studio/TODO.md) 的 `studio/v0.1.1-alpha.1` 与 `studio/v0.1.1-beta.1` 批次推进。
- [ ] lite：按 [src/lite/TODO.md](src/lite/TODO.md) 的 `lite/v0.1.1-alpha.1` 与 `lite/v0.1.1-beta.1` 批次推进。
- [ ] cli：按 [src/cli/TODO.md](src/cli/TODO.md) 的 `cli/v0.1.2-alpha.1` 与 `cli/v0.1.2-beta.1` 批次推进。
- [ ] 根端到端用例：新增 `tests/e2e/form-roundtrip.md` 与 `tests/e2e/test_form_roundtrip.py`，用确定性 provider 存储与测试夹具跑通“创建表单 → 发布 → 读取公开表单 → 上传附件与提交 → 查询记录 → 导出 CSV/JSONL”；断言公开接口无需服务 JWT、记录字段与附件引用正确。
- [ ] 扩展 `tests/support` 与 `tests/README.md`：登记表单端到端用例、运行方式、环境变量与清理规则；如需要，补不依赖 qtcloud-pi 的 provider 启动夹具。
- [ ] 文档与实现同步：`docs/api-references/lite.md` 与 `docs/user-guide/lite.md` 补公开填写页入口与步骤；`docs/api-references/provider.md`、`docs/api-references/studio.md`、`docs/dev-guide/form.md`、`docs/dev-guide/table.md` 与实际实现核对一致。
- [ ] 根验收：provider、studio、lite、cli 对应表单预发布闸门全绿；根端到端通过；文档与接口参考一致；准备正式 `v0.1.1` 证据，正式 tag、生产部署与线上回读由用户发令。

## 5. 预发布节奏与工程闸门

1. **alpha**：契约、字段、端点、页面与命令在真实代码中迭代；每个 alpha 本地闸门绿，可本地回读核心路径；不承诺稳定。
2. **beta**：契约冻结，只修缺陷与体验；表单/表格接口、公开接口与命令面以接口参考为准；完成正式业务验收所需证据。
3. **rc（可选）**：只修阻塞、冻结回归；是否设置由发布风险与用户决定。
4. **正式**：满足 [ROADMAP.md](ROADMAP.md) §5 的准入，由用户发令切正式；agent 不自行改正式版本字段、不打正式 tag、不触发生产发布。

本地闸门（每次改对应端都跑）：

```bash
# provider
cd src/provider && gofmt -l . && go vet ./... && go test ./...

# cli
cd src/cli && cargo fmt --check && cargo clippy --all-targets --locked -- -D warnings \
  && cargo test --locked && sh scripts/validate-usecases.sh \
  && sh scripts/validate-line-count.sh && sh scripts/validate-changelog.sh

# lite
cd src/lite && npm ci && npm test && npm run lint && npm run build

# studio
cd src/studio && flutter analyze && flutter test && sh scripts/parity.sh

# 根端到端
python3 -m pytest
```

## 6. 阻塞缺陷（命中即不得切对应正式版）

- 管理接口无服务 JWT、scope 不足或过期令牌仍返回成功。
- 公开填写接口错误要求服务 JWT，或填写令牌/服务凭据出现在日志、错误消息与响应中。
- 表单状态流错误：草稿可以提交、关闭后仍能提交、重新发布更换填写链接、删除记录后记录数量与导出不一致。
- 字段修改后历史记录被改写/丢失；记录列表排序、分页游标或导出顺序/表头与接口参考不符。
- 附件可跨表单引用、删除记录未清理附件、超限附件仍被保存。
- Studio 表单编辑/发布/表格查看主链路不可用；Lite 公开填写页需要登录或读取本地服务连接令牌；CLI 表单/记录命令破坏现有 `--json` 信封与退出码。
- 版本字段、tag、CHANGELOG、README、文档与线上部署不是同一版本事实。

## 7. 发布与平台事项

- 发布链：CLI 走 `cli/v*` tag（crates.io、GitHub Release）；Studio 走 `studio/v*` tag（OSS + CDN）；provider 走 `provider/v*` tag（FC 镜像 + terraform）；Lite 走 `lite/v*` tag（OSS + CDN）。工作流见 `.github/workflows/`。
- 基础设施：provider 桶 `qtcloud-work-provider`；Lite 桶 `qtcloud-work-lite` 与域名 `lite.work.cloud.quanttide.com`；Studio 桶 `qtcloud-work-studio` 与域名 `work.cloud.quanttide.com`；基础设施在 `manifests/terraform/provider.tf`、`lite.tf`。
- provider 表单能力沿用现有存储驱动；填写链接的公开地址由部署配置决定，Lite 按 `link` 解析令牌，不把链接路径写进接口契约。
- MVP 已知未做项：`Idempotency-Key` 未实现；表单不按租户分目录；无独立索引服务；Studio 发布线未开；表单删除不在 MVP。它们不阻塞 `v0.1.1` 业务验收，进入 `v0.2.0` 或后续版本处理。
