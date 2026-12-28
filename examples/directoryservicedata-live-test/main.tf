# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# One AWS Managed Microsoft AD in its own VPC, for the acceptance tests to share.
# The VPC has no internet gateway, NAT gateway or peering, so nothing outside it
# can reach the directory. The tests use only the AWS APIs.

terraform {
  required_version = ">= 1.12"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = ">= 6.67"
    }
    random = {
      source  = "hashicorp/random"
      version = ">= 3.6"
    }
  }
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      # Directory Service allows no commas in tag values.
      Name    = "tf-acc-shared-directory"
      Purpose = "one-time provider acceptance test - safe to delete"
    }
  }
}

data "aws_availability_zones" "available" {
  state = "available"

  filter {
    name   = "opt-in-status"
    values = ["opt-in-not-required"]
  }
}

resource "aws_vpc" "test" {
  cidr_block = "10.99.0.0/24"
}

resource "aws_subnet" "test" {
  count = 2

  vpc_id            = aws_vpc.test.id
  availability_zone = data.aws_availability_zones.available.names[count.index]
  cidr_block        = cidrsubnet(aws_vpc.test.cidr_block, 2, count.index)
}

# Nothing signs in with this password. It only exists because AWS requires one.
resource "random_password" "admin" {
  length           = 32
  min_lower        = 1
  min_numeric      = 1
  min_special      = 1
  min_upper        = 1
  override_special = "!#%*-_=+"
}

resource "aws_directory_service_directory" "test" {
  name                         = var.domain_name
  password                     = random_password.admin.result
  type                         = "MicrosoftAD"
  edition                      = "Standard"
  enable_directory_data_access = true

  vpc_settings {
    vpc_id     = aws_vpc.test.id
    subnet_ids = aws_subnet.test[*].id
  }
}
