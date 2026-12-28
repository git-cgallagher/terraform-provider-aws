# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

list "aws_directoryservicedata_group" "test" {
  provider = aws

  include_resource = true

  config {
    directory_id = var.directory_id
  }
}

list "aws_directoryservicedata_user" "test" {
  provider = aws

  include_resource = true

  config {
    directory_id = var.directory_id
  }
}
