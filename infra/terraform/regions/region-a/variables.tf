variable "aws_region" {
  type        = string
  default     = "ap-south-1"
  description = "AWS region for region-a"
}

variable "name_prefix" {
  type        = string
  default     = "drone-fleet"
  description = "Name prefix for region-a resources"
}

variable "environment" {
  type        = string
  default     = "prod"
  description = "Deployment environment name"
}

variable "vpc_cidr_block" {
  type        = string
  default     = "10.10.0.0/16"
  description = "VPC CIDR block for region-a"
}

variable "azs" {
  type        = list(string)
  default     = ["ap-south-1a", "ap-south-1b"]
  description = "Availability zones for region-a"
}

variable "public_subnet_cidrs" {
  type        = list(string)
  default     = ["10.10.1.0/24", "10.10.2.0/24"]
  description = "Public subnet CIDRs for region-a"
}

variable "private_subnet_cidrs" {
  type        = list(string)
  default     = ["10.10.11.0/24", "10.10.12.0/24"]
  description = "Private subnet CIDRs for region-a"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags for region-a"
}