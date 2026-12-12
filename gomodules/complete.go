package gomodules

import (
	"context"
	"go/version"
	"maps"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/koct9i/golang-tool-completion/awesome"
)

const (
	MinSubstringLen = 3
)

var (
	ChangeDirectory string
	ModFile         string
	DocPackage      string
	GoStderr        bool
)

func CompleteModules(ctx context.Context, result map[string]string, prefix string) {
	if strings.HasPrefix(prefix, ".") {
		return
	}
	awesome.CompleteModules(result, prefix)
	NewModCache().CompleteModules(result, prefix)
	fixupLoneResult(result)
}

func CompletePackages(ctx context.Context, result map[string]string, prefix string) {
	if strings.HasPrefix(prefix, ".") {
		return
	}
	awesome.CompleteModules(result, prefix)
	NewModCache().CompletePackages(result, prefix)
	fixupLoneResult(result)
}

func CompleteMainPackages(ctx context.Context, result map[string]string, prefix string) {
	if strings.HasPrefix(prefix, ".") {
		completeLocalMainPackages(ctx, result, prefix)
	} else {
		CompleteToolPackages(ctx, result, prefix)
		NewModCache().CompleteMainPackages(ctx, result, prefix)
	}
	fixupLoneResult(result)
}

func CompleteUsedModules(ctx context.Context, result map[string]string, prefix string) {
	if !strings.HasPrefix(prefix, ".") {
		NewModCache().CompleteUsedModules(ctx, result, prefix)
		fixupLoneResult(result)
	}
}

func CompleteDependencies(ctx context.Context, result map[string]string, prefix string) {
	if !strings.HasPrefix(prefix, ".") {
		completeDependencies(ctx, result, prefix)
	}
}

func completeDependencies(ctx context.Context, result map[string]string, prefix string) {
	if strings.HasPrefix(prefix, ".") {
		return
	}
	output, err := runGo(ctx, "list", "-deps")
	if err != nil {
		return
	}
	for line := range strings.Lines(string(output)) {
		if strings.HasPrefix(line, prefix) {
			result[strings.TrimSpace(line)] = "deps"
		}
	}
}

func CompleteDocPackage(ctx context.Context, result map[string]string, prefix string) {
	parent, tail := path.Split(prefix)
	pkgname, symbol, hasDot := strings.Cut(tail, ".")
	if hasDot && pkgname != "" {
		completePackageSymbols(ctx, result, parent+pkgname, symbol, false)
	}
	if !strings.HasPrefix(prefix, ".") && (!hasDot || parent == "") {
		completeStandardPackages(ctx, result, prefix)
		completeDependencies(ctx, result, prefix)
		if !hasDot && parent == "" {
			completePackageSymbols(ctx, result, ".", tail, true)
		}
		fixupLoneResult(result)
	}
}

func CompleteDocSymbol(ctx context.Context, result map[string]string, prefix string) {
	completePackageSymbols(ctx, result, DocPackage, prefix, true)
}

func completePackageSymbols(ctx context.Context, result map[string]string, pkg string, prefix string, symbol bool) {
	output, err := runGo(ctx, "doc", "-short", pkg)
	if err != nil {
		return
	}
	for line := range strings.Lines(string(output)) {
		if kind, tail, found := strings.Cut(line, " "); found && kind != "" && strings.HasPrefix(tail, prefix) {
			if sep := strings.IndexAny(tail, " ("); sep >= 0 {
				if symbol {
					result[tail[:sep]] = kind
				} else {
					result[pkg+"."+tail[:sep]] = kind
				}
			}
		}
	}
}

func completeStandardPackages(ctx context.Context, result map[string]string, prefix string) {
	if strings.Contains(prefix, ".") {
		return
	}
	output, err := runGo(ctx, "list", "std")
	if err != nil {
		return
	}
	for line := range strings.Lines(string(output)) {
		if strings.HasPrefix(line, prefix) {
			result[strings.TrimSpace(line)] = "std"
		}
	}
}

func CompleteEnv(ctx context.Context, result map[string]string, prefix string) {
	env := map[string]string{}
	output, err := runGo(ctx, "env")
	if err == nil {
		for line := range strings.Lines(string(output)) {
			name, value, _ := strings.Cut(line, "=")
			env[name] = strings.Trim(value, "'\n")
		}
	}
	if value, found := strings.CutPrefix(prefix, "GOTOOLCHAIN="); found {
		completeToolchain(ctx, result, value, env)
		return
	}
	for name, value := range env {
		if strings.HasPrefix(name, prefix) {
			result[name] = value
		} else if strings.HasPrefix(prefix, name+"=") {
			result[prefix] = ""
			result[name+"="+value] = "current"
		}
	}
}

func completeToolchain(ctx context.Context, result map[string]string, prefix string, env map[string]string) {
	values := map[string]string{
		"auto":  "Automatically select and download toolchains.",
		"local": "Use the bundled Go toolchain.",
		"path":  "Select toolchains from PATH without downloading.",
	}
	name, _, hasMode := strings.Cut(prefix, "+")
	if name == "local" || version.IsValid(name) {
		values[name+"+auto"] = "Allow automatic toolchain upgrades."
		values[name+"+path"] = "Allow toolchain upgrades using PATH."
	}
	if !hasMode {
		output, err := runGo(ctx, "list", "-m", "-versions", "-f", `{{.Version}}{{"\n"}}{{range .Versions}}{{.}}{{"\n"}}{{end}}`, "toolchain@latest")
		if err == nil {
			latest, versions, _ := strings.Cut(string(output), "\n")
			for name := range strings.FieldsSeq(versions) {
				if version.IsValid(name) {
					values[name] = "toolchain"
				}
			}
			if version.IsValid(latest) {
				values[latest] = "latest"
			}
		}
	}
	if current := env["GOTOOLCHAIN"]; current != "" {
		if values[current] == "latest" {
			values[current] = "current, latest"
		} else {
			values[current] = "current"
		}
	}
	currentVersion, _, _ := strings.Cut(env["GOTOOLCHAIN"], "+")
	matches := map[string]string{}
	older := map[string]string{}
	for value, usage := range values {
		if strings.HasPrefix(value, prefix) {
			name, _, _ := strings.Cut(value, "+")
			if version.IsValid(name) && version.Compare(name, currentVersion) < 0 {
				older["GOTOOLCHAIN="+value] = usage
			} else {
				matches["GOTOOLCHAIN="+value] = usage
			}
		}
	}
	if len(matches) == 0 {
		matches = older
	}
	maps.Copy(result, matches)
}

func fixupLoneResult(result map[string]string) {
	if len(result) == 1 {
		for pkg, status := range result {
			if strings.HasSuffix(pkg, "/") || strings.HasSuffix(pkg, "@") {
				result[pkg[:len(pkg)-1]] = status
			}
			break
		}
	}
}

func expandPath(arg string) string {
	if p, found := strings.CutPrefix(arg, "~/"); found {
		arg = "${HOME}/" + p
	}
	return os.ExpandEnv(arg)
}

func runGo(ctx context.Context, command string, args ...string) ([]byte, error) {
	//nolint:gosec //command
	cmd := exec.CommandContext(ctx, "go", command)
	if GoStderr {
		cmd.Stderr = os.Stderr
	}
	if ChangeDirectory != "" {
		cmd.Args = append(cmd.Args, "-C", expandPath(ChangeDirectory))
	}
	if ModFile != "" {
		cmd.Args = append(cmd.Args, "-modfile", expandPath(ModFile))
	}
	cmd.Args = append(cmd.Args, args...)
	return cmd.Output()
}
