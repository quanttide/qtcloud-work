variable "region" {
  description = "阿里云地域"
  type        = string
  default     = "cn-hangzhou"
}

variable "project" {
  description = "项目名（资源命名前缀）"
  type        = string
  default     = "qtcloud-work"
}

variable "environment" {
  description = "环境：dev / prod"
  type        = string
  default     = "prod"
}

# ---- provider（FC 容器函数）----

variable "image" {
  description = "provider 的 FC 容器镜像（ACR 地址）。由 deploy-provider.yml 注入"
  type        = string
  default     = ""
}

variable "oss_data_bucket" {
  description = "provider 运行时持久化桶（私有，QTCLOUD_WORK_STORE_PATH）；命名规范 <应用>-provider"
  type        = string
  default     = "qtcloud-work-provider"
}

variable "oss_endpoint" {
  description = "阿里云 OSS Endpoint（QTCLOUD_WORK_OSS_ENDPOINT）"
  type        = string
  default     = "oss-cn-hangzhou.aliyuncs.com"
}

variable "oss_access_key_id" {
  description = "provider 运行时访问 OSS 的 AccessKey ID（会明文落入 tfstate）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "oss_access_key_secret" {
  description = "provider 运行时访问 OSS 的 AccessKey Secret（会明文落入 tfstate）"
  type        = string
  sensitive   = true
  default     = ""
}

variable "work_token" {
  description = "工作区接口令牌（QTCLOUD_WORK_TOKEN）；调用方放在 X-Qtcloud-Work-Token 头"
  type        = string
  sensitive   = true
  default     = ""
}
