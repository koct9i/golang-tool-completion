package awesome

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"golang.org/x/mod/module"
)

func TestModules(t *testing.T) {
	testConfigDir(t)

	for line := range strings.Lines(modules) {
		line, _ = strings.CutSuffix(line, "\n")
		mod, _, _ := cutDesc(line)
		if err := module.CheckPath(mod); err != nil {
			t.Errorf("Module %q %v", mod, err)
		}
	}

	current := modules
	t.Cleanup(func() {
		modules = current
	})
	modules += "example.com/mod\tExample module\n"

	for _, tt := range []struct {
		prefix string
		want   []string
		desc   []string
	}{
		{".", nil, nil},
		{"./", nil, nil},
		{"x/sync", []string{"golang.org/x/sync@"}, []string{"module"}},
		{"golang.org/x/syn", []string{"golang.org/x/sync@"}, []string{"module"}},
		{"example.co/", nil, nil},
		{"example.co", []string{"example.com/"}, []string{"Example module"}},
		{"example.com/", []string{"example.com/mod@"}, []string{"Example module"}},
	} {
		t.Run(tt.prefix, func(t *testing.T) {
			result := map[string]string{}
			CompleteModules(result, tt.prefix)
			got := slices.Sorted(maps.Keys(result))
			if !slices.Equal(got, tt.want) {
				t.Fatalf("CompleteModules(%q) = %v, want %v", tt.prefix, got, tt.want)
			}
			for i, mod := range tt.want {
				if desc := result[mod]; !strings.HasPrefix(desc, tt.desc[i]) {
					t.Fatalf("CompleteModules(%q) %v = %v, want %v", tt.prefix, mod, desc, tt.desc[i])
				}
			}
		})
	}
}

func TestToolPackages(t *testing.T) {
	testConfigDir(t)

	current := tools
	t.Cleanup(func() {
		tools = current
	})

	for line := range strings.Lines(tools) {
		line, _ = strings.CutSuffix(line, "\n")
		pkg, _, _ := cutDesc(line)
		if err := module.CheckImportPath(pkg); err != nil {
			t.Errorf("Tool package %q %v", pkg, err)
		}
	}

	for _, tt := range []struct {
		prefix string
		want   []string
		desc   []string
	}{
		{".", nil, nil},
		{"./", nil, nil},
		{"gopls", []string{"golang.org/x/tools/gopls@"}, []string{"Go language server"}},
		{"golang.org/x/tools/g", []string{"golang.org/x/tools/gopls@"}, []string{"Go language server"}},
		{"github.com/golangci/", []string{"github.com/golangci/golangci-lint/v2/cmd/golangci-lint@"}, []string{"Go linter collection"}},
	} {
		t.Run(tt.prefix, func(t *testing.T) {
			result := map[string]string{}
			CompleteTools(result, tt.prefix)
			got := slices.Sorted(maps.Keys(result))
			if !slices.Equal(got, tt.want) {
				t.Fatalf("CompleteTools(%q) = %v, want %v", tt.prefix, got, tt.want)
			}
			for i, pkg := range tt.want {
				if desc := result[pkg]; !strings.HasPrefix(desc, tt.desc[i]) {
					t.Fatalf("CompleteTools(%q) %v = %v, want %v", tt.prefix, pkg, desc, tt.desc[i])
				}
			}
		})
	}
}

func TestConfiguredSources(t *testing.T) {
	for _, tt := range []struct {
		name     string
		contents *string
		add      func([]string, []string) error
		complete func(map[string]string, string)
		disable  func() error
	}{
		{"modules", &modules, AddModules, CompleteModules, DisableModules},
		{"tools", &tools, AddTools, CompleteTools, DisableTools},
	} {
		t.Run(tt.name, func(t *testing.T) {
			config := testConfigDir(t)
			current := *tt.contents
			t.Cleanup(func() {
				*tt.contents = current
			})

			const pkg = "example.com/custom"
			const description = "Custom entry"
			if err := tt.add([]string{pkg}, []string{description}); err != nil {
				t.Fatal(err)
			}

			path := filepath.Join(config, tt.name+".txt")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), pkg+"\t"+description+"\n") {
				t.Fatalf("file %q does not contain added entry: %q", path, string(data))
			}

			*tt.contents = ""
			result := map[string]string{}
			tt.complete(result, "example.com/c")
			if result[pkg+"@"] != description {
				t.Fatalf("completion = %#v, want added entry", result)
			}

			if err := tt.disable(); err != nil {
				t.Fatal(err)
			}
			data, err = os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if len(data) != 0 {
				t.Fatalf("disabled source %q is not empty: %q", path, string(data))
			}
			result = map[string]string{}
			tt.complete(result, "")
			if len(result) != 0 {
				t.Fatalf("disabled source returned completions: %#v", result)
			}
		})
	}
}

func testConfigDir(t *testing.T) string {
	t.Helper()

	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	if runtime.GOOS == "darwin" {
		t.Setenv("HOME", configHome)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(config, 0o700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(config, "golang-tool-completion")
}
