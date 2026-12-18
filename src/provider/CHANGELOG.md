# CHANGELOG

## [0.1.0-alpha.1] - 2026-12-18

### Added

- 初始化 provider：文件存储、`GET /healthz`、工作区 CRUD（`/workbenches/{workbench}/workspaces`）与 `materials` / `workflows` / `worktasks` / `artifacts` 子资源列表端点
- 新增 OSS 存储驱动（`QTCLOUD_WORK_STORE_DRIVER=oss`、`QTCLOUD_WORK_STORE_PATH` 桶名、`QTCLOUD_WORK_OSS_*` 凭据）
- 新增 Dockerfile、`manifests/terraform/`（FC + OSS 桶 `qtcloud-work-provider`）与 `deploy-provider.yml`（`provider/*` tag 触发部署）
