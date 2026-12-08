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
)

func TestGetGoVersionCompletion(t *testing.T) {
	binDir := t.TempDir()
	const goScript = `#!/bin/sh
[ "$#" = 7 ] && [ "$1" = list ] && [ "$2" = -m ] &&
  [ "$3" = -mod=readonly ] && [ "$4" = -versions ] && [ "$5" = -f ] || exit 1
case "$7" in
go) printf '%s\n' 1.26.0 1.26.1 1.27rc1 ;;
toolchain) printf '%s\n' go1.26.0 go1.26.1 go1.27rc1 ;;
*) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(binDir, "go"), []byte(goScript), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	t.Setenv("GOMODCACHE", t.TempDir())

	for _, shell := range []string{"bash", "fish", "zsh"} {
		for _, flag := range []string{"", "-u", "-u=patch"} {
			for _, tt := range []struct {
				prefix string
				want   []string
			}{
				{"go@", []string{"go@1.26.0", "go@1.26.1", "go@1.27rc1", "go@latest", "go@patch"}},
				{"go@1.26.", []string{"go@1.26.0", "go@1.26.1"}},
				{"go@1.27r", []string{"go@1.27rc1"}},
				{"go@l", []string{"go@latest"}},
				{"go@p", []string{"go@patch"}},
				{"go@v", nil},
				{"toolchain@", []string{"toolchain@go1.26.0", "toolchain@go1.26.1", "toolchain@go1.27rc1", "toolchain@latest", "toolchain@patch"}},
				{"toolchain@go1.26.", []string{"toolchain@go1.26.0", "toolchain@go1.26.1"}},
				{"toolchain@go1.27r", []string{"toolchain@go1.27rc1"}},
				{"toolchain@l", []string{"toolchain@latest"}},
				{"toolchain@p", []string{"toolchain@patch"}},
				{"toolchain@1", nil},
			} {
				t.Run(shell+"/"+flag+"/"+tt.prefix, func(t *testing.T) {
					var output bytes.Buffer
					root := &cli.Command{
						Name:           "go",
						Writer:         &output,
						HideHelp:       true,
						Commands:       []*cli.Command{Get(), completion.Completion()},
						ExitErrHandler: func(ctx context.Context, c *cli.Command, err error) {},
					}
					args := []string{"go", "completion", "--complete", shell, "--", "get"}
					if flag != "" {
						args = append(args, flag)
					}
					err := root.Run(t.Context(), append(args, tt.prefix))
					if exit, ok := errors.AsType[cli.ExitCoder](err); !ok || exit.ExitCode() != 0 {
						t.Fatalf("completion failed: %v", err)
					}
					var got []string
					for line := range strings.Lines(output.String()) {
						word, _, _ := strings.Cut(strings.TrimSpace(line), ":")
						got = append(got, strings.Fields(word)[0])
					}
					if !slices.Equal(got, tt.want) {
						t.Fatalf("completion = %v, want %v", got, tt.want)
					}
				})
			}
		}
	}
}
