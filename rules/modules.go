package rules

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

type moduleCall struct {
	name   string
	source string
	block  *hclext.Block
	expr   hcl.Expression
}

// moduleCalls returns the module blocks whose source is a literal string.
func moduleCalls(runner tflint.Runner) ([]moduleCall, error) {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{
				Type:       "module",
				LabelNames: []string{"name"},
				Body:       &hclext.BodySchema{Attributes: []hclext.AttributeSchema{{Name: "source"}}},
			},
		},
	}, blocksOnly)
	if err != nil {
		return nil, err
	}
	var calls []moduleCall
	for _, block := range content.Blocks {
		attr, ok := block.Body.Attributes["source"]
		if !ok {
			continue
		}
		value, diags := attr.Expr.Value(nil)
		if diags.HasErrors() || value.IsNull() || value.Type() != cty.String {
			continue
		}
		calls = append(calls, moduleCall{block.Labels[0], value.AsString(), block, attr.Expr})
	}
	return calls, nil
}

func isLocalSource(source string) bool {
	return strings.HasPrefix(source, "./") || strings.HasPrefix(source, "../")
}

// registryName returns the module name in a Terraform Registry source, <namespace>/<name>/<provider>,
// with an optional //<subdirectory>.
func registryName(source string) (string, bool) {
	address, subdir, _ := strings.Cut(source, "//")
	parts := strings.Split(address, "/")
	if strings.Contains(address, ":") || len(parts) != 3 || slices.Contains(parts, "") {
		return "", false
	}
	if subdir != "" {
		return path.Base(subdir), true
	}
	return parts[1], true
}

// LocalModuleRule keeps local modules at modules/<name>.
type LocalModuleRule struct{ rule }

func NewLocalModuleRule() *LocalModuleRule {
	return &LocalModuleRule{rule{name: "tap_local_module"}}
}

func (r *LocalModuleRule) Check(runner tflint.Runner) error {
	calls, err := moduleCalls(runner)
	if err != nil {
		return err
	}
	for _, call := range calls {
		if !isLocalSource(call.source) {
			continue
		}
		target := filepath.Join(filepath.Dir(call.block.DefRange.Filename), call.source)
		if isStandardModulePath(target) {
			continue
		}
		if err := runner.EmitIssue(r, "Put local modules at modules/<name> (HashiCorp style guide)", call.expr.Range()); err != nil {
			return err
		}
	}
	return nil
}

// ModuleNameRule makes a module block's name end with the name of the module it calls.
type ModuleNameRule struct{ rule }

func NewModuleNameRule() *ModuleNameRule {
	return &ModuleNameRule{rule{name: "tap_module_name"}}
}

func (r *ModuleNameRule) Check(runner tflint.Runner) error {
	calls, err := moduleCalls(runner)
	if err != nil {
		return err
	}
	for _, call := range calls {
		var called string
		if isLocalSource(call.source) {
			called = filepath.Base(filepath.Join(filepath.Dir(call.block.DefRange.Filename), call.source))
		} else if name, ok := registryName(call.source); ok {
			called = name
		} else {
			continue
		}
		called = strings.ReplaceAll(called, "-", "_")
		if call.name == called || strings.HasSuffix(call.name, "_"+called) {
			continue
		}
		msg := fmt.Sprintf("Name this module %q or <purpose>_%s: a module reference carries no type, so its name must say which module it calls", called, called)
		if err := runner.EmitIssue(r, msg, call.block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

// ModuleReadmeRule requires a README.md in each shared module.
type ModuleReadmeRule struct{ rule }

func NewModuleReadmeRule() *ModuleReadmeRule {
	return &ModuleReadmeRule{rule{name: "tap_module_readme"}}
}

func (r *ModuleReadmeRule) Check(runner tflint.Runner) error {
	dir, err := moduleDir(runner)
	if err != nil || !isSharedModule(dir) {
		return err
	}
	readme := filepath.Join(dir, "README.md")
	if ok, err := fileExists(runner, readme); err != nil || ok {
		return err
	}
	return runner.EmitIssue(r, "A shared module needs a README.md (Terraform documentation)", hcl.Range{Filename: readme})
}
