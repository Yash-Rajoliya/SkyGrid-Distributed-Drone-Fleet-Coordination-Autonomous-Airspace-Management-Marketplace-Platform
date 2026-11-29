variable "domain_name" {
  type        = string
  description = "Base DNS domain name for global fleet endpoints"
}

variable "private_zone_vpc_ids" {
  type        = list(string)
  default     = []
  description = "VPC IDs associated with the private Route 53 zone"
}

variable "regional_endpoints" {
  type = map(object({
    region       = string
    endpoint     = string
    health_path  = string
    weight       = number
    is_primary   = bool
  }))
  default     = {}
  description = "Map of regional cell identifiers to routing endpoints and health check configs"
}

variable "tags" {
  type        = map(string)
  default     = {}
  description = "Common tags applied to DNS resources"
}

resource "aws_route53_zone" "private" {
  count = length(var.private_zone_vpc_ids) > 0 ? 1 : 0

  name = "internal.${var.domain_name}"

  dynamic "vpc" {
    for_each = toset(var.private_zone_vpc_ids)
    content {
      vpc_id = vpc.value
    }
  }

  tags = merge(var.tags, {
    Name = "internal.${var.domain_name}"
  })
}

resource "aws_route53_health_check" "regional" {
  for_each = var.regional_endpoints

  fqdn              = each.value.endpoint
  port              = 443
  type              = "HTTPS"
  resource_path     = each.value.health_path
  failure_threshold = 3
  request_interval  = 10

  tags = merge(var.tags, {
    Name   = "${var.domain_name}-${each.key}-hc"
    Region = each.value.region
  })
}

output "private_zone_id" {
  value       = length(aws_route53_zone.private) > 0 ? aws_route53_zone.private[0].zone_id : null
  description = "Route 53 private hosted zone ID"
}

output "regional_health_check_ids" {
  value       = { for k, hc in aws_route53_health_check.regional : k => hc.id }
  description = "Map of region key to Route 53 health check ID"
}