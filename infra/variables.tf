variable "region" {
  description = "AWS region for every resource"
  type        = string
  default     = "us-east-2"
}

variable "name" {
  description = "Base name used for the service, repository, log group and alarms"
  type        = string
  default     = "roux-photo-wall"
}

variable "photo_bucket_name" {
  description = "S3 bucket that holds the photo files (globally unique)"
  type        = string
  default     = "roux-photo-wall-wappromain"
}

variable "table_name" {
  description = "DynamoDB table for photo metadata"
  type        = string
  default     = "roux-photos"
}

variable "alert_email" {
  description = "Address that receives ALARM and OK emails"
  type        = string
}

variable "github_oidc_subject" {
  description = "Exact OIDC subject GitHub sends for main of this repository (includes owner and repo IDs)"
  type        = string
  default     = "repo:Wappromain@55459781/Roux-Photo-Wall@1491949811:ref:refs/heads/main"
}

variable "task_cpu" {
  description = "Fargate CPU units for each task (256 = 0.25 vCPU)"
  type        = string
  default     = "256"
}

variable "task_memory" {
  description = "Fargate memory in MiB for each task"
  type        = string
  default     = "512"
}

variable "min_tasks" {
  type    = number
  default = 1
}

variable "max_tasks" {
  type    = number
  default = 2
}
