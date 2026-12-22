package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/terraform-linters/tflint-plugin-sdk/helper"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

type checker interface {
	Check(tflint.Runner) error
}

type testCase struct {
	name  string
	files map[string]string
	want  []string // "file:line: message"
}

func run(t *testing.T, r checker, cases []testCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := helper.TestRunner(t, tc.files)
			if err := r.Check(runner); err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, issue := range runner.Issues {
				got = append(got, fmt.Sprintf("%s:%d: %s", issue.Range.Filename, issue.Range.Start.Line, issue.Message))
			}
			slices.Sort(got)
			want := slices.Clone(tc.want)
			if want == nil {
				want = []string{}
			}
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

func TestTerraformFile(t *testing.T) {
	run(t, NewTerraformFileRule(), []testCase{
		{
			name:  "in terraform.tf",
			files: map[string]string{"terraform.tf": `terraform { required_version = ">= 1.10" }`},
		},
		{
			name:  "in versions.tf",
			files: map[string]string{"versions.tf": `terraform { required_version = ">= 1.10" }`},
			want:  []string{"versions.tf:1: Put required_version and required_providers in terraform.tf (HashiCorp style guide)"},
		},
		{
			name: "split across two blocks",
			files: map[string]string{"terraform.tf": `
terraform { required_version = ">= 1.10" }
terraform {
  required_providers {
    aws = { source = "hashicorp/aws" }
  }
}`},
			want: []string{"terraform.tf:3: Use a single terraform block for required_version and required_providers (HashiCorp style guide)"},
		},
		{
			name:  "backend-only block elsewhere is not this rule's concern",
			files: map[string]string{"backend.tf": "terraform {\n  backend \"s3\" {}\n}"},
		},
	})
}

func TestBackendFile(t *testing.T) {
	run(t, NewBackendFileRule(), []testCase{
		{
			name:  "in backend.tf",
			files: map[string]string{"backend.tf": "terraform {\n  backend \"s3\" {}\n}"},
		},
		{
			name:  "in terraform.tf",
			files: map[string]string{"terraform.tf": "terraform {\n  backend \"s3\" {}\n}"},
			want:  []string{"terraform.tf:2: Put the backend configuration in backend.tf (HashiCorp style guide)"},
		},
		{
			name:  "shared module is left to tap_module_configuration",
			files: map[string]string{"modules/bucket/main.tf": "terraform {\n  backend \"s3\" {}\n}"},
		},
	})
}

func TestProvidersFile(t *testing.T) {
	run(t, NewProvidersFileRule(), []testCase{
		{
			name:  "in providers.tf",
			files: map[string]string{"providers.tf": `provider "aws" {}`},
		},
		{
			name:  "in main.tf",
			files: map[string]string{"main.tf": `provider "aws" {}`},
			want:  []string{"main.tf:1: Put all provider blocks in providers.tf (HashiCorp style guide)"},
		},
		{
			name:  "shared module is left to tap_module_configuration",
			files: map[string]string{"modules/bucket/main.tf": `provider "aws" {}`},
		},
	})
}

func TestModuleConfiguration(t *testing.T) {
	run(t, NewModuleConfigurationRule(), []testCase{
		{
			name: "shared module",
			files: map[string]string{
				"modules/bucket/providers.tf": `provider "aws" {}`,
				"modules/bucket/backend.tf":   "terraform {\n  backend \"s3\" {}\n}",
			},
			want: []string{
				"modules/bucket/providers.tf:1: A shared module must not contain provider blocks (Terraform documentation)",
				"modules/bucket/backend.tf:2: A shared module must not configure a backend (Google Cloud best practices)",
			},
		},
		{
			name:  "root module",
			files: map[string]string{"providers.tf": `provider "aws" {}`},
		},
	})
}

func TestResourceName(t *testing.T) {
	run(t, NewResourceNameRule(), []testCase{
		{
			name:  "plain noun",
			files: map[string]string{"main.tf": `resource "aws_s3_bucket" "archive" {}`},
		},
		{
			name:  "type without provider",
			files: map[string]string{"main.tf": `resource "aws_kms_key" "archive_kms_key" {}`},
			want:  []string{`main.tf:1: Resource name "archive_kms_key" repeats its type aws_kms_key (HashiCorp style guide)`},
		},
		{
			name:  "full type",
			files: map[string]string{"main.tf": `resource "aws_instance" "web_aws_instance" {}`},
			want:  []string{`main.tf:1: Resource name "web_aws_instance" repeats its type aws_instance (HashiCorp style guide)`},
		},
		{
			name:  "part of the type",
			files: map[string]string{"main.tf": `resource "aws_kms_key" "archive_key" {}`},
		},
	})
}

func TestThisName(t *testing.T) {
	run(t, NewThisNameRule(), []testCase{
		{
			name: "this alone, descriptive names among several",
			files: map[string]string{"main.tf": `
resource "aws_s3_bucket" "this" {}
resource "aws_kms_key" "archive" {}
resource "aws_iam_role" "reader" {}
resource "aws_iam_role" "writer" {}`},
		},
		{
			name: "this among several",
			files: map[string]string{"main.tf": `
resource "aws_iam_role" "this" {}
resource "aws_iam_role" "writer" {}`},
			want: []string{"main.tf:2: aws_iam_role.this has others of its type, so give each a descriptive name (Terraform Best Practices)"},
		},
		{
			name:  "main",
			files: map[string]string{"main.tf": `resource "aws_s3_bucket" "main" {}`},
			want:  []string{`main.tf:1: Name aws_s3_bucket.main "this", not "main" (Terraform Best Practices)`},
		},
	})
}

func TestAlphabeticalOrder(t *testing.T) {
	run(t, NewAlphabeticalOrderRule(), []testCase{
		{
			name: "sorted",
			files: map[string]string{
				"variables.tf": "variable \"a\" {}\nvariable \"b\" {}",
				"outputs.tf":   "output \"x\" { value = 1 }\noutput \"y\" { value = 2 }",
			},
		},
		{
			name: "unsorted",
			files: map[string]string{
				"variables.tf": "variable \"b\" {}\nvariable \"a\" {}\nvariable \"c\" {}",
				"outputs.tf":   "output \"y\" { value = 1 }\noutput \"x\" { value = 2 }",
			},
			want: []string{
				`variables.tf:2: variable "a" should come before "b": keep variables in alphabetical order (HashiCorp style guide)`,
				`outputs.tf:2: output "x" should come before "y": keep outputs in alphabetical order (HashiCorp style guide)`,
			},
		},
		{
			name: "order is per file",
			files: map[string]string{
				"a.tf": `variable "z" {}`,
				"b.tf": `variable "a" {}`,
			},
		},
	})
}

func TestLocalModule(t *testing.T) {
	run(t, NewLocalModuleRule(), []testCase{
		{
			name: "under modules",
			files: map[string]string{"main.tf": `
module "a" { source = "./modules/bucket" }
module "b" { source = "../modules/bucket" }
module "c" { source = "terraform-aws-modules/vpc/aws" }`},
		},
		{
			name: "sibling call between shared modules",
			files: map[string]string{
				"modules/bucket/main.tf": `module "key" { source = "../kms_key" }`,
			},
		},
		{
			name: "elsewhere",
			files: map[string]string{"main.tf": `
module "a" { source = "./aws" }
module "b" { source = "./modules/aws/s3_bucket" }`},
			want: []string{
				"main.tf:2: Put local modules at modules/<name> (HashiCorp style guide)",
				"main.tf:3: Put local modules at modules/<name> (HashiCorp style guide)",
			},
		},
	})
}

func TestModuleReadme(t *testing.T) {
	dir := t.TempDir()
	with := filepath.Join(dir, "modules", "with")
	without := filepath.Join(dir, "modules", "without")
	for _, d := range []string{with, without} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(with, "README.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, NewModuleReadmeRule(), []testCase{
		{
			name:  "has README.md",
			files: map[string]string{filepath.Join(with, "main.tf"): ""},
		},
		{
			name:  "no README.md",
			files: map[string]string{filepath.Join(without, "main.tf"): ""},
			want:  []string{filepath.Join(without, "README.md") + ":0: A shared module needs a README.md (Terraform documentation)"},
		},
		{
			name:  "root module",
			files: map[string]string{filepath.Join(dir, "main.tf"): ""},
		},
	})
}

