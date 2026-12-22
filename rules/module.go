package rules

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

// moduleDir returns the directory of the module being inspected, relative to
// where tflint was started. It is empty when the module has no files.
func moduleDir(runner tflint.Runner) (string, error) {
	files, err := runner.GetFiles()
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	if len(names) == 0 {
		return "", nil
	}
	sort.Strings(names)
	return filepath.Dir(names[0]), nil
}

// isSharedModule reports whether dir is a module meant to be called by other
// modules: one anywhere below a directory named "modules".
func isSharedModule(dir string) bool {
	return slices.Contains(strings.Split(filepath.ToSlash(filepath.Dir(dir)), "/"), "modules")
}

// isStandardModulePath reports whether dir is directly below "modules".
func isStandardModulePath(dir string) bool {
	return filepath.Base(filepath.Dir(dir)) == "modules"
}

// fileExists reports whether name, relative to where tflint was started, is a file.
func fileExists(runner tflint.Runner, name string) (bool, error) {
	if !filepath.IsAbs(name) {
		wd, err := runner.GetOriginalwd()
		if err != nil {
			return false, err
		}
		name = filepath.Join(wd, name)
	}
	info, err := os.Stat(name)
	return err == nil && !info.IsDir(), nil
}
