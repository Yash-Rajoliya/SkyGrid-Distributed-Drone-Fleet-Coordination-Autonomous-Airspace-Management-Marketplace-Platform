output "log_group_arns" {
  value       = { for k, lg in aws_cloudwatch_log_group.this : k => lg.arn }
  description = "Map of log group name to ARN"
}