variable "cluster_name" {
  type        = string
  description = "Name of the EKS cluster"
}

variable "kubernetes_version" {
  type        = string
  default     = "1.31"
  description = "Kubernetes control plane version"
}

variable "subnet_ids" {
  type        = list(string)
  description = "Subnets for the EKS cluster and node group"
}

variable "endpoint_public_access" {
  type        = bool
  default     = false
  description = "Enable public access to the EKS API endpoint"
}

variable "node_instance_types" {
  type        = list(string)
  default     = ["t3.large"]
  description = "EC2 instance types for worker nodes"
}

variable "desired_nodes" {
  type        = number
  default     = 2
  description = "Desired worker node count"
}

variable "min_nodes" {
  type        = number
  default     = 1
  description = "Minimum worker node count"
}

variable "max_nodes" {
  type        = number
  default     = 6
  description = "Maximum worker node count"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to resources"
}