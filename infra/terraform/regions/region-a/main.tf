provider "aws" {
  region = var.aws_region
}

module "regional_cell" {
  source = "../../modules/regional-cell"

  name_prefix          = var.name_prefix
  region_code          = "region-a"
  vpc_cidr_block       = var.vpc_cidr_block
  azs                  = var.azs
  public_subnet_cidrs  = var.public_subnet_cidrs
  private_subnet_cidrs = var.private_subnet_cidrs
  tags = merge(var.tags, {
    Environment = var.environment
    RegionKey   = "region-a"
    AwsRegion   = var.aws_region
  })
}