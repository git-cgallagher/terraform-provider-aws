# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

variable "region" {
  description = "Region to create the directory in"
  type        = string
  default     = "us-east-1"
}

variable "domain_name" {
  description = "Fully qualified domain name of the directory. It is never published in DNS"
  type        = string
  default     = "tfacc.example.com"
}
