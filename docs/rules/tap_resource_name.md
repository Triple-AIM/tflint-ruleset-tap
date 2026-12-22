# tap_resource_name

A resource's name must not repeat its type.

## Sources

[HashiCorp, Terraform style guide, "Resource naming"](https://developer.hashicorp.com/terraform/language/style#resource-naming):

> Do not include the resource type in the resource identifier since the resource address already includes it.

[Google Cloud, "General style and structure"](https://docs.cloud.google.com/docs/terraform/best-practices/general-style-structure), "Adopt a naming convention":

> In the resource name, don't repeat the resource type.

## What counts as repeating

The name contains the whole type as a run of words, with or without its provider prefix. So `aws_kms_key.archive_kms_key` and `aws_instance.web_aws_instance` are reported. `aws_kms_key.archive_key` is not, because it holds only part of the type.
