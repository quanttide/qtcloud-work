# Changelog

本 scope 为 `lite`（办公云只读展示站），版本号与 tag 由用户定；发布走 `lite/*` tag 触发 `deploy-lite.yml`。

## [未发布]

## [0.1.0-alpha.1] - 2026-12-19

### Added

- 起办公云 Lite（`src/lite`，域名 `lite.work.cloud.quanttide.com`，桶 `qtcloud-work-lite`）：一屏一张四层构成图——谁在用（命令行工具 `qtcloud-work`、工作台 `qtcloud-work Studio`、本站 Lite）→ 从哪进（公共 API 网关，前缀 `/qtcloud-work`）→ 谁在干活（办公云服务端 `qtcloud-work-provider`）→ 背后靠谁（Agent 沙箱 `qtcloud-pi`）；层序即依赖方向，层内不画连线
- 契约与数据：`src/models/architecture.ts`（`columns` 分层、`nodes` 三行文案、`meta` 只进悬停）、`data/architecture/work.ts` 一张图；`tests/architecture-source.test.ts` 把图上事实逐条钉回本仓源文件（cli 的默认基址、studio 的同一基址、provider README 的路由与令牌头、terraform README 的函数名与桶名、两台 workflow 的域名与桶名），事实全在本仓、不设跳过分支
- 部署与基础设施：`.github/workflows/deploy-lite.yml`（`lite/*` tag → npm ci → npm test → build → 上传 → 刷 CDN）与 `manifests/terraform/lite.tf`（桶 + 公开访问块 + CDN + https_force + DNS `lite.work.cloud`），`variables.tf` 补 `lite_bucket_name` / `lite_cdn_domain`
- 产品文档：`docs/api-references/lite.md`（页面结构）、`docs/dev-guide/lite.md`（产品边界与接口）、`docs/user-guide/lite.md`（用户指南）、`docs/intro/lite.md`（产品定位）
