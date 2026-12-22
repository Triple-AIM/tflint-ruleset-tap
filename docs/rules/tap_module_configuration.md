# tap_module_configuration

A shared module must not contain `provider` blocks or a backend.

## Sources

[HashiCorp, "Providers within modules"](https://developer.hashicorp.com/terraform/language/modules/develop/providers):

> A module intended to be called by one or more other modules must not contain any `provider` blocks.

[Google Cloud, "Best practices for reusable modules"](https://docs.cloud.google.com/docs/terraform/best-practices/reusable-modules), "Don't configure providers or backends":

> Shared modules must not configure providers or backends.

## How to fix

Configure providers and the backend in the root module. Pass providers to the module with the `providers` argument when it needs a non-default one.
