# tap_this_name

Name a resource `this` only when the module has no other resource of its type. Use `this`, not `main`.

## Sources

[Terraform Best Practices, "Naming conventions"](https://www.terraform-best-practices.com/naming), "Resource and data source arguments":

> Resource name should be named `this` if there is no more descriptive and general name available, or if the resource module creates a single resource of this type (eg, in AWS VPC module there is a single resource of type `aws_nat_gateway` and multiple resources of type `aws_route_table`, so `aws_nat_gateway` should be named `this` and `aws_route_table` should have more descriptive names - like `private`, `public`, `database`).

[Google Cloud, "General style and structure"](https://docs.cloud.google.com/docs/terraform/best-practices/general-style-structure), "Adopt a naming convention":

> To simplify references to a resource that is the only one of its type (for example, a single load balancer for an entire module), name the resource `main`.

Both guides keep the generic name for a resource with no others of its type. Google calls it `main`. This ruleset uses `this`, as the widely used `terraform-aws-modules` collection does. Having both names is the one outcome to avoid.

## What this rule leaves to you

Whether a resource with no others of its type should be `this` is judgement. Use `this` to avoid making up a name for its own sake. Keep a descriptive name that says something `this` would not.
