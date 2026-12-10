package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/ducconit/devtool/internal/cli"
	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/gocheck"
	"github.com/ducconit/devtool/internal/goperf"
	"github.com/ducconit/devtool/internal/reporter"
	"github.com/ducconit/devtool/skills"
)

var version = "0.1.0"

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	skillDoc, err := skills.Get("gocheck")
	if err != nil {
		skillDoc = ""
	}

	var (
		flagSet         *flag.FlagSet
		toolsRaw        string
		skipRaw         string
		testsFlag       bool
		escapeFlag      bool
		missingToolFlag string
		timeoutSec      int
	)

	app := cli.App{
		Name:     "gocheck",
		Version:  version,
		Summary:  "Orchestrate gofmt, go vet, go fix (read-only), golangci-lint, govulncheck, and goperf",
		SkillDoc: skillDoc,
		RegisterFlags: func(fs *flag.FlagSet) {
			flagSet = fs
			defaults := gocheck.DefaultConfig()
			fs.StringVar(&toolsRaw, "tools", strings.Join(defaults.Tools, ","), "comma-separated checks to run (gofmt,govet,gofix,golangci,govulncheck,goperf)")
			fs.StringVar(&skipRaw, "skip", "", "comma-separated checks to skip")
			fs.BoolVar(&testsFlag, "tests", defaults.Tests, "include *_test.go files")
			fs.BoolVar(&escapeFlag, "escape", defaults.Escape, "enable goperf compiler escape analysis (GP101)")
			fs.StringVar(&missingToolFlag, "missing-tool", string(defaults.MissingTool), "behavior when optional tool is absent (info, skip, or error)")
			fs.IntVar(&timeoutSec, "timeout", defaults.TimeoutSec, "overall execution timeout in seconds")
		},
		Run: func(ctx context.Context, common cli.CommonFlags, patterns []string) int {
			workDir, wdErr := os.Getwd()
			if wdErr != nil {
				_, _ = fmt.Fprintf(stderr, "gocheck: resolve working directory: %v\n", wdErr)
				return cli.ExitError
			}

			cfgFile, loadErr := config.Load(common.ConfigPath, workDir)
			if loadErr != nil {
				_, _ = fmt.Fprintf(stderr, "gocheck: %v\n", loadErr)
				return cli.ExitError
			}

			cfg := gocheck.DefaultConfig()
			if secErr := cfgFile.DecodeSection("gocheck", cfg); secErr != nil {
				_, _ = fmt.Fprintf(stderr, "gocheck: %v\n", secErr)
				return cli.ExitError
			}

			gpCfg := goperf.DefaultConfig()
			if secErr := cfgFile.DecodeSection("goperf", gpCfg); secErr != nil {
				_, _ = fmt.Fprintf(stderr, "gocheck: %v\n", secErr)
				return cli.ExitError
			}

			var skipTools []string
			if flagSet != nil {
				flagSet.Visit(func(f *flag.Flag) {
					switch f.Name {
					case "tools":
						cfg.Tools = splitCSV(toolsRaw)
					case "skip":
						skipTools = append(skipTools, splitCSV(skipRaw)...)
					case "tests":
						cfg.Tests = testsFlag
					case "escape":
						cfg.Escape = escapeFlag
					case "missing-tool":
						cfg.MissingTool = gocheck.MissingToolPolicy(missingToolFlag)
					case "timeout":
						cfg.TimeoutSec = timeoutSec
					}
				})
			}

			if len(skipTools) > 0 {
				filtered := make([]string, 0, len(cfg.Tools))
				for _, t := range cfg.Tools {
					if !slices.Contains(skipTools, t) {
						filtered = append(filtered, t)
					}
				}
				cfg.Tools = filtered
			}

			if valErr := cfg.Validate(); valErr != nil {
				_, _ = fmt.Fprintf(stderr, "gocheck: %v\n", valErr)
				return cli.ExitError
			}

			failOn := cfgFile.Global.FailOn
			if common.FailOnSet {
				failOn = common.FailOn
			}

			if len(patterns) == 0 {
				patterns = []string{"./..."}
			}

			findings, runErr := gocheck.Run(ctx, workDir, patterns, cfgFile.Global, gpCfg, cfg, nil)
			if runErr != nil {
				_, _ = fmt.Fprintf(stderr, "gocheck: %v\n", runErr)
				return cli.ExitError
			}

			report := diagnostic.BuildReport("gocheck", version, findings)
			if writeErr := reporter.Write(stdout, common.Format, report); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "gocheck: %v\n", writeErr)
				return cli.ExitError
			}

			if diagnostic.HasFailure(report.Findings, failOn) {
				return cli.ExitFindings
			}
			return cli.ExitOK
		},
	}

	return app.Execute(ctx, args, stdout, stderr)
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
