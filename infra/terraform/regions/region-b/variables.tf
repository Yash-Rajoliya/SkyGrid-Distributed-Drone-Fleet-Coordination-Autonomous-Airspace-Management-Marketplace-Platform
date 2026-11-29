variable "aws_region" {
  type        = string
  default     = "ap-west-1"
  description = "AWS region for region-b"
}

variable "name_prefix" {
  type        = string
  default     = "drone-fleet"
  description = "Name prefix for region-b resources"
}

variable "environment" {
  type        = string
  default     = "prod"
  description = "Deployment environment name"
}

variable "vpc_cidr_block" {
  type        = string
  default     = "10.20.0.0/16"
  description = "VPC CIDR block for region-b"
}

variable "azs" {
  type        = list(string)
  default     = ["ap-west-1a", "ap-west-1b"]
  description = "Availability zones for region-b"
}

variable "public_subnet_cidrs" {
  type        = list(string)
  default     = ["10.20.1.0/24", "10.20.2.0/24"]
  description = "Public subnet CIDRs for region-b"
}

variable "private_subnet_cidrs" {
  type        = list(string)
  default     = ["10.20.11.0/24", "10.20.12.0/24"]
  description = "Private subnet CIDRs for region-b"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags for region-b"
}