func TestModuleName(t *testing.T) {
	run(t, NewModuleNameRule(), []testCase{
		{
			name: "purpose and module",
			files: map[string]string{"main.tf": `
module "archive_s3_bucket" { source = "./modules/s3_bucket" }
module "account" { source = "../modules/account" }
module "roles_terraform_roles" { source = "./modules/terraform-roles" }
module "vpc" { source = "terraform-aws-modules/vpc/aws" }
module "ci_iam_role" { source = "terraform-aws-modules/iam/aws//modules/iam-role" }
module "anything" { source = "git::https://example.com/x.git" }`},
		},
		{
			name: "module first or missing",
			files: map[string]string{"main.tf": `
module "archive_key" { source = "./modules/kms_key" }
module "terraform_roles_mgmt" { source = "./modules/terraform-roles" }
module "network" { source = "terraform-aws-modules/vpc/aws" }`},
			want: []string{
				`main.tf:2: Name this module "kms_key" or <purpose>_kms_key: a module reference carries no type, so its name must say which module it calls`,
				`main.tf:3: Name this module "terraform_roles" or <purpose>_terraform_roles: a module reference carries no type, so its name must say which module it calls`,
				`main.tf:4: Name this module "vpc" or <purpose>_vpc: a module reference carries no type, so its name must say which module it calls`,
			},
		},
	})
}

func TestRefactoringFile(t *testing.T) {
	run(t, NewRefactoringFileRule(), []testCase{
		{
			name: "in refactoring.tf",
			files: map[string]string{"refactoring.tf": `
moved {
  from = aws_s3_bucket.a
  to   = aws_s3_bucket.b
}`},
		},
		{
			name: "elsewhere",
			files: map[string]string{"main.tf": `
moved {
  from = aws_s3_bucket.a
  to   = aws_s3_bucket.b
}
import {
  to = aws_s3_bucket.b
  id = "b"
}
removed {
  from = aws_s3_bucket.c
}`},
			want: []string{
				"main.tf:2: Put moved blocks in refactoring.tf, so every change to state addresses is in one file",
				"main.tf:6: Put import blocks in refactoring.tf, so every change to state addresses is in one file",
				"main.tf:10: Put removed blocks in refactoring.tf, so every change to state addresses is in one file",
			},
		},
	})
}

func TestThisNameCountsBlocksNotInstances(t *testing.T) {
	run(t, NewThisNameRule(), []testCase{
		{
			name: "for_each and count = 0",
			files: map[string]string{"main.tf": `
resource "aws_s3_bucket" "this" {
  for_each = toset(["a", "b"])
}
resource "aws_kms_key" "this" {
  count = 0
}
resource "aws_kms_key" "other" {}`},
			want: []string{"main.tf:5: aws_kms_key.this has others of its type, so give each a descriptive name (Terraform Best Practices)"},
		},
	})
}
