---
subcategory: "Directory Service Data"
layout: "aws"
page_title: "AWS: aws_directoryservicedata_group_members_exclusive"
description: |-
  Maintains exclusive management of the members of a group in an AWS Directory Service directory.
---

# Resource: aws_directoryservicedata_group_members_exclusive

Maintains exclusive management of the members of a group in an AWS Directory Service directory. Members that aren't configured are removed from the group.

!> **WARNING:** This resource takes exclusive ownership of the group's members. The first apply removes every member that isn't in `member_names`, including those added outside Terraform. To add single members and leave the rest alone, use [`aws_directoryservicedata_group_member`](directoryservicedata_group_member.html).

~> **NOTE:** Destroying this resource doesn't remove any members. Terraform only stops managing them. To empty the group, apply `member_names = []` first.

-> **NOTE:** Directory Service Data allows 4 write requests per second per directory on Standard edition and 8 on Enterprise edition, with 10 concurrent requests. Adding or removing each member is one request.

## Example Usage

### Basic Usage

The following example assumes an existing Directory Service directory with Directory Service Data access enabled.

```terraform
resource "aws_directoryservicedata_group_members_exclusive" "example" {
  directory_id = "d-1234567890"
  group_name   = aws_directoryservicedata_group.example.sam_account_name

  member_names = [
    aws_directoryservicedata_user.example.sam_account_name,
    aws_directoryservicedata_group.nested.sam_account_name,
  ]
}
```

### Keep a group empty

```terraform
resource "aws_directoryservicedata_group_members_exclusive" "example" {
  directory_id = "d-1234567890"
  group_name   = aws_directoryservicedata_group.example.sam_account_name
  member_names = []
}
```

## Argument Reference

The following arguments are required:

* `directory_id` - (Required) ID of the directory that's associated with the group. Changing this replaces the resource.
* `group_name` - (Required) SAM account name of the group. Must be between 1 and 64 characters and must not contain any of the following characters: `: ; | = + " * ? < > / \ , [ ] @`. Changing this replaces the resource.
* `member_names` - (Required) Set of SAM account names of the users, groups, and computers in the group. An empty set removes every member. Each name must be between 1 and 63 characters and must not contain the characters listed for `group_name`.

The following arguments are optional:

* `member_realm` - (Optional) Domain name of the members. Ownership covers only the members from this domain. Defaults to the directory's own domain. To also manage members from a trusted domain, add another resource for that domain. Changing this replaces the resource.
* `region` - (Optional) Region where the group members are managed. Defaults to the provider region.

Names are matched without regard to letter case, as Active Directory does.

## Attribute Reference

This resource exports no additional attributes.

## Timeouts

[Configuration options](https://developer.hashicorp.com/terraform/language/resources/syntax#operation-timeouts):

* `create` - (Default `5m`)
* `update` - (Default `5m`)

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_directoryservicedata_group_members_exclusive.example
  identity = {
    directory_id = "d-1234567890"
    group_name   = "app-admins"
  }
}

resource "aws_directoryservicedata_group_members_exclusive" "example" {
  directory_id = "d-1234567890"
  group_name   = "app-admins"
  member_names = ["jane.doe"]
}
```

### Identity Schema

#### Required

* `directory_id` (String) ID of the directory that's associated with the group.
* `group_name` (String) SAM account name of the group.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `member_realm` (String) Domain name of the members.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Directory Service Data Group Members Exclusive using the directory ID and group name, separated by a comma. Add the member realm as a third part whenever the configuration sets `member_realm`. For example:

```terraform
import {
  to = aws_directoryservicedata_group_members_exclusive.example
  id = "d-1234567890,app-admins"
}
```

Using `terraform import`, import Directory Service Data Group Members Exclusive using the same ID. For example:

```console
% terraform import aws_directoryservicedata_group_members_exclusive.example d-1234567890,app-admins
```
