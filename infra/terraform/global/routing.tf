variable "routing_strategy" {
  type        = string
  default     = "weighted_failover"
  description = "Global traffic routing strategy (weighted_failover | active_active_latency)"
}

variable "default_ttl_seconds" {
  type        = number
  default     = 30
  description = "Default DNS TTL in seconds for rapid failover"
}

locals {
  active_regions = {
    for k, cfg in var.regional_endpoints : k => cfg
    if cfg.weight > 0
  }
}

output "routing_strategy" {
  value       = var.routing_strategy
  description = "Configured global routing strategy"
}

output "active_region_keys" {
  value       = sort(keys(local.active_regions))
  description = "Sorted list of active regional cell keys"
}