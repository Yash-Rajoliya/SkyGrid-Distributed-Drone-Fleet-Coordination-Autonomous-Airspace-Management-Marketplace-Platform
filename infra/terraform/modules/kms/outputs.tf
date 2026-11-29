output "key_id" {
  value       = aws_kms_key.this.key_id
  description = "KMS key ID"
}

output "key_arn" {
  value       = aws_kms_key.this.arn
  description = "KMS key ARN"
}

output "alias_name" {
  value       = aws_kms_alias.this.name
  description = "KMS alias name"
}