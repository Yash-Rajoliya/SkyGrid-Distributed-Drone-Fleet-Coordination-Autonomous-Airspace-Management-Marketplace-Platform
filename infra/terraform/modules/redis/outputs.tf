output "primary_endpoint_address" {
  value       = aws_elasticache_replication_group.this.primary_endpoint_address
  description = "Redis primary endpoint address"
}

output "reader_endpoint_address" {
  value       = aws_elasticache_replication_group.this.reader_endpoint_address
  description = "Redis reader endpoint address"
}

output "port" {
  value       = 6379
  description = "Redis TCP port"
}