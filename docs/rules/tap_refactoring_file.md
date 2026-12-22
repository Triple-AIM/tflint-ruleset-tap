# tap_refactoring_file

Put `moved`, `import` and `removed` blocks in `refactoring.tf`.

## Reason

No guide sets a file for these. It is a house rule.

All three blocks describe a change to which address holds an existing object, rather than what infrastructure should exist. One file puts that whole surface in one place for a reviewer. In a root module, an empty `refactoring.tf` means every such change is done.

`check` blocks don't belong here. They are lasting assertions, so keep them beside what they check.

## When to delete them

Delete each block once every configuration that uses it has applied it. Version control keeps the history, so the code doesn't need to.

This rule can't tell when that is, because only a plan knows. A linter sees the code, not the state.

HashiCorp's advice differs:

- [Import a single resource](https://developer.hashicorp.com/terraform/language/import/single-resource) recommends "keeping them as an historical artifact". This ruleset disagrees: history belongs in version control.
- [Refactoring](https://developer.hashicorp.com/terraform/language/modules/develop/refactoring) calls removing a `moved` block "a breaking change". That part is about safety, not history. A caller that hasn't applied the move yet would plan to destroy the object and create it again. So in a shared module, wait until every root module that calls it has applied the change.
