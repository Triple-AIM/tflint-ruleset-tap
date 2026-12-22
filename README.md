# tflint-ruleset-tap

Opinionated Terraform naming and layout rules, as a [TFLint](https://github.com/terraform-linters/tflint) plugin.

Most rules come from a published style guide. Each rule's page in [docs/rules](docs/rules) quotes the source. Where the guides disagree, this ruleset follows them in this order:

1. HashiCorp: the [Terraform style guide](https://developer.hashicorp.com/terraform/language/style) and the Terraform documentation.
2. Google Cloud: [Terraform best practices](https://docs.cloud.google.com/docs/terraform/best-practices/general-style-structure).
3. [Terraform Best Practices](https://www.terraform-best-practices.com/).

A few rules cover ground no guide sets. Each of those pages says so, and gives the reason.

The rules have no options. A rule that needs judgement is not here.

## Rules

| Rule | Checks |
|---|---|
| [tap_alphabetical_order](docs/rules/tap_alphabetical_order.md) | Variables and outputs are in alphabetical order within each file. |
| [tap_backend_file](docs/rules/tap_backend_file.md) | A root module's backend is in `backend.tf`. |
| [tap_local_module](docs/rules/tap_local_module.md) | Local modules are at `modules/<name>`. |
| [tap_module_configuration](docs/rules/tap_module_configuration.md) | A shared module has no `provider` blocks and no backend. |
| [tap_module_name](docs/rules/tap_module_name.md) | A `module` block's name ends with the name of the module it calls. |
| [tap_module_readme](docs/rules/tap_module_readme.md) | A shared module has a `README.md`. |
| [tap_providers_file](docs/rules/tap_providers_file.md) | A root module's `provider` blocks are in `providers.tf`. |
| [tap_refactoring_file](docs/rules/tap_refactoring_file.md) | `moved`, `import` and `removed` blocks are in `refactoring.tf`. |
| [tap_resource_name](docs/rules/tap_resource_name.md) | A resource name doesn't repeat its type. |
| [tap_terraform_file](docs/rules/tap_terraform_file.md) | `required_version` and `required_providers` are in one `terraform` block in `terraform.tf`. |
| [tap_this_name](docs/rules/tap_this_name.md) | `this` names a resource with no others of its type, and `main` is not used. |

A shared module is any directory below a directory named `modules`.

TFLint's bundled [Terraform ruleset](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/main/docs/rules/README.md) covers the rest of the HashiCorp guide, such as snake_case names, variable types and descriptions, and `main.tf`, `variables.tf` and `outputs.tf`. Turn on all of its rules beside this plugin.

## Usage

Add this to `.tflint.hcl` at the top of the repository:

```hcl
plugin "terraform" {
  enabled = true
  preset  = "all"
}

plugin "tap" {
  enabled = true
  source  = "github.com/Triple-AIM/tflint-ruleset-tap"
  version = "0.1.0"
}
```

Install the plugin, then run TFLint over every directory:

```bash
tflint --init
```

```bash
tflint --recursive --config "$(pwd)/.tflint.hcl"
```

The `--config` path must be absolute. With `--recursive`, TFLint otherwise looks for a config file in each directory, and finds none.

TFLint checks each release against its GitHub artifact attestation before installing it. Warnings fail the run, so CI fails on any finding.

## Development

```bash
make test
```

To try a change on a repository, install the plugin from this checkout:

```bash
make install
```

This puts the binary in `~/.tflint.d/plugins`. Remove `source` and `version` from the `plugin "tap"` block, so TFLint uses that binary.

To release, push a tag `v<version>` that matches `Version` in `main.go`. The release workflow builds the binaries and attests `checksums.txt`.
