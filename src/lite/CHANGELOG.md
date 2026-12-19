# Changelog

本 scope 为 `lite`（办公云轻量客户端），版本号与 tag 由用户定；发布走 `lite/*` tag 触发 `deploy-lite.yml`。

## [未发布]

## [0.1.0-alpha.2] - 2026-12-19

### Changed

- 按 Lite 产品定位重做 `src/lite`：从只读系统构成展示站换成以助理为入口、以空间为成果的轻量办公客户端，界面收敛为「助理 / 空间 / 我的」三个一级；移除系统构成图、架构模型、数据文件与对应事实守卫测试。
- 助理：对话列表与新建对话、对话与消息历史、SSE 逐块回复（`thinking` / `tool_*` 合并为「正在整理……」与「已完成」）、按需添加工作区上下文（单条消息属性，发送后清除、下一条不继承）、删除对话二次确认。
- 成果：按「成果说明 → 变更摘要 → 写回空间」组织；成果说明取助理最后一条回复原文，变更摘要按新增 / 更新 / 删除分组；写回状态为待写回 → 写回中 → 已写回 / 待重试，失败可重试，写回前不可查看内容。
- 空间：工作区列表（最近更新异步补充，失败不阻塞首屏）、新建工作区（创建前确认名称，创建后不提供编辑与删除）、工作区内容按分组标题展示、只读内容阅读、空态指向助理并预置本次工作区上下文。
- 我的：关于 Lite（显示版本）与高级设置里的服务连接（服务地址、默认隐藏的访问令牌、诊断连接）；连接配置存本地 `localStorage`，令牌随请求放 `X-Qtcloud-Work-Token` 头。
- 版本与文档：`src/lite/README.md` 同步新结构与契约；根 README、部署与基础设施注释从「只读展示站」改为轻量客户端。

### Added

- API 客户端：`src/api/client.ts` 封装 `/chat*`、`/workspaces*`、`/healthz` 与 SSE 解析，并把服务端错误映射为面向用户的提示（连接配置、重名、会话过期、内容过大等）。
- 测试：`src/App.test.tsx` 覆盖三个一级、新建工作区确认、工作区上下文按消息生效、成果写回状态机、服务连接与空间阅读；`src/api/client.test.ts` 覆盖 SSE 跨块解析、流内错误与错误映射。

## [0.1.0-alpha.1] - 2026-12-19

### Added

- 起办公云 Lite（`src/lite`，域名 `lite.work.cloud.quanttide.com`，桶 `qtcloud-work-lite`）：一屏一张四层构成图——谁在用（命令行工具 `qtcloud-work`、工作台 `qtcloud-work Studio`、本站 Lite）→ 从哪进（公共 API 网关，前缀 `/qtcloud-work`）→ 谁在干活（办公云服务端 `qtcloud-work-provider`）→ 背后靠谁（Agent 沙箱 `qtcloud-pi`）；层序即依赖方向，层内不画连线
- 契约与数据：`src/models/architecture.ts`（`columns` 分层、`nodes` 三行文案、`meta` 只进悬停）、`data/architecture/work.ts` 一张图；`tests/architecture-source.test.ts` 把图上事实逐条钉回本仓源文件（cli 的默认基址、studio 的同一基址、provider README 的路由与令牌头、terraform README 的函数名与桶名、两台 workflow 的域名与桶名），事实全在本仓、不设跳过分支
- 部署与基础设施：`.github/workflows/deploy-lite.yml`（`lite/*` tag → npm ci → npm test → build → 上传 → 刷 CDN）与 `manifests/terraform/lite.tf`（桶 + 公开访问块 + CDN + https_force + DNS `lite.work.cloud`），`variables.tf` 补 `lite_bucket_name` / `lite_cdn_domain`
- 产品文档：`docs/api-references/lite.md`（页面结构）、`docs/dev-guide/lite.md`（产品边界与接口）、`docs/user-guide/lite.md`（用户指南）、`docs/intro/lite.md`（产品定位）
