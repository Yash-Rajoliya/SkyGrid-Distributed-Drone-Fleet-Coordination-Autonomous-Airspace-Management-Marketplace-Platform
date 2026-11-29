variable "bucket_name" {
  type        = string
  description = "Globally unique S3 bucket name"
}

variable "versioning_enabled" {
  type        = bool
  default     = true
  description = "Enable bucket versioning"
}

variable "kms_key_arn" {
  type        = string
  default     = null
  description = "Optional KMS key ARN for SSE-KMS encryption"
}

variable "retention_days" {
  type        = number
  default     = 90
  description = "Expiration age in days for lifecycle policy (0 disables)"
}

variable "lifecycle_prefix" {
  type        = string
  default     = ""
  description = "Key prefix for lifecycle expiration rule"
}

variable "force_destroy" {
  type        = bool
  default     = false
  description = "Allow destroying non-empty bucket"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}