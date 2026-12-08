package gotool

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"

	"github.com/koct9i/golang-tool-completion/completion"
	"github.com/koct9i/golang-tool-completion/gomodules"
)

func TestEnvToolchainCompletion(t *testing.T) {
	binDir := t.TempDir()
	const goScript = `#!/bin/sh
case "$1" in
env)
  printf "GOTOOLCHAIN='%s'\nGOVERSION='%s'\nGOPROXY='https://proxy.golang.org,direct'\n" "$TEST_GOTOOLCHAIN" "$TEST_GOVERSION"
  ;;
list)
  [ "$2" = '-m' ] && [ "$3" = '-versions' ] && [ "$6" = 'toolchain@latest' ] || exit 1
  [ "$TEST_TOOLCHAIN_VERSIONS_FAIL" != '1' ] || exit 1
  printf '%s\n' go1.27.0 go1.9.2rc2 go1.25.9 go1.26.0 go1.26.1 go1.27.0 go1.27rc1
  ;;
*) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(binDir, "go"), []byte(goScript), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	t.Setenv("TEST_GOTOOLCHAIN", "auto")
	t.Setenv("TEST_GOVERSION", "go1.26.1")
	t.Setenv("TEST_TOOLCHAIN_VERSIONS_FAIL", "0")

	for _, shell := range []string{"bash", "fish", "zsh"} {
		for _, tt := range []struct {
			prefix string
			want   []string
		}{
			{"GOTOOL", []string{"GOTOOLCHAIN"}},
			{"GOTOOLCHAIN=", []string{"GOTOOLCHAIN=auto", "GOTOOLCHAIN=go1.25.9", "GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1", "GOTOOLCHAIN=local", "GOTOOLCHAIN=path"}},
			{"GOTOOLCHAIN=a", []string{"GOTOOLCHAIN=auto"}},
			{"GOTOOLCHAIN=l", []string{"GOTOOLCHAIN=local"}},
			{"GOTOOLCHAIN=p", []string{"GOTOOLCHAIN=path"}},
			{"GOTOOLCHAIN=g", []string{"GOTOOLCHAIN=go1.25.9", "GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
			{"GOTOOLCHAIN=go", []string{"GOTOOLCHAIN=go1.25.9", "GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
			{"GOTOOLCHAIN=go1.", []string{"GOTOOLCHAIN=go1.25.9", "GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
			{"GOTOOLCHAIN=go1.9.", nil},
			{"GOTOOLCHAIN=go1.26.", []string{"GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1"}},
			{"GOTOOLCHAIN=go1.25.", []string{"GOTOOLCHAIN=go1.25.9"}},
			{"GOTOOLCHAIN=go1.25.9+", []string{"GOTOOLCHAIN=go1.25.9+auto", "GOTOOLCHAIN=go1.25.9+path"}},
			{"GOTOOLCHAIN=go1.26.1+", []string{"GOTOOLCHAIN=go1.26.1+auto", "GOTOOLCHAIN=go1.26.1+path"}},
			{"GOTOOLCHAIN=go1.26.1+a", []string{"GOTOOLCHAIN=go1.26.1+auto"}},
			{"GOTOOLCHAIN=go1.27rc1+p", []string{"GOTOOLCHAIN=go1.27rc1+path"}},
			{"GOTOOLCHAIN=local+", []string{"GOTOOLCHAIN=local+auto", "GOTOOLCHAIN=local+path"}},
			{"GOTOOLCHAIN=invalid", nil},
			{"GOTOOLCHAIN=auto+", nil},
			{"GOPROXY=", []string{"GOPROXY=", "GOPROXY=https://proxy.golang.org,direct"}},
		} {
			t.Run(shell+"/"+tt.prefix, func(t *testing.T) {
				got := envCompletions(t, shell, tt.prefix)
				if !slices.Equal(got, tt.want) {
					t.Fatalf("completion = %v, want %v", got, tt.want)
				}
			})
		}
	}

	for _, tt := range []struct {
		args []string
		want []string
	}{
		{[]string{"GOTOOLCHAIN", "="}, []string{"auto", "go1.25.9", "go1.26.0", "go1.26.1", "go1.27.0", "go1.27rc1", "local", "path"}},
		{[]string{"GOTOOLCHAIN", "=", ""}, []string{"auto", "go1.25.9", "go1.26.0", "go1.26.1", "go1.27.0", "go1.27rc1", "local", "path"}},
		{[]string{"GOTOOLCHAIN", "=", "a"}, []string{"auto"}},
		{[]string{"GOTOOLCHAIN", "=", "go1.26."}, []string{"go1.26.0", "go1.26.1"}},
		{[]string{"GOTOOLCHAIN", "=", "go1.25."}, []string{"go1.25.9"}},
		{[]string{"GOTOOLCHAIN", "=", "go1.26.1+"}, []string{"go1.26.1+auto", "go1.26.1+path"}},
		{[]string{"GOPROXY", "=", "direct", "GOTOOLCHAIN", "=", "p"}, []string{"path"}},
		{[]string{"GOTOOLCHAIN", "=", "auto", ""}, []string{"GOPROXY", "GOTOOLCHAIN", "GOVERSION"}},
	} {
		t.Run("bash-split/"+strings.Join(tt.args, "/"), func(t *testing.T) {
			if got := envCompletions(t, "bash", tt.args...); !slices.Equal(got, tt.want) {
				t.Fatalf("completion = %v, want %v", got, tt.want)
			}
		})
	}

	for _, tt := range []struct {
		name      string
		goversion string
		toolchain string
		prefix    string
		want      []string
	}{
		{"prerelease", "go1.28.0", "go1.27rc1", "go1.27", []string{"GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
		{"release", "go1.26.0", "go1.27.0", "go1.27", []string{"GOTOOLCHAIN=go1.27.0"}},
		{"all-older", "go1.26.1", "go1.28.0", "go1.26.", []string{"GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1"}},
		{"configured-version", "go1.27.0", "go1.26.1", "go", []string{"GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
		{"configured-auto-suffix", "go1.27.0", "go1.26.1+auto", "go", []string{"GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.26.1+auto", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
		{"configured-path-suffix", "go1.27.0", "go1.26.1+path", "go", []string{"GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.26.1+path", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
		{"older-setting-fallback", "go1.27.0", "go1.26.1+auto", "go1.25.", []string{"GOTOOLCHAIN=go1.25.9"}},
		{"older-setting-visible", "go1.27.0", "go1.25.9+auto", "go", []string{"GOTOOLCHAIN=go1.25.9", "GOTOOLCHAIN=go1.25.9+auto", "GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1", "GOTOOLCHAIN=go1.27.0", "GOTOOLCHAIN=go1.27rc1"}},
		{"local-mode", "go1.27.0", "local", "go1.26.", []string{"GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1"}},
		{"path-mode", "go1.27.0", "path", "go1.26.", []string{"GOTOOLCHAIN=go1.26.0", "GOTOOLCHAIN=go1.26.1"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_GOVERSION", tt.goversion)
			t.Setenv("TEST_GOTOOLCHAIN", tt.toolchain)
			if got := envCompletions(t, "fish", "GOTOOLCHAIN="+tt.prefix); !slices.Equal(got, tt.want) {
				t.Fatalf("completion = %v, want %v", got, tt.want)
			}
		})
	}

	for _, prefix := range []string{"g", "go", "go1."} {
		t.Run("single-version/"+prefix, func(t *testing.T) {
			t.Setenv("TEST_GOVERSION", "go1.27.0")
			t.Setenv("TEST_GOTOOLCHAIN", "go1.27.0")
			want := []string{"go1.27.0"}
			if got := envCompletions(t, "bash", "GOTOOLCHAIN", "=", prefix); !slices.Equal(got, want) {
				t.Fatalf("completion = %v, want %v", got, want)
			}
		})
	}

	for _, tt := range []struct {
		name      string
		toolchain string
		prefix    string
		version   string
		want      string
	}{
		{"latest", "auto", "go", "go1.27.0", "latest"},
		{"current-and-latest", "go1.27.0", "go", "go1.27.0", "current, latest"},
		{"older-current", "go1.26.1", "go", "go1.26.1", "current"},
		{"older-fallback", "auto", "go1.26.", "go1.26.1", "toolchain"},
		{"prerelease", "auto", "go", "go1.27rc1", "toolchain"},
	} {
		t.Run("description/"+tt.name, func(t *testing.T) {
			t.Setenv("TEST_GOTOOLCHAIN", tt.toolchain)
			result := map[string]string{}
			gomodules.CompleteEnv(t.Context(), result, "GOTOOLCHAIN="+tt.prefix)
			if got := result["GOTOOLCHAIN="+tt.version]; got != tt.want {
				t.Fatalf("description = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("current-toolchain-without-version-list", func(t *testing.T) {
		t.Setenv("TEST_GOTOOLCHAIN", "go1.26.1+auto")
		t.Setenv("TEST_TOOLCHAIN_VERSIONS_FAIL", "1")
		want := []string{"GOTOOLCHAIN=go1.26.1+auto"}
		if got := envCompletions(t, "fish", "GOTOOLCHAIN=go1.26."); !slices.Equal(got, want) {
			t.Fatalf("completion = %v, want %v", got, want)
		}
	})
}

func envCompletions(t *testing.T, shell string, args ...string) []string {
	t.Helper()
	var output bytes.Buffer
	root := &cli.Command{
		Name:           "go",
		Writer:         &output,
		HideHelp:       true,
		Commands:       []*cli.Command{Env(), Test(), completion.Completion()},
		ExitErrHandler: func(ctx context.Context, c *cli.Command, err error) {},
	}
	err := root.Run(t.Context(), append([]string{"go", "completion", "--complete", shell, "--", "env", "-w"}, args...))
	if exit, ok := errors.AsType[cli.ExitCoder](err); !ok || exit.ExitCode() != 0 {
		t.Fatalf("completion failed: %v", err)
	}
	var result []string
	for line := range strings.Lines(output.String()) {
		separator := strings.IndexAny(line, " \t")
		if shell == "zsh" {
			separator = strings.LastIndex(line, ":")
		}
		if separator >= 0 {
			line = line[:separator]
		}
		result = append(result, strings.TrimSpace(line))
	}
	return result
}
