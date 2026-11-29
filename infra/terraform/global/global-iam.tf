variable "name_prefix" {
  type        = string
  description = "Name prefix for global IAM roles and policies"
}

variable "audit_bucket_arns" {
  type        = list(string)
  default     = []
  description = "List of regional S3 audit/artifact bucket ARNs"
}

data "aws_iam_policy_document" "cross_region_audit_assume" {
  statement {
    effect = "Allow"
    principals {
      type        = "Service"
      identifiers = ["s3.amazonaws.com", "ec2.amazonaws.com"]
    }
    actions = ["sts:AssumeRole"]
  }
}

resource "aws_iam_role" "global_audit_replication" {
  name               = "${var.name_prefix}-global-audit-role"
  assume_role_policy = data.aws_iam_policy_document.cross_region_audit_assume.json
  tags               = var.tags
}

data "aws_iam_policy_document" "global_audit_access" {
  statement {
    effect = "Allow"
    actions = [
      "s3:GetObject",
      "s3:PutObject",
      "s3:ListBucket",
      "s3:GetBucketVersioning",
      "s3:PutBucketVersioning",
    ]
    resources = concat(
      var.audit_bucket_arns,
      [for arn in var.audit_bucket_arns : "${arn}/*"]
    )
  }
}

resource "aws_iam_role_policy" "global_audit_access" {
  count  = length(var.audit_bucket_arns) > 0 ? 1 : 0
  name   = "${var.name_prefix}-global-audit-policy"
  role   = aws_iam_role.global_audit_replication.id
  policy = data.aws_iam_policy_document.global_audit_access.json
}

output "global_audit_role_arn" {
  value       = aws_iam_role.global_audit_replication.arn
  description = "IAM role ARN for global cross-region audit/artifact operations"
}