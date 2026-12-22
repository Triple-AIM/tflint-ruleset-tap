# tap_module_name

A `module` block's name ends with the name of the module it calls. Put a purpose in front when it helps: `module "archive_s3_bucket"` calls `modules/s3_bucket`.

The module's name is its directory for a local source, and the `<name>` part of a registry source, with `-` replaced by `_`.

## Reason

No guide sets this. It is a house rule, built on HashiCorp's reason for the opposite rule on resources.

[HashiCorp, Terraform style guide, "Resource naming"](https://developer.hashicorp.com/terraform/language/style#resource-naming):

> Do not include the resource type in the resource identifier since the resource address already includes it.

A resource reference names its type: `aws_kms_key.archive.arn`. A module reference does not: `module.archive.arn` could be a key, a bucket or anything else. So where the address lacks the type, the name carries it. `module.archive_kms_key.arn` reads; `module.archive_key.arn` does not.

Taking the name from the `source` leaves one right answer, so there is nothing to debate.

## How to fix

Renaming a module block changes the address of everything in it. Add a `moved` block from the old name to the new one, in `refactoring.tf`.
