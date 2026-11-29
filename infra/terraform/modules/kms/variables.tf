variable "name_prefix" {
  type        = string
  description = "Prefix used for KMS key name and alias"
}

variable "description" {
  type        = string
  default     = "Customer-managed encryption key for regional fleet resources"
  description = "Description of the KMS key"
}

variable "deletion_window_in_days" {
  type        = number
  default     = 14
  description = "Waiting period before KMS key deletion"
}

variable "enable_key_rotation" {
  type        = bool
  default     = true
  description = "Enable automatic annual key rotation"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}