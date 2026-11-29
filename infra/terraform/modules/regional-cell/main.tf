locals {
  cell_prefix = "${var.name_prefix}-${var.region_code}"
  all_tags = merge(var.tags, {
    Region = var.region_code
    Cell   = local.cell_prefix
  })
}

module "kms" {
  source      = "../kms"
  name_prefix = "${local.cell_prefix}-cell"
  tags        = local.all_tags
}

module "vpc" {
  source               = "../vpc"
  name_prefix          = local.cell_prefix
  cidr_block           = var.vpc_cidr_block
  azs                  = var.azs
  public_subnet_cidrs  = var.public_subnet_cidrs
  private_subnet_cidrs = var.private_subnet_cidrs
  tags                 = local.all_tags
}

module "eks" {
  source       = "../eks"
  cluster_name = "${local.cell_prefix}-eks"
  subnet_ids   = module.vpc.private_subnet_ids
  tags         = local.all_tags
}

module "rds" {
  source              = "../rds"
  identifier          = "${local.cell_prefix}-db"
  vpc_id              = module.vpc.vpc_id
  subnet_ids          = module.vpc.private_subnet_ids
  allowed_cidr_blocks = [var.vpc_cidr_block]
  kms_key_arn         = module.kms.key_arn
  tags                = local.all_tags
}

module "redis" {
  source              = "../redis"
  name_prefix         = local.cell_prefix
  vpc_id              = module.vpc.vpc_id
  subnet_ids          = module.vpc.private_subnet_ids
  allowed_cidr_blocks = [var.vpc_cidr_block]
  kms_key_arn         = module.kms.key_arn
  tags                = local.all_tags
}

module "kafka" {
  source              = "../kafka"
  cluster_name        = "${local.cell_prefix}-msk"
  vpc_id              = module.vpc.vpc_id
  subnet_ids          = module.vpc.private_subnet_ids
  allowed_cidr_blocks = [var.vpc_cidr_block]
  kms_key_arn         = module.kms.key_arn
  tags                = local.all_tags
}

module "s3" {
  source      = "../s3"
  bucket_name = "${local.cell_prefix}-artifacts"
  kms_key_arn = module.kms.key_arn
  tags        = local.all_tags
}

module "opensearch" {
  source              = "../opensearch"
  domain_name         = "${local.cell_prefix}-logs"
  vpc_id              = module.vpc.vpc_id
  subnet_id           = module.vpc.private_subnet_ids[0]
  allowed_cidr_blocks = [var.vpc_cidr_block]
  kms_key_arn         = module.kms.key_arn
  tags                = local.all_tags
}

module "monitoring" {
  source = "../monitoring"
  name_prefix = local.cell_prefix
  log_group_names = [
    "/fleet/${local.cell_prefix}/mission-control",
    "/fleet/${local.cell_prefix}/telemetry",
    "/fleet/${local.cell_prefix}/audit",
  ]
  kms_key_arn = module.kms.key_arn
  tags        = local.all_tags
}