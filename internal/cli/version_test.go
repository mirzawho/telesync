package cli_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mirza/telesync/internal/cli"
)

func TestVersionPrintsBuildVersionWithoutRuntime(t *testing.T) {
	var stdout, stderr strings.Builder
	app := cli.New(cli.Deps{
		Version:  "0.0.5",
		Revision: "abc1234",
		Stdout:   &stdout,
		Stderr:   &stderr,
	})

	if code := app.Run(context.Background(), []string{"version"}); code != 0 {
		t.Fatalf("exit = %d, want 0; stderr = %q", code, stderr.String())
	}
	if got, want := stdout.String(), "telesync 0.0.5 revision=abc1234\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if got := stderr.String(); got != "" {
		t.Fatalf("stderr = %q, want empty", got)
	}
}

func TestVersionUsesDevelopmentWhenBuildVersionIsEmpty(t *testing.T) {
	var stdout strings.Builder
	app := cli.New(cli.Deps{Stdout: &stdout})

	if code := app.Run(context.Background(), []string{"version"}); code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if got, want := stdout.String(), "telesync development revision=unknown\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestVersionRejectsArguments(t *testing.T) {
	var stderr strings.Builder
	app := cli.New(cli.Deps{Stderr: &stderr})

	if code := app.Run(context.Background(), []string{"version", "--json"}); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if got, want := stderr.String(), "usage: telesync version\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}
