output "vpc_id" {
  value       = module.vpc.vpc_id
  description = "Regional cell VPC ID"
}

output "eks_cluster_name" {
  value       = module.eks.cluster_name
  description = "Regional cell EKS cluster name"
}

output "rds_endpoint" {
  value       = module.rds.endpoint
  description = "Regional cell RDS endpoint"
}

output "redis_primary_endpoint" {
  value       = module.redis.primary_endpoint_address
  description = "Regional cell Redis primary endpoint"
}

output "kafka_bootstrap_brokers_tls" {
  value       = module.kafka.bootstrap_brokers_tls
  description = "Regional cell Kafka TLS bootstrap brokers"
}

output "artifacts_bucket_name" {
  value       = module.s3.bucket_id
  description = "Regional cell S3 artifacts bucket"
}

output "opensearch_endpoint" {
  value       = module.opensearch.domain_endpoint
  description = "Regional cell OpenSearch domain endpoint"
}

output "kms_key_arn" {
  value       = module.kms.key_arn
  description = "Regional cell KMS key ARN"
}