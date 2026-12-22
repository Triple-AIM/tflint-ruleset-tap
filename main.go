package main

import (
	"github.com/Triple-AIM/tflint-ruleset-tap/rules"
	"github.com/terraform-linters/tflint-plugin-sdk/plugin"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		RuleSet: &tflint.BuiltinRuleSet{
			Name:    "tap",
			Version: "0.1.0",
			Rules: []tflint.Rule{
				rules.NewAlphabeticalOrderRule(),
				rules.NewBackendFileRule(),
				rules.NewLocalModuleRule(),
				rules.NewModuleConfigurationRule(),
				rules.NewModuleNameRule(),
				rules.NewModuleReadmeRule(),
				rules.NewProvidersFileRule(),
				rules.NewRefactoringFileRule(),
				rules.NewResourceNameRule(),
				rules.NewThisNameRule(),
				rules.NewTerraformFileRule(),
			},
		},
	})
}
