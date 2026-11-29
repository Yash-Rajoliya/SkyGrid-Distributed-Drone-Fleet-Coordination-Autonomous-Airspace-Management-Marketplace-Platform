output "domain_endpoint" {
  value       = aws_opensearch_domain.this.endpoint
  description = "OpenSearch domain endpoint"
}

output "domain_arn" {
  value       = aws_opensearch_domain.this.arn
  description = "OpenSearch domain ARN"
}