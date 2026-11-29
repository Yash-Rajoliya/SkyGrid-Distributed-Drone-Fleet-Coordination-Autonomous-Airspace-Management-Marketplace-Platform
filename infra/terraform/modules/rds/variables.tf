variable "identifier" {
  type        = string
  description = "RDS instance identifier"
}

variable "vpc_id" {
  type        = string
  description = "Target VPC ID"
}

variable "subnet_ids" {
  type        = list(string)
  description = "Private subnet IDs for the DB subnet group"
}

variable "allowed_cidr_blocks" {
  type        = list(string)
  description = "CIDR blocks allowed to connect on TCP 5432"
}

variable "engine_version" {
  type        = string
  default     = "16.4"
  description = "PostgreSQL engine version"
}

variable "instance_class" {
  type        = string
  default     = "db.t4g.medium"
  description = "RDS instance class"
}

variable "allocated_storage" {
  type        = number
  default     = 50
  description = "Allocated storage in GiB"
}

variable "db_name" {
  type        = string
  default     = "fleet_coord"
  description = "Initial database name"
}

variable "master_username" {
  type        = string
  default     = "fleet_admin"
  description = "Master database username"
}

variable "kms_key_arn" {
  type        = string
  default     = null
  description = "Optional KMS key ARN for storage encryption"
}

variable "multi_az" {
  type        = bool
  default     = true
  description = "Enable Multi-AZ deployment"
}

variable "skip_final_snapshot" {
  type        = bool
  default     = false
  description = "Skip final snapshot on destroy"
}

variable "deletion_protection" {
  type        = bool
  default     = true
  description = "Enable RDS deletion protection"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}