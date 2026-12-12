package gomodules

import (
	"context"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/mod/module"

	"github.com/koct9i/golang-tool-completion/awesome"
)

func CompleteToolPackages(ctx context.Context, result map[string]string, prefix string) {
	awesome.CompleteTools(result, prefix)
	completeUsedTools(ctx, result, prefix)
}

func CompleteTools(ctx context.Context, result map[string]string, prefix string) {
	if output, err := runGo(ctx, "tool"); err == nil {
		completeToolPackages(result, prefix, string(output))
	}
}

func completeUsedTools(ctx context.Context, result map[string]string, prefix string) {
	if output, err := runGo(ctx, "list", "tool"); err == nil {
		awesome.CompleteKnownPackages(result, prefix, string(output), "tool", false)
	}
}

func completeToolPackages(result map[string]string, prefix, packages string) {
	for line := range strings.Lines(packages) {
		tool := strings.TrimSpace(line)
		if strings.HasPrefix(tool, prefix) {
			//TODO: Add description for builtin tools.
			result[tool] = ""
		}
		if p, _, ok := module.SplitPathVersion(tool); ok {
			name := path.Base(p)
			if strings.HasPrefix(name, prefix) {
				if _, found := result[name]; !found {
					result[name] = tool
				}
			}
		}
	}
}

func completeLocalMainPackages(ctx context.Context, result map[string]string, prefix string) {
	output, err := runGo(ctx, "list", "-f", `{{if eq .Name "main"}}{{.Dir}}{{end}}`, "./...")
	if err != nil || len(output) == 0 {
		return
	}
	dir := "."
	if ChangeDirectory != "" {
		dir = expandPath(ChangeDirectory)
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return
	}
	for line := range strings.Lines(string(output)) {
		pkg := strings.TrimSuffix(line, "\n")
		if pkg == "" || !strings.HasPrefix(pkg, dir) {
			continue
		}
		suggest := "." + filepath.ToSlash(pkg[len(dir):])
		if strings.HasPrefix(suggest, prefix) {
			result[suggest] = filepath.Base(suggest)
		}
	}
}
