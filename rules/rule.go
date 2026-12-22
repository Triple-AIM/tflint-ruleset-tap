package rules

import (
	"path/filepath"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

const docsURL = "https://github.com/Triple-AIM/tflint-ruleset-tap/blob/main/docs/rules/"

// rule holds what every rule in this ruleset shares: on by default, a
// warning, and a page in docs/rules named after the rule.
type rule struct {
	tflint.DefaultRule
	name string
}

func (r *rule) Name() string              { return r.name }
func (r *rule) Enabled() bool             { return true }
func (r *rule) Severity() tflint.Severity { return tflint.WARNING }
func (r *rule) Link() string              { return docsURL + r.name + ".md" }

// isJSON reports whether filename is Terraform JSON. File-name conventions
// don't apply to it, since JSON configuration is usually generated.
func isJSON(filename string) bool {
	return strings.HasSuffix(filename, ".json")
}

func hasBase(filename, base string) bool {
	return filepath.Base(filename) == base
}

// blocksOnly asks for blocks as written, without expanding count or for_each
// into instances. Naming and layout are properties of blocks.
var blocksOnly = &tflint.GetModuleContentOption{ExpandMode: tflint.ExpandModeNone}
