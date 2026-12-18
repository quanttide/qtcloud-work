# CHANGELOG

## [0.1.0] - 2026-12-18

### Changed

- 0.1.0 正式版，代码与 `0.1.0-rc.1` 一致

## [0.1.0-rc.1] - 2026-12-18

### Changed

- 将 `0.1.0-beta.1` 提升为 `0.1.0-rc.1`：功能冻结，进入发布候选；工作区接口已被 qtcloud `chat` 链路线上验证

## [0.1.0-beta.1] - 2026-12-18

### Changed

- 将 `0.1.0-alpha.2` 提升为 `0.1.0-beta.1`：工作区接口去掉工作台层级，提供 `/workspaces`、`/workspaces/{workspace}`、`/workspaces/{workspace}/categories` 与 `/workspaces/{workspace}/categories/{category}/artifacts/{artifact}`；共享令牌鉴权与只登记自身工作区的 `metadata.json` 纳入 beta 基线

## [0.1.0-alpha.2] - 2026-12-18

### Changed

- 工作区接口去掉工作台层级：路径改为 `/workspaces`、`/workspaces/{workspace}`、`/workspaces/{workspace}/categories/{category}/artifacts[/{artifact}]`
- 对象键改为 `workspaces/<工作区>.json` 与 `workspaces/<工作区>/categories/<类别>/artifacts/<产物>`；类别由产物目录推导
- 接口新增 `X-Qtcloud-Work-Token` 共享令牌校验（`QTCLOUD_WORK_TOKEN`），未配置时不挂载工作区路由
- 删除 `materials` / `workflows` / `worktasks` 子资源列表端点，桶内只保留本 provider 的工作区数据与自己的 `metadata.json`

## [0.1.0-alpha.1] - 2026-12-18

### Added

- 初始化 provider：文件存储、`GET /healthz`、工作区 CRUD（`/workbenches/{workbench}/workspaces`）与 `materials` / `workflows` / `worktasks` / `artifacts` 子资源列表端点
- 新增 OSS 存储驱动（`QTCLOUD_WORK_STORE_DRIVER=oss`、`QTCLOUD_WORK_STORE_PATH` 桶名、`QTCLOUD_WORK_OSS_*` 凭据）
- 新增 Dockerfile、`manifests/terraform/`（FC + OSS 桶 `qtcloud-work-provider`）与 `deploy-provider.yml`（`provider/*` tag 触发部署）
