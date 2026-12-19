# ============================================================
# provider（qtcloud-work 服务端）—— 阿里云 FC 3.0 容器部署
#
# 镜像由 .github/workflows/deploy-provider.yml 构建推送，函数本身由该 workflow
# 的 terraform apply 创建（-target 只带 provider 相关资源）。
#
# 运行时数据全在对象存储（store 驱动 oss，桶 <应用>-provider）：
# 工作区记录与会话状态不进镜像、不进二进制，改数据不发版、不重启。
# 工作区对话经 qtcloud-pi 的 Agent Sandbox PrivateLink 终端节点访问，
# 因此函数挂在 quanttide-platform 的系统级 VPC 下。
# ============================================================

resource "alicloud_oss_bucket" "provider" {
  bucket = var.oss_data_bucket

  tags = {
    project     = var.project
    environment = var.environment
  }
}

resource "alicloud_oss_bucket_acl" "provider" {
  bucket = alicloud_oss_bucket.provider.bucket
  acl    = "private"
}

# 系统级 VPC 与安全组由 quanttide-platform 管理；provider 挂到同一 VPC 才能访问
# qtcloud-pi 的 Agent Sandbox PrivateLink 终端节点。
data "terraform_remote_state" "platform" {
  backend = "oss"

  config = {
    bucket = "quanttide-terraform-state"
    key    = "quanttide-platform/terraform.tfstate"
    region = var.region
  }
}

module "provider" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-fc-service?ref=aliyun-fc-service/v0.2.1"

  name        = local.app_name_prefix
  description = "qtcloud-work 服务端（工作区与产物存取、工作区对话编排，数据落 OSS）"
  image       = var.image
  port        = 8080
  cpu         = 0.5
  memory_size = 512
  timeout     = var.fc_timeout
  region      = var.region
  project     = var.project
  environment = var.environment

  vpc_id            = data.terraform_remote_state.platform.outputs.vpc_id
  vswitch_ids       = [data.terraform_remote_state.platform.outputs.vswitch_id]
  security_group_id = data.terraform_remote_state.platform.outputs.security_group_id

  environment_variables = {
    LISTEN_ADDR                        = ":8080"
    QTCLOUD_WORK_STORE_DRIVER          = "oss"
    QTCLOUD_WORK_STORE_PATH            = alicloud_oss_bucket.provider.bucket
    QTCLOUD_WORK_OSS_ENDPOINT          = var.oss_endpoint
    QTCLOUD_WORK_OSS_ACCESS_KEY_ID     = var.oss_access_key_id
    QTCLOUD_WORK_OSS_ACCESS_KEY_SECRET = var.oss_access_key_secret
    QTCLOUD_WORK_TOKEN                 = var.work_token
    QTCLOUD_PI_BASE_URL                = var.pi_base_url
    QTCLOUD_PI_TRAFFIC_TOKEN           = var.pi_traffic_token
  }
}
