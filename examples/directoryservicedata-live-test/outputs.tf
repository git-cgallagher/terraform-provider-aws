# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

output "directory_id" {
  description = "ID of the directory"
  value       = aws_directory_service_directory.test.id
}

output "domain_name" {
  description = "Domain name of the directory"
  value       = aws_directory_service_directory.test.name
}

output "region" {
  description = "Region of the directory"
  value       = var.region
}
