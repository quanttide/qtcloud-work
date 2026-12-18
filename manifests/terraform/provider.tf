# ============================================================
# provider（qtcloud-work 门户服务端）—— 阿里云 FC 3.0 容器部署
#
# 镜像由 .github/workflows/deploy-provider.yml 构建推送，函数本身由该 workflow
# 的 terraform apply 创建（-target 只带 provider 相关资源）。
#
# 运行时数据全在对象存储（store 驱动 oss，桶 <应用>-provider）：
# 工作区记录不进镜像、不进二进制，改数据不发版、不重启。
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

module "provider" {
  source = "git::https://github.com/quanttide/quanttide-terraform-toolkit.git//modules/aliyun-fc-service?ref=aliyun-fc-service/v0.2.1"

  name        = local.app_name_prefix
  description = "qtcloud-work 门户服务端（工作区记录存取与下发，数据落 OSS）"
  image       = var.image
  port        = 8080
  cpu         = 0.5
  memory_size = 512
  timeout     = 60
  region      = var.region
  project     = var.project
  environment = var.environment

  environment_variables = {
    LISTEN_ADDR                        = ":8080"
    QTCLOUD_WORK_STORE_DRIVER          = "oss"
    QTCLOUD_WORK_STORE_PATH            = alicloud_oss_bucket.provider.bucket
    QTCLOUD_WORK_OSS_ENDPOINT          = var.oss_endpoint
    QTCLOUD_WORK_OSS_ACCESS_KEY_ID     = var.oss_access_key_id
    QTCLOUD_WORK_OSS_ACCESS_KEY_SECRET = var.oss_access_key_secret
    QTCLOUD_WORK_TOKEN                 = var.work_token
  }
}
