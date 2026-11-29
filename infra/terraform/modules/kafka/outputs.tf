output "cluster_arn" {
  value       = aws_msk_cluster.this.arn
  description = "MSK cluster ARN"
}

output "bootstrap_brokers" {
  value       = aws_msk_cluster.this.bootstrap_brokers
  description = "Plaintext bootstrap brokers string"
}

output "bootstrap_brokers_tls" {
  value       = aws_msk_cluster.this.bootstrap_brokers_tls
  description = "TLS bootstrap brokers string"
}