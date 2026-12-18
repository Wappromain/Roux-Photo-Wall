terraform {
  required_version = ">= 1.10"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.23" # 6.23 added aws_ecs_express_gateway_service
    }
    archive = {
      source  = "hashicorp/archive"
      version = "~> 2.7"
    }
  }

  # Created by infra/bootstrap. use_lockfile gives state locking with S3 alone.
  backend "s3" {
    bucket       = "roux-photo-wall-tfstate-078852545386"
    key          = "roux-photo-wall/terraform.tfstate"
    region       = "us-east-2"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      Project   = "roux-photo-wall"
      ManagedBy = "terraform"
    }
  }
}

data "aws_caller_identity" "current" {}
