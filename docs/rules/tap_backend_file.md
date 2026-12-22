# tap_backend_file

Put a root module's backend configuration in `backend.tf`.

## Source

[HashiCorp, Terraform style guide, "File names"](https://developer.hashicorp.com/terraform/language/style#file-names):

> A `backend.tf` file that contains your backend configuration. You can define multiple `terraform` blocks in your configuration to separate your backend configuration from your Terraform and provider versioning configuration.

A shared module should have no backend at all. `tap_module_configuration` covers that case.
