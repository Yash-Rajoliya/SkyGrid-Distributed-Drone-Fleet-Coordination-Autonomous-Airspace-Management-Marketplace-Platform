resource "aws_cloudwatch_log_group" "this" {
  for_each = toset(var.log_group_names)

  name              = each.value
  retention_in_days = var.retention_days
  kms_key_id        = var.kms_key_arn

  tags = merge(var.tags, {
    Name = each.value
  })
}

resource "aws_cloudwatch_metric_alarm" "high_cpu" {
  count = var.alarm_cpu_threshold > 0 ? 1 : 0

  alarm_name          = "${var.name_prefix}-high-cpu"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  evaluation_periods  = 2
  metric_name         = "CPUUtilization"
  namespace           = "AWS/EC2"
  period              = 60
  statistic           = "Average"
  threshold           = var.alarm_cpu_threshold
  alarm_description   = "High CPU utilization alert for ${var.name_prefix}"
  alarm_actions       = var.alarm_actions

  tags = var.tags
}