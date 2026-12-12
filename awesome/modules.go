package awesome

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
)

//go:embed modules.txt
var modules string

func readModules() {
	userModulesPath, err := userModulesPath(false)
	if err != nil {
		return
	}
	//nolint:gosec //read
	userModules, err := os.ReadFile(userModulesPath)
	if err == nil {
		modules = string(userModules)
	}
}

func userModulesPath(mkdir bool) (string, error) {
	return userDataPath("modules.txt", mkdir)
}

func DisableModules() error {
	userModulesPath, err := userModulesPath(true)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(os.Stderr, "Disabling completion for known modules by placing empty file: %v\n", userModulesPath); err != nil {
		return err
	}
	modules = ""
	//nolint:gosec //0o644
	return os.WriteFile(userModulesPath, nil, 0o644)
}

func AddModules(paths, descriptions []string) error {
	userModulesPath, err := userModulesPath(true)
	if err != nil {
		return err
	}
	readModules()
	if len(descriptions) == 0 {
		descriptions = []string{""}
	}
	for i, module := range paths {
		description := descriptions[min(i, len(descriptions)-1)]
		modules += fmt.Sprintf("%s\t%s\n", module, description)
	}
	//nolint:gosec //0o644
	return os.WriteFile(userModulesPath, []byte(modules), 0o644)
}

func CompleteModules(results map[string]string, prefix string) {
	readModules()
	CompleteKnownPackages(results, prefix, modules, "module", strings.Count(prefix, "/") < 2)
}
