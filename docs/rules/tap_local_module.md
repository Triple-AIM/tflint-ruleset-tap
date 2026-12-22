# tap_local_module

A local module's `source` points to a directory directly below `modules/`.

## Source

[HashiCorp, Terraform style guide, "Local modules"](https://developer.hashicorp.com/terraform/language/style#local-modules):

> We recommend that you define child modules in the `./modules/<module_name>` directory.

Calls between shared modules pass too, such as `source = "../kms_key"` from `modules/s3_bucket`.

## How to fix

Move the module to `modules/<name>` and update its `source`. A module's `source` is not part of any resource address, so moving it changes no state. Run `terraform init` afterwards.
