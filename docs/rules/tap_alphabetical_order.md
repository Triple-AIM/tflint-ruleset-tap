# tap_alphabetical_order

Keep `variable` and `output` blocks in alphabetical order within each file.

## Source

[HashiCorp, Terraform style guide, "File names"](https://developer.hashicorp.com/terraform/language/style#file-names):

> A `outputs.tf` file that contains all output blocks in alphabetical order.

> A `variables.tf` file that contains all variable blocks in alphabetical order.

The rule reports each block that sorts before the one above it.
