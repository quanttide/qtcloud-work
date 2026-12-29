# studio TODO（预发布版本规划）

> **文件分工与固定规则**：本文件规划 Studio 的**预发布版本**（alpha / beta 批次）与实现任务；正式版规划见 [ROADMAP.md](ROADMAP.md) 与根 [ROADMAP.md](../../ROADMAP.md)；业务纪律、破坏性边界、验收闸门与授权边界见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 当前基线

- 版本字段：`pubspec.yaml` = `0.1.0`；无 tag；`CHANGELOG.md` 为 Unreleased。
- 下一预发布号：`studio/v0.1.0-alpha.1`（工程收口）→ `studio/v0.1.0-alpha.2`（provider 客户端与表单编辑）→ `studio/v0.1.0-beta.1`（表格删除导出、发布线与契约冻结）→ 正式 `studio/v0.1.0`（待用户发令）。`studio/v0.1.0` 未切正式版，表单与表格续 `v0.1.0` 序列，不另起 `studio/v0.1.1`。
- 已有：任务、流程、设置三屏；`lib/` 领域模型已收回本仓；`test/` 分层；`scripts/parity.sh` 与 CLI 对表 24 条一致。
- 验收闸门见 [CONTRIBUTING.md](CONTRIBUTING.md)。
- 工具链与结构待收口项见 [开发路线图](docs/dev-guide/roadmap.md)；表单页面规格见 [studio 接口参考](../../docs/api-references/studio.md)。

## studio/v0.1.0-alpha.1（现有工作台工程收口）

- [ ] 按 [开发路线图](docs/dev-guide/roadmap.md) 收口剩余工程事项：`repositories/local/` 聚合名与职能名分层、拆长文件、`dart format` 加入 CI、CanvasKit 自托管与依赖许可清单、IaC 归属、`doc/` 与工作流判据同步。
- [ ] 保持任务、流程、设置三屏与现有本地文件能力行为不变；`sh scripts/parity.sh` 24 条一致不退化。
- [ ] 跑齐 `flutter analyze`、`flutter test`、`sh scripts/parity.sh`；整理 `studio/v0.1.0-alpha.1` 预发布证据与未完成项清单。

## studio/v0.1.0-alpha.2（provider 客户端与表单编辑）

### 数据层与连接

- [ ] 新增 provider 管理接口客户端：服务地址与访问令牌从 Studio 设置/环境读取（沿用现有配置边界，不把令牌写进日志）；请求带 `Authorization: Bearer` 或过渡令牌头（按 provider 当前鉴权约定）；错误映射为可理解提示。
- [ ] 表单/表格模型与 JSON 解析：表单状态与字段、字段类型与选项、表格元信息、记录、附件引用；与 [provider 接口参考](../../docs/api-references/provider.md) 字段一一对应。
- [ ] 表单列表按 `updatedAt` 倒序；表单详情加载表单与表格元信息；表单字段修改调用 `PATCH /forms/{formId}` 并同步刷新。

### 表单页面

- [ ] Studio 侧栏增加“表单”入口与路由；表单列表显示标题、状态与更新时间；空态指向新建；点击进入表单详情。
- [ ] 表单编辑页：标题、说明、字段列表；添加/编辑/删除/拖动排序字段；字段编辑支持名称、类型、必填、选项；保存调用创建/修改接口。
- [ ] 状态与操作：草稿显示预览与发布；已发布显示填写链接、复制与关闭；已关闭显示原链接与重新发布；发布无字段、草稿关闭、关闭确认与错误提示按规格呈现。
- [ ] 预览页：按字段类型渲染当前编辑内容（含未保存修改），不提交、不上传附件；返回编辑。
- [ ] 校验与提示：必填/选项/类型的前端提示与 provider 错误映射；保存失败、发布失败、表单不可用、关闭确认等文案按 studio 接口参考。

### 表格只读

- [ ] 表格视图：固定第一列提交时间，其后按当前字段顺序渲染；记录按提交时间倒序；`limit` 分页与“加载更多”（`nextCursor`）；空态文案。
- [ ] 记录详情：显示提交时间、记录标识、当前字段值与附件；附件通过管理下载接口下载；记录删除入口先保留占位或按 alpha 范围只读。
- [ ] 字段变化语义：新增字段旧记录为空；删除字段不显示列但旧值仍在记录对象；字段改名/改顺序列标题跟随；字段类型修改只影响之后展示/提交。

## studio/v0.1.0-beta.1（表格删除导出、发布线与契约冻结）

- [ ] 记录删除：删除前确认，调用 `DELETE /forms/{formId}/table/records/{recordId}` 并刷新列表与记录数；删除成功/失败提示。
- [ ] 导出：`导出` 选择 CSV 或 JSONL，调用 `/forms/{formId}/table/export` 下载；失败保留当前表格并提示。
- [ ] widget 测试：表单列表/新建、字段编辑与校验、预览、发布/关闭/重新发布、链接复制、表格分页、记录详情、删除确认、导出、错误与空态；用假 provider 客户端覆盖。
- [ ] 更新 `src/studio/doc/` 页面原型文档（侧栏、表单列表/编辑/预览/表格/记录/导出）与 `src/studio/README.md`、`CHANGELOG.md`（`0.1.0-alpha/beta`）；核对 `docs/api-references/studio.md` 与实现一致。
- [ ] 确认 Studio 发布线与版本策略（`studio/v0.1.0` tag 与 `.github/workflows/release-studio.yml` 对齐）；核对 `pubspec.yaml`、README、CHANGELOG 与部署工作流一致。
- [ ] `src/studio/doc/` 页面原型与 README 中“命令行依赖/旧目录名”表述更新到现状；开发路线图中已完成的整理与剩余事项对齐。
- [ ] 保持 `sh scripts/parity.sh` 全绿（不破坏本地任务/流程对表）；`flutter analyze`、`flutter test` 全绿。
- [ ] 契约冻结：现有任务、流程、设置三屏、本地文件能力与表单/表格页面行为固化；只修缺陷；整理正式 `studio/v0.1.0` 候选证据，正式 tag、Web 构建、OSS 上传与 CDN 刷新由用户发令。

## 预发布节奏

- `studio/v0.1.0-alpha.1`：现有工作台工程债收口与回归。
- `studio/v0.1.0-alpha.2`：provider 客户端、表单列表/编辑/字段/预览/发布/关闭与表格只读。
- `studio/v0.1.0-beta.1`：表格删除/导出、发布线、错误态、完整测试与文档收口，支撑正式 `studio/v0.1.0`。
