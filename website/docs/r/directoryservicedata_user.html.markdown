---
subcategory: "Directory Service Data"
layout: "aws"
page_title: "AWS: aws_directoryservicedata_user"
description: |-
  Manages a user in an AWS Directory Service directory.
---

# Resource: aws_directoryservicedata_user

Manages a user in an AWS Directory Service directory.

## Example Usage

### Basic Usage

The following example assumes an existing Directory Service directory with Directory Service Data access enabled.

```terraform
resource "aws_directoryservicedata_user" "example" {
  directory_id     = "d-1234567890"
  sam_account_name = "exampleuser"
  email_address    = "exampleuser@example.com"
  given_name       = "Example"
  surname          = "User"
}
```

### Other Attributes

```terraform
resource "aws_directoryservicedata_user" "manager" {
  directory_id     = "d-1234567890"
  sam_account_name = "sam.lee"
}

resource "aws_directoryservicedata_user" "example" {
  directory_id     = "d-1234567890"
  sam_account_name = "jane.doe"
  given_name       = "Jane"
  surname          = "Doe"

  other_attributes = {
    company         = "Example Corp"
    department      = "Engineering"
    displayName     = "Jane Doe"
    manager         = aws_directoryservicedata_user.manager.distinguished_name
    telephoneNumber = "+1 555 0100"
    title           = "Engineer"
  }
}
```

The keys of `other_attributes` are LDAP display names, matched without regard to letter case:

| Key | Value |
| --- | --- |
| `co` | Country or region name |
| `company` | Company |
| `department` | Department |
| `description` | Description |
| `displayName` | Display name |
| `facsimileTelephoneNumber` | Fax number |
| `homePhone` | Home telephone number |
| `info` | Notes |
| `initials` | Initials |
| `ipPhone` | IP telephone number |
| `l` | City |
| `manager` | Distinguished name of the user's manager |
| `mobile` | Mobile telephone number |
| `pager` | Pager number |
| `physicalDeliveryOfficeName` | Office |
| `postalCode` | Postal code |
| `preferredLanguage` | Preferred language |
| `st` | State or province |
| `streetAddress` | Street address |
| `telephoneNumber` | Telephone number |
| `title` | Job title |
| `wWWHomePage` | Web page |

Terraform manages only the attributes in the map and leaves any others alone. To remove an attribute from the user, remove its key. Values can't be empty.

### Account for a Service

AWS has no API for group Managed Service Accounts (gMSAs). A user with service principal names is the closest alternative, but its password isn't rotated automatically.

```terraform
resource "aws_directoryservicedata_user" "example" {
  directory_id     = "d-1234567890"
  sam_account_name = "svc-web"

  other_attributes = {
    description = "Runs the web application"
  }

  service_principal_names = [
    "HTTP/web.corp.example.com",
  ]
}
```

### Disabled User

```terraform
resource "aws_directoryservicedata_user" "example" {
  directory_id     = "d-1234567890"
  sam_account_name = "jane.doe"
  enabled          = false
}
```

AWS creates every user disabled, and its API has no request to enable one: only setting the password does that. To enable a user, use [`aws_directory_service_user_password`](directory_service_user_password.html) and leave `enabled` out.

~> **NOTE:** Setting a user's password enables the user even when `enabled` is `false`. The user then stays active until the next apply disables it again, so don't use both for one user.

Removing `enabled = false` doesn't enable the user. Change `password_wo_version` in `aws_directory_service_user_password` to do that.

## Argument Reference

The following arguments are required:

* `directory_id` - (Required) ID of the Directory that's associated with the user.
* `sam_account_name` - (Required) SAM account name of the user. Must contain only word characters, hyphens, and periods.

The following arguments are optional:

* `email_address` - (Optional) Email address of the user.
* `enabled` - (Optional) Whether the user is active. The only value that can be configured is `false`, which disables the user. If omitted, Terraform doesn't manage whether the user is active. See [Disabled User](#disabled-user).
* `given_name` - (Optional) First name of the user.
* `other_attributes` - (Optional) Map of further directory attributes to their values. See [Other Attributes](#other-attributes).
* `region` - (Optional) Region where the user is managed. Defaults to the provider region.
* `service_principal_names` - (Optional) Set of service principal names (SPNs) of the user. Replaces any others that the user has. If omitted, Terraform doesn't manage them.
* `surname` - (Optional) Last name of the user.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `distinguished_name` - Distinguished name of the user.
* `realm` - Realm of the user.
* `sid` - Unique Security identifier (SID) of the user.
* `user_principal_name` - User principal name of the user.

## Import

In Terraform v1.12.0 and later, the [`import` block](https://developer.hashicorp.com/terraform/language/import) can be used with the `identity` attribute. For example:

```terraform
import {
  to = aws_directoryservicedata_user.example
  identity = {
    directory_id     = "d-1234567890"
    sam_account_name = "exampleuser"
  }
}

resource "aws_directoryservicedata_user" "example" {
  directory_id     = "d-1234567890"
  sam_account_name = "exampleuser"
}
```

### Identity Schema

#### Required

* `directory_id` (String) ID of the Directory Service directory where the user is managed.
* `sam_account_name` (String) SAM account name of the user.

#### Optional

* `account_id` (String) AWS Account where this resource is managed.
* `region` (String) Region where this resource is managed.

In Terraform v1.5.0 and later, use an [`import` block](https://developer.hashicorp.com/terraform/language/import) to import Directory Service Data User using the `directory_id` and `sam_account_name`. For example:

```terraform
import {
  to = aws_directoryservicedata_user.example
  id = "d-1234567890,exampleuser"
}
```

Using `terraform import`, import Directory Service Data User using the directory ID and SAM account name separated by a comma. For example:

```console
% terraform import aws_directoryservicedata_user.example d-1234567890,exampleuser
```

-> **NOTE:** An import reads every supported attribute that has a value. The next plan then removes any that the configuration leaves out, so add the ones to keep to the configuration and review the plan before applying it.
