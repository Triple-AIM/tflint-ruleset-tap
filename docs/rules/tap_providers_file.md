# tap_providers_file

Put all of a root module's `provider` blocks in `providers.tf`.

## Source

[HashiCorp, Terraform style guide, "File names"](https://developer.hashicorp.com/terraform/language/style#file-names):

> A `providers.tf` file that contains all `provider` blocks and configuration.

A shared module should have no `provider` blocks at all. `tap_module_configuration` covers that case.
