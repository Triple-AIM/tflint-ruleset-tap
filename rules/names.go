package rules

import (
	"fmt"
	"slices"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

var resourceSchema = &hclext.BodySchema{
	Blocks: []hclext.BlockSchema{
		{Type: "resource", LabelNames: []string{"type", "name"}, Body: &hclext.BodySchema{}},
	},
}

// ResourceNameRule stops a resource name from repeating the resource type.
type ResourceNameRule struct{ rule }

func NewResourceNameRule() *ResourceNameRule {
	return &ResourceNameRule{rule{name: "tap_resource_name"}}
}

func (r *ResourceNameRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(resourceSchema, blocksOnly)
	if err != nil {
		return err
	}
	for _, block := range content.Blocks {
		typ, name := block.Labels[0], block.Labels[1]
		if !repeatsType(typ, name) {
			continue
		}
		msg := fmt.Sprintf("Resource name %q repeats its type %s (HashiCorp style guide)", name, typ)
		if err := runner.EmitIssue(r, msg, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

// repeatsType reports whether name contains the resource type, with or
// without its provider prefix, as a whole run of underscore-separated words.
func repeatsType(typ, name string) bool {
	words := strings.Split(name, "_")
	typeWords := strings.Split(typ, "_")
	if len(typeWords) > 1 {
		typeWords = typeWords[1:]
	}
	for i := 0; i+len(typeWords) <= len(words); i++ {
		if slices.Equal(words[i:i+len(typeWords)], typeWords) {
			return true
		}
	}
	return false
}

// ThisNameRule keeps "this" for a resource with no others of its type, and
// "this" rather than "main".
type ThisNameRule struct{ rule }

func NewThisNameRule() *ThisNameRule {
	return &ThisNameRule{rule{name: "tap_this_name"}}
}

func (r *ThisNameRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(resourceSchema, blocksOnly)
	if err != nil {
		return err
	}
	count := map[string]int{}
	for _, block := range content.Blocks {
		count[block.Labels[0]]++
	}
	for _, block := range content.Blocks {
		typ, name := block.Labels[0], block.Labels[1]
		var msg string
		switch {
		case name == "main":
			msg = fmt.Sprintf("Name %s.main \"this\", not \"main\" (Terraform Best Practices)", typ)
		case name == "this" && count[typ] > 1:
			msg = fmt.Sprintf("%s.this has others of its type, so give each a descriptive name (Terraform Best Practices)", typ)
		default:
			continue
		}
		if err := runner.EmitIssue(r, msg, block.DefRange); err != nil {
			return err
		}
	}
	return nil
}

// AlphabeticalOrderRule keeps variables and outputs in alphabetical order within each file.
type AlphabeticalOrderRule struct{ rule }

func NewAlphabeticalOrderRule() *AlphabeticalOrderRule {
	return &AlphabeticalOrderRule{rule{name: "tap_alphabetical_order"}}
}

func (r *AlphabeticalOrderRule) Check(runner tflint.Runner) error {
	content, err := runner.GetModuleContent(&hclext.BodySchema{
		Blocks: []hclext.BlockSchema{
			{Type: "variable", LabelNames: []string{"name"}, Body: &hclext.BodySchema{}},
			{Type: "output", LabelNames: []string{"name"}, Body: &hclext.BodySchema{}},
		},
	}, blocksOnly)
	if err != nil {
		return err
	}
	for typ, blocks := range content.Blocks.ByType() {
		previous := map[string]string{}
		for _, block := range blocks {
			file, name := block.DefRange.Filename, block.Labels[0]
			if prev, ok := previous[file]; ok && name < prev {
				msg := fmt.Sprintf("%s %q should come before %q: keep %ss in alphabetical order (HashiCorp style guide)", typ, name, prev, typ)
				if err := runner.EmitIssue(r, msg, block.DefRange); err != nil {
					return err
				}
			}
			previous[file] = name
		}
	}
	return nil
}
