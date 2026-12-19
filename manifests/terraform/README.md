# qtcloud-work 部署选型（IaC）

## 部署选型

| 维度 | 选型 | 说明 |
|------|------|------|
| 服务端（provider） | FC 3.0 容器函数 `qtcloud-work-prod` + 桶 `qtcloud-work-provider` | Go 单二进制，`src/provider`；数据落对象存储（store 驱动 oss），不进镜像；挂载平台 VPC 以访问 qtcloud-pi 的 PrivateLink 终端节点 |
| 办公云 Lite（轻量客户端） | 桶 `qtcloud-work-lite` + CDN `lite.work.cloud.quanttide.com` | Vite 静态站，`src/lite`；桶公共读 + 静态托管（index/error 都指 index.html）；四层子域须 acme.sh 单域名证书，续期钩子 `~/.acme.sh/deploy-cdn-cert-work-cloud-lite.sh` |

## 本 IaC 范围

- **应用级**（`qtcloud-work-<env>` 命名）：
  - `provider.tf`：调用 `quanttide-terraform-toolkit` 的 `aliyun-fc-service` 模块（FC 函数、角色、HTTP 触发器）+ 私有桶 `qtcloud-work-provider`
  - `lite.tf`：桶 `qtcloud-work-lite` + 关闭桶级 BlockPublicAccess + CDN 域名 + `https_force` + DNS 记录 `lite.work.cloud`
- 读取 `quanttide-platform/terraform.tfstate` 的 VPC、交换机与安全组

## provider 发布

- 基础设施：`terraform apply`（`provider.tf`，状态 key `qtcloud-work/provider.tfstate`）
- 构建上传：`.github/workflows/deploy-provider.yml`（推送 tag `provider/*` 触发 → go vet/test → 构建镜像推 ACR → terraform apply -target → 回读 `/healthz`）
- 环境变量：`QTCLOUD_WORK_STORE_DRIVER=oss`、`QTCLOUD_WORK_STORE_PATH=qtcloud-work-provider`、`QTCLOUD_WORK_OSS_*`（AK/SK 由 workflow 从 org secrets 注入，明文落 tfstate）、`QTCLOUD_PI_BASE_URL`（仓库变量，指向 qtcloud-pi 的 FC 内网 HTTP 触发器）

## lite 发布

- 基础设施：`manifests/terraform/lite.tf`（状态 key `qtcloud-work/lite.tfstate`）；**线上由 CLI 创建（2026-12-19 起站），state 待 terraform import 收敛**
- 构建上传：`.github/workflows/deploy-lite.yml`（推送 tag `lite/*` 触发 → npm ci → npm test → build → 上传桶 → 刷 CDN）
- 起站时的云侧：桶公共读前先关桶级 BlockPublicAccess（`manifests/scripts/close_bpa.py`），否则 `set-acl public-read` 回 `Put public bucket acl is not allowed`

## 使用

```sh
terraform init \
  -backend-config="bucket=quanttide-terraform-state" \
  -backend-config="key=qtcloud-work/provider.tfstate" \
  -backend-config="region=cn-hangzhou"
terraform plan
terraform apply
```
