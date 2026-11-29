variable "role_name" {
  type        = string
  description = "Name of the IAM role"
}

variable "principal_type" {
  type        = string
  default     = "Service"
  description = "IAM principal type (Service, AWS, Federated)"
}

variable "principal_identifiers" {
  type        = list(string)
  description = "List of principal identifiers allowed to assume the role"
}

variable "inline_policy_json" {
  type        = string
  default     = null
  description = "Optional JSON inline policy document"
}

variable "managed_policy_arns" {
  type        = list(string)
  default     = []
  description = "List of managed policy ARNs to attach"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}