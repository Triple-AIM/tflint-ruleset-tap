# tap_terraform_file

Put `required_version` and `required_providers` in a single `terraform` block, in `terraform.tf`.

## Source

[HashiCorp, Terraform style guide, "File names"](https://developer.hashicorp.com/terraform/language/style#file-names):

> A `terraform.tf` file that contains a single `terraform` block which defines your `required_version` and `required_providers`.

The guide has no `versions.tf`. Google's guide names the same file `versions.tf`. This ruleset follows HashiCorp where the two differ.

## How to fix

Move both settings into one `terraform` block in `terraform.tf`. A backend can stay in its own `terraform` block in `backend.tf`.
