variable "domain_name" {
  type        = string
  description = "OpenSearch domain name"
}

variable "vpc_id" {
  type        = string
  description = "Target VPC ID"
}

variable "subnet_id" {
  type        = string
  description = "Private subnet ID for single-AZ VPC OpenSearch placement"
}

variable "allowed_cidr_blocks" {
  type        = list(string)
  description = "Allowed CIDR blocks for HTTPS access"
}

variable "engine_version" {
  type        = string
  default     = "OpenSearch_2.15"
  description = "OpenSearch engine version"
}

variable "instance_type" {
  type        = string
  default     = "t3.small.search"
  description = "Data node instance type"
}

variable "instance_count" {
  type        = number
  default     = 1
  description = "Number of data nodes"
}

variable "ebs_volume_size_gb" {
  type        = number
  default     = 30
  description = "EBS volume size in GiB per data node"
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