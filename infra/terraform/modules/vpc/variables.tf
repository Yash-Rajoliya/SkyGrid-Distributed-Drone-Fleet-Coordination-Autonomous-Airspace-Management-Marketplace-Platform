variable "name_prefix" {
  type        = string
  description = "Prefix applied to VPC resources"
}

variable "cidr_block" {
  type        = string
  description = "CIDR block for the VPC"
}

variable "azs" {
  type        = list(string)
  description = "Availability zones for subnet placement"
}

variable "public_subnet_cidrs" {
  type        = list(string)
  default     = []
  description = "CIDR blocks for public subnets"
}

variable "private_subnet_cidrs" {
  type        = list(string)
  default     = []
  description = "CIDR blocks for private subnets"
}

variable "enable_nat_gateway" {
  type        = bool
  default     = true
  description = "Whether to provision NAT gateways for private subnets"
}

variable "single_nat_gateway" {
  type        = bool
  default     = true
  description = "Whether to share a single NAT gateway across AZs"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}