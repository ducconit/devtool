package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"

	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/reporter"
)

const (
	ExitOK       = 0
	ExitFindings = 1
	ExitError    = 2
)

// CommonFlags holds standard flags shared across all devtool CLI binaries.
type CommonFlags struct {
	ConfigPath string
	Format     reporter.Format
	FailOn     diagnostic.Severity
	FailOnSet  bool
}

// App defines a lightweight CLI application backed by stdlib flag.FlagSet.
type App struct {
	Name          string
	Version       string
	Summary       string
	SkillDoc      string
	RegisterFlags func(fs *flag.FlagSet)
	Run           func(ctx context.Context, common CommonFlags, args []string) int
}

// Execute parses built-in subcommands (version, skill), common flags, and
// tool-specific flags, then dispatches to App.Run.
func (a App) Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "version":
			_, _ = fmt.Fprintf(stdout, "%s %s (%s)\n", a.Name, a.Version, runtime.Version())
			return ExitOK
		case "skill":
			if a.SkillDoc == "" {
				_, _ = fmt.Fprintf(stderr, "%s: embedded skill document is not available\n", a.Name)
				return ExitError
			}
			_, _ = io.WriteString(stdout, a.SkillDoc)
			return ExitOK
		}
	}

	fs := flag.NewFlagSet(a.Name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		configPath string
		formatRaw  = string(reporter.FormatText)
		failOnRaw  = string(diagnostic.SeverityWarn)
	)
	fs.StringVar(&configPath, "config", "", "path to .devtool.yml config file")
	fs.StringVar(&formatRaw, "format", string(reporter.FormatText), "output format (text or json)")
	fs.StringVar(&failOnRaw, "fail-on", string(diagnostic.SeverityWarn), "minimum severity for exit code 1 (info, warn, or error)")

	if a.RegisterFlags != nil {
		a.RegisterFlags(fs)
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			a.printHelp(stdout, fs)
			return ExitOK
		}
		_, _ = fmt.Fprintf(stderr, "%s: %v\nRun '%s --help' for usage.\n", a.Name, err, a.Name)
		return ExitError
	}

	format, err := reporter.ParseFormat(formatRaw)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %v\n", a.Name, err)
		return ExitError
	}
	failOn, err := diagnostic.ParseSeverity(failOnRaw)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%s: %v\n", a.Name, err)
		return ExitError
	}

	var failOnSet bool
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "fail-on" {
			failOnSet = true
		}
	})

	if a.Run == nil {
		return ExitOK
	}

	return a.Run(ctx, CommonFlags{
		ConfigPath: configPath,
		Format:     format,
		FailOn:     failOn,
		FailOnSet:  failOnSet,
	}, fs.Args())
}

func (a App) printHelp(w io.Writer, fs *flag.FlagSet) {
	if a.Summary != "" {
		_, _ = fmt.Fprintf(w, "%s - %s\n\n", a.Name, a.Summary)
	}
	_, _ = fmt.Fprintf(w, "Usage:\n  %s [flags] [paths...]\n  %s <subcommand>\n\n", a.Name, a.Name)
	_, _ = fmt.Fprintln(w, "Subcommands:")
	_, _ = fmt.Fprintln(w, "  version    Print version information")
	_, _ = fmt.Fprintln(w, "  skill      Print the embedded agent SKILL.md")
	_, _ = fmt.Fprintln(w, "\nFlags:")
	fs.VisitAll(func(f *flag.Flag) {
		name := "--" + f.Name
		if len(f.Name) == 1 {
			name = "-" + f.Name
		}
		_, _ = fmt.Fprintf(w, "  %-20s %s", name, f.Usage)
		if f.DefValue != "" && f.DefValue != "false" {
			_, _ = fmt.Fprintf(w, " (default %q)", f.DefValue)
		}
		_, _ = fmt.Fprintln(w)
	})
}
