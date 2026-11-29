output "vpc_id" {
  value       = module.regional_cell.vpc_id
  description = "VPC ID for region-c"
}

output "eks_cluster_name" {
  value       = module.regional_cell.eks_cluster_name
  description = "EKS cluster name for region-c"
}

output "rds_endpoint" {
  value       = module.regional_cell.rds_endpoint
  description = "RDS endpoint for region-c"
}

output "redis_primary_endpoint" {
  value       = module.regional_cell.redis_primary_endpoint
  description = "Redis primary endpoint for region-c"
}

output "kafka_bootstrap_brokers_tls" {
  value       = module.regional_cell.kafka_bootstrap_brokers_tls
  description = "Kafka TLS bootstrap brokers for region-c"
}

output "artifacts_bucket_name" {
  value       = module.regional_cell.artifacts_bucket_name
  description = "S3 artifacts bucket name for region-c"
}

output "opensearch_endpoint" {
  value       = module.regional_cell.opensearch_endpoint
  description = "OpenSearch endpoint for region-c"
}

output "kms_key_arn" {
  value       = module.regional_cell.kms_key_arn
  description = "KMS key ARN for region-c"
}