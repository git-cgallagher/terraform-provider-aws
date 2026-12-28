# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

resource "aws_directoryservicedata_group" "test" {
  directory_id     = var.directory_id
  sam_account_name = var.group_name

  other_attributes = {
    description = "Listed group"
  }
}

resource "aws_directoryservicedata_user" "test" {
  directory_id     = var.directory_id
  sam_account_name = var.user_name

  other_attributes = {
    department = "Listed department"
  }
}

variable "directory_id" {
  description = "ID of the shared directory"
  type        = string
  nullable    = false
}

variable "group_name" {
  description = "sAMAccountName of the group"
  type        = string
  nullable    = false
}

variable "user_name" {
  description = "sAMAccountName of the user"
  type        = string
  nullable    = false
}
