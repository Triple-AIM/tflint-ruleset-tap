package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

var terraformBlockSchema = &hclext.BodySchema{
	Blocks: []hclext.BlockSchema{
		{
			Type: "terraform",
			Body: &hclext.BodySchema{
				Attributes: []hclext.AttributeSchema{{Name: "required_version"}},
				Blocks: []hclext.BlockSchema{
					{Type: "required_providers"},
					{Type: "backend", LabelNames: []string{"type"}},
				},
			},
		},
	},
}

var providerBlockSchema = &hclext.BodySchema{
	Blocks: []hclext.BlockSchema{
		{Type: "provider", LabelNames: []string{"name"}, Body: &hclext.BodySchema{}},
	},
}

// TerraformFileRule keeps version constraints in one terraform block in terraform.tf.
type TerraformFileRule struct{ rule }

func NewTerraformFileRule() *TerraformFileRule {
	return &TerraformFileRule{rule{name: "tap_terraform_file"}}
}

func (r *TerraformFileRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(terraformBlockSchema, blocksOnly)
	if err != nil {
		return err
	}
	seen := false
	for _, block := range content.Blocks {
		_, hasVersion := block.Body.Attributes["required_version"]
		hasProviders := len(block.Body.Blocks.OfType("required_providers")) > 0
		if !hasVersion && !hasProviders {
			continue
		}
		file := block.DefRange.Filename
		if isJSON(file) {
			continue
		}
		var msg string
		switch {
		case !hasBase(file, "terraform.tf"):
			msg = "Put required_version and required_providers in terraform.tf (HashiCorp style guide)"
		case seen:
			msg = "Use a single terraform block for required_version and required_providers (HashiCorp style guide)"
		}
		seen = true
		if msg == "" {
			continue
		}
		if err := runner.EmitIssue(r, msg, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

// BackendFileRule keeps a root module's backend configuration in backend.tf.
type BackendFileRule struct{ rule }

func NewBackendFileRule() *BackendFileRule {
	return &BackendFileRule{rule{name: "tap_backend_file"}}
}

func (r *BackendFileRule) Check(runner tflint.Runner) error {
	dir, err := moduleDir(runner)
	if err != nil || isSharedModule(dir) {
		return err
	}
	content, err := runner.GetModuleContent(terraformBlockSchema, blocksOnly)
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		for _, backend := range block.Body.Blocks.OfType("backend") {
			file := backend.DefRange.Filename
			if isJSON(file) || hasBase(file, "backend.tf") {
				continue
			}
			if err := runner.EmitIssue(r, "Put the backend configuration in backend.tf (HashiCorp style guide)", backend.DefRange); err != nil {
				return err
			}
		}
	}
	return nil
}

// ProvidersFileRule keeps a root module's provider blocks in providers.tf.
type ProvidersFileRule struct{ rule }

func NewProvidersFileRule() *ProvidersFileRule {
	return &ProvidersFileRule{rule{name: "tap_providers_file"}}
}

func (r *ProvidersFileRule) Check(runner tflint.Runner) error {
	dir, err := moduleDir(runner)
	if err != nil || isSharedModule(dir) {
		return err
	}
	content, err := runner.GetModuleContent(providerBlockSchema, blocksOnly)
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		file := block.DefRange.Filename
		if isJSON(file) || hasBase(file, "providers.tf") {
			continue
		}
		if err := runner.EmitIssue(r, "Put all provider blocks in providers.tf (HashiCorp style guide)", block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

// ModuleConfigurationRule stops a shared module from configuring providers or a backend.
type ModuleConfigurationRule struct{ rule }

func NewModuleConfigurationRule() *ModuleConfigurationRule {
	return &ModuleConfigurationRule{rule{name: "tap_module_configuration"}}
}

func (r *ModuleConfigurationRule) Check(runner tflint.Runner) error {
	dir, err := moduleDir(runner)
	if err != nil || !isSharedModule(dir) {
		return err
	}
	providers, err := runner.GetModuleContent(providerBlockSchema, blocksOnly)
	if err != nil {
		return err
	}
	for _, block := range providers.Blocks {
		if err := runner.EmitIssue(r, "A shared module must not contain provider blocks (Terraform documentation)", block.DefRange); err != nil {
			return err
		}
	}
	terraform, err := runner.GetModuleContent(terraformBlockSchema, blocksOnly)
	if err != nil {
		return err
	}
	for _, block := range terraform.Blocks {
		for _, backend := range block.Body.Blocks.OfType("backend") {
			if err := runner.EmitIssue(r, "A shared module must not configure a backend (Google Cloud best practices)", backend.DefRange); err != nil {
				return err
			}
		}
	}
	return nil
}

// RefactoringFileRule keeps moved, import and removed blocks in refactoring.tf.
type RefactoringFileRule struct{ rule }

func NewRefactoringFileRule() *RefactoringFileRule {
	return &RefactoringFileRule{rule{name: "tap_refactoring_file"}}
}

func (r *RefactoringFileRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{Type: "moved", Body: &hclext.BodySchema{}},
			{Type: "import", Body: &hclext.BodySchema{}},
			{Type: "removed", Body: &hclext.BodySchema{}},
		},
	}, blocksOnly)
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		file := block.DefRange.Filename
		if isJSON(file) || hasBase(file, "refactoring.tf") {
			continue
		}
		msg := fmt.Sprintf("Put %s blocks in refactoring.tf, so every change to state addresses is in one file", block.Type)
		if err := runner.EmitIssue(r, msg, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}
