variable "cluster_name" {
  type        = string
  description = "MSK cluster name"
}

variable "vpc_id" {
  type        = string
  description = "Target VPC ID"
}

variable "subnet_ids" {
  type        = list(string)
  description = "Subnet IDs across AZs for MSK brokers"
}

variable "allowed_cidr_blocks" {
  type        = list(string)
  description = "Allowed CIDR blocks for Kafka ports"
}

variable "kafka_version" {
  type        = string
  default     = "3.7.x"
  description = "Apache Kafka version"
}

variable "number_of_broker_nodes" {
  type        = number
  default     = 3
  description = "Number of broker nodes"
}

variable "broker_instance_type" {
  type        = string
  default     = "kafka.m5.large"
  description = "MSK broker instance type"
}

variable "ebs_volume_size_gb" {
  type        = number
  default     = 100
  description = "EBS volume size per broker in GiB"
}

variable "kms_key_arn" {
  type        = string
  default     = null
  description = "Optional KMS key ARN for broker storage encryption"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}