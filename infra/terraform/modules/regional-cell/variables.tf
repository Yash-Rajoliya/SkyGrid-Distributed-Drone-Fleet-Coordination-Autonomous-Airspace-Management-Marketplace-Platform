variable "name_prefix" {
  type        = string
  description = "Base name prefix for the platform"
}

variable "region_code" {
  type        = string
  description = "Short regional cell identifier (e.g., ap-south-1)"
}

variable "vpc_cidr_block" {
  type        = string
  description = "CIDR block for the regional cell VPC"
}

variable "azs" {
  type        = list(string)
  description = "Availability zones for the regional cell"
}

variable "public_subnet_cidrs" {
  type        = list(string)
  description = "Public subnet CIDR blocks"
}

variable "private_subnet_cidrs" {
  type        = list(string)
  description = "Private subnet CIDR blocks"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to all regional cell resources"
}