package cli

import (
	"bytes"
	"context"
	"flag"
	"reflect"
	"strings"
	"testing"

	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/reporter"
)

func TestExecuteVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := App{
		Name:    "goperf",
		Version: "0.1.0",
		Run: func(context.Context, CommonFlags, []string) int {
			t.Fatal("Run should not be called for version subcommand")
			return ExitError
		},
	}

	code := app.Execute(context.Background(), []string{"version"}, &stdout, &stderr)
	if code != ExitOK {
		t.Fatalf("code = %d, want %d (stderr: %s)", code, ExitOK, stderr.String())
	}
	if !strings.Contains(stdout.String(), "goperf") || !strings.Contains(stdout.String(), "0.1.0") {
		t.Fatalf("unexpected version output: %q", stdout.String())
	}
}

func TestExecuteSkill(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := App{
		Name:     "goperf",
		Version:  "0.1.0",
		SkillDoc: "# goperf skill\nRun goperf --format json ./...\n",
		Run: func(context.Context, CommonFlags, []string) int {
			t.Fatal("Run should not be called for skill subcommand")
			return ExitError
		},
	}

	code := app.Execute(context.Background(), []string{"skill"}, &stdout, &stderr)
	if code != ExitOK {
		t.Fatalf("code = %d, want %d (stderr: %s)", code, ExitOK, stderr.String())
	}
	if stdout.String() != app.SkillDoc {
		t.Fatalf("stdout = %q, want %q", stdout.String(), app.SkillDoc)
	}
}

func TestExecuteHelp(t *testing.T) {
	for _, flagName := range []string{"-h", "--help"} {
		t.Run(flagName, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			app := App{
				Name:    "goperf",
				Version: "0.1.0",
				Summary: "Analyze Go code for performance issues",
			}

			code := app.Execute(context.Background(), []string{flagName}, &stdout, &stderr)
			if code != ExitOK {
				t.Fatalf("code = %d, want %d", code, ExitOK)
			}
			out := stdout.String()
			for _, want := range []string{"version", "skill", "--config", "--format", "--fail-on"} {
				if !strings.Contains(out, want) {
					t.Errorf("help missing %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestExecuteInvalidCommonFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "invalid format", args: []string{"--format", "xml"}},
		{name: "invalid fail-on", args: []string{"--fail-on", "fatal"}},
		{name: "unknown flag", args: []string{"--no-such-flag"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			app := App{
				Name:    "goperf",
				Version: "0.1.0",
				Run: func(context.Context, CommonFlags, []string) int {
					t.Fatal("Run should not be called on invalid flags")
					return ExitOK
				},
			}

			code := app.Execute(context.Background(), tc.args, &stdout, &stderr)
			if code != ExitError {
				t.Fatalf("code = %d, want %d", code, ExitError)
			}
			if stderr.Len() == 0 {
				t.Fatal("expected error message on stderr")
			}
		})
	}
}

func TestExecutePassesToolFlagsAndPositionalArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	var escapeFlag bool
	var gotCommon CommonFlags
	var gotArgs []string

	app := App{
		Name:    "goperf",
		Version: "0.1.0",
		RegisterFlags: func(fs *flag.FlagSet) {
			fs.BoolVar(&escapeFlag, "escape", false, "enable compiler escape analysis")
		},
		Run: func(_ context.Context, common CommonFlags, args []string) int {
			gotCommon = common
			gotArgs = args
			return ExitFindings
		},
	}

	code := app.Execute(context.Background(), []string{
		"--config", "custom.yml",
		"--format", "json",
		"--fail-on", "error",
		"--escape",
		"./internal/...",
		"./cmd/...",
	}, &stdout, &stderr)

	if code != ExitFindings {
		t.Fatalf("code = %d, want %d (stderr: %s)", code, ExitFindings, stderr.String())
	}
	if !escapeFlag {
		t.Fatal("expected --escape flag to be true")
	}
	if gotCommon.ConfigPath != "custom.yml" ||
		gotCommon.Format != reporter.FormatJSON ||
		gotCommon.FailOn != diagnostic.SeverityError ||
		!gotCommon.FailOnSet {
		t.Fatalf("unexpected common flags: %+v", gotCommon)
	}
	if !reflect.DeepEqual(gotArgs, []string{"./internal/...", "./cmd/..."}) {
		t.Fatalf("gotArgs = %v, want [./internal/... ./cmd/...]", gotArgs)
	}
}
