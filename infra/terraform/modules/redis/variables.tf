variable "name_prefix" {
  type        = string
  description = "Prefix for Redis resources"
}

variable "vpc_id" {
  type        = string
  description = "Target VPC ID"
}

variable "subnet_ids" {
  type        = list(string)
  description = "Subnet IDs for the cache subnet group"
}

variable "allowed_cidr_blocks" {
  type        = list(string)
  description = "Allowed CIDR blocks for port 6379"
}

variable "node_type" {
  type        = string
  default     = "cache.t4g.medium"
  description = "ElastiCache node type"
}

variable "num_cache_clusters" {
  type        = number
  default     = 2
  description = "Number of cache clusters in replication group"
}

variable "engine_version" {
  type        = string
  default     = "7.1"
  description = "Redis engine version"
}

variable "transit_encryption_enabled" {
  type        = bool
  default     = true
  description = "Enable TLS in transit"
}

variable "kms_key_arn" {
  type        = string
  default     = null
  description = "Optional KMS key ARN for encryption at rest"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}