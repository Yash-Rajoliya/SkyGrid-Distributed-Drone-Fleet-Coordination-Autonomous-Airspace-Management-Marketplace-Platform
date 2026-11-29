variable "name_prefix" {
  type        = string
  description = "Prefix for monitoring resources"
}

variable "log_group_names" {
  type        = list(string)
  default     = []
  description = "CloudWatch log group names to create"
}

variable "retention_days" {
  type        = number
  default     = 30
  description = "Log retention period in days"
}

variable "kms_key_arn" {
  type        = string
  default     = null
  description = "Optional KMS key ARN for log group encryption"
}

variable "alarm_cpu_threshold" {
  type        = number
  default     = 80
  description = "CPU utilization threshold percentage (0 disables alarm)"
}

variable "alarm_actions" {
  type        = list(string)
  default     = []
  description = "SNS topic ARNs or action ARNs for alarms"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}