variable "aws_region" {
  type        = string
  default     = "ap-central-1"
  description = "AWS region for region-c"
}

variable "name_prefix" {
  type        = string
  default     = "drone-fleet"
  description = "Name prefix for region-c resources"
}

variable "environment" {
  type        = string
  default     = "prod"
  description = "Deployment environment name"
}

variable "vpc_cidr_block" {
  type        = string
  default     = "10.30.0.0/16"
  description = "VPC CIDR block for region-c"
}

variable "azs" {
  type        = list(string)
  default     = ["ap-central-1a", "ap-central-1b"]
  description = "Availability zones for region-c"
}

variable "public_subnet_cidrs" {
  type        = list(string)
  default     = ["10.30.1.0/24", "10.30.2.0/24"]
  description = "Public subnet CIDRs for region-c"
}

variable "private_subnet_cidrs" {
  type        = list(string)
  default     = ["10.30.11.0/24", "10.30.12.0/24"]
  description = "Private subnet CIDRs for region-c"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags for region-c"
}