# qtcloud-work 部署选型（IaC）

## 部署选型

| 维度 | 选型 | 说明 |
|------|------|------|
| 服务端（provider） | FC 3.0 容器函数 `qtcloud-work-prod` + 桶 `qtcloud-work-provider` | Go 单二进制，`src/provider`；数据落对象存储（store 驱动 oss），不进镜像；挂载平台 VPC 以访问 qtcloud-pi 的 PrivateLink 终端节点 |

## 本 IaC 范围

- **应用级**（`qtcloud-work-<env>` 命名）：
  - `provider.tf`：调用 `quanttide-terraform-toolkit` 的 `aliyun-fc-service` 模块（FC 函数、角色、HTTP 触发器）+ 私有桶 `qtcloud-work-provider`
- 读取 `quanttide-platform/terraform.tfstate` 的 VPC、交换机与安全组

## provider 发布

- 基础设施：`terraform apply`（`provider.tf`，状态 key `qtcloud-work/provider.tfstate`）
- 构建上传：`.github/workflows/deploy-provider.yml`（推送 tag `provider/*` 触发 → go vet/test → 构建镜像推 ACR → terraform apply -target → 回读 `/healthz`）
- 环境变量：`QTCLOUD_WORK_STORE_DRIVER=oss`、`QTCLOUD_WORK_STORE_PATH=qtcloud-work-provider`、`QTCLOUD_WORK_OSS_*`（AK/SK 由 workflow 从 org secrets 注入，明文落 tfstate）、`QTCLOUD_PI_BASE_URL`（仓库变量，指向 qtcloud-pi 的 FC 内网 HTTP 触发器）

## 使用

```sh
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud-work/provider.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform plan
terraform apply
```
