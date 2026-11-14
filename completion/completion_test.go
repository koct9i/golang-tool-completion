package completion

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestCompletionPreservesConfiguredSources(t *testing.T) {
	for _, shell := range []string{"bash", "fish", "zsh"} {
		for _, source := range []string{"tools", "trending"} {
			t.Run(shell+"/"+source, func(t *testing.T) {
				configHome := t.TempDir()
				t.Setenv("XDG_CONFIG_HOME", configHome)
				if runtime.GOOS == "darwin" {
					t.Setenv("HOME", configHome)
				}
				configDir, err := os.UserConfigDir()
				if err != nil {
					t.Fatal(err)
				}
				configDir = filepath.Join(configDir, "golang-tool-completion")
				if err := os.MkdirAll(configDir, 0o700); err != nil {
					t.Fatal(err)
				}
				configPath := filepath.Join(configDir, source+".txt")
				const content = "example.com/custom\tCustom entry\n"
				if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}

				root := &cli.Command{
					Name:           "go",
					Writer:         io.Discard,
					ErrWriter:      io.Discard,
					Commands:       []*cli.Command{Completion()},
					ExitErrHandler: func(ctx context.Context, c *cli.Command, err error) {},
				}
				args := []string{"completion", "--disable-" + source, ""}
				if err := doCompletion(t.Context(), root, shell, args); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(configPath)
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != content {
					t.Fatalf("completion changed %s: got %q, want %q", configPath, data, content)
				}
			})
		}
	}
}

func TestCompletionInstallCreatesParentDirectories(t *testing.T) {
	dataHome := filepath.Join(t.TempDir(), "xdg-data")
	t.Setenv("XDG_DATA_HOME", dataHome)

	var output bytes.Buffer
	if err := doCompletionScript(&output, "bash", "go", "golang-tool-completion", true); err != nil {
		t.Fatal(err)
	}

	scriptPath := filepath.Join(dataHome, "bash-completion", "completions", "go")
	data, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "completion --complete bash") {
		t.Fatalf("installed script %q does not look like bash completion: %q", scriptPath, data)
	}
	if !strings.Contains(output.String(), scriptPath) {
		t.Fatalf("install output %q does not mention %q", output.String(), scriptPath)
	}
}

func TestCompletionStateDoesNotLeakBetweenRequests(t *testing.T) {
	stopOnFirstArg := 1
	var output bytes.Buffer
	root := &cli.Command{
		Name:   "go",
		Writer: &output,
		Commands: []*cli.Command{
			{
				Name:         "run",
				Flags:        []cli.Flag{&cli.BoolFlag{Name: "v", Usage: "verbose"}},
				StopOnNthArg: &stopOnFirstArg,
				Arguments: []cli.Argument{
					&Argument{
						Name: "package",
						Max:  -1,
						OnComplete: func(ctx context.Context, result map[string]string, prefix string) {
							result[prefix+"/"] = "package"
						},
					},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					LastCommand = c
					return nil
				},
			},
		},
	}

	if err := doCompletion(context.Background(), root, "bash", []string{"run", "example"}); err != nil {
		t.Fatal(err)
	}
	output.Reset()

	if err := doCompletion(context.Background(), root, "bash", []string{"run", "-"}); err != nil {
		t.Fatal(err)
	}

	if got := output.String(); !strings.Contains(got, "-v") {
		t.Fatalf("second completion = %q, want flag completion; parsed args leaked: %#v", got, ParsedArguments)
	}
}
