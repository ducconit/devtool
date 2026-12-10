package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ducconit/devtool/internal/cli"
	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/goperf"
	"github.com/ducconit/devtool/internal/reporter"
	"github.com/ducconit/devtool/skills"
)

var version = "0.1.0"

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	skillDoc, err := skills.Get("goperf")
	if err != nil {
		skillDoc = ""
	}

	var (
		flagSet         *flag.FlagSet
		escapeFlag      bool
		escapeAllFlag   bool
		testsFlag       bool
		maxStructBytes  int64
		minAlignSavings int64
		severityFlag    string
		disableRaw      string
	)

	app := cli.App{
		Name:     "goperf",
		Version:  version,
		Summary:  "Analyze Go code for performance, allocations, and pointer/struct efficiency",
		SkillDoc: skillDoc,
		RegisterFlags: func(fs *flag.FlagSet) {
			flagSet = fs
			defaults := goperf.DefaultConfig()
			fs.BoolVar(&escapeFlag, "escape", defaults.Escape, "run Go compiler escape analysis (-gcflags=\"-m=2\")")
			fs.BoolVar(&escapeAllFlag, "escape-all", defaults.EscapeAll, "report all heap escapes without noise filtering (implies --escape)")
			fs.BoolVar(&testsFlag, "tests", defaults.Tests, "include *_test.go files in analysis")
			fs.Int64Var(&maxStructBytes, "max-struct-bytes", defaults.MaxStructBytes, "byte threshold for large struct copy warnings")
			fs.Int64Var(&minAlignSavings, "min-align-savings", defaults.MinAlignSavings, "minimum byte savings for GP007 struct alignment hints")
			fs.StringVar(&severityFlag, "severity", string(defaults.Severity), "minimum severity to report (info, warn, or error)")
			fs.StringVar(&disableRaw, "disable-rule", "", "comma-separated rule IDs to disable (e.g. GP001,GP004)")
		},
		Run: func(ctx context.Context, common cli.CommonFlags, patterns []string) int {
			workDir, wdErr := os.Getwd()
			if wdErr != nil {
				_, _ = fmt.Fprintf(stderr, "goperf: resolve working directory: %v\n", wdErr)
				return cli.ExitError
			}

			cfgFile, loadErr := config.Load(common.ConfigPath, workDir)
			if loadErr != nil {
				_, _ = fmt.Fprintf(stderr, "goperf: %v\n", loadErr)
				return cli.ExitError
			}

			cfg := goperf.DefaultConfig()
			if secErr := cfgFile.DecodeSection("goperf", cfg); secErr != nil {
				_, _ = fmt.Fprintf(stderr, "goperf: %v\n", secErr)
				return cli.ExitError
			}

			if flagSet != nil {
				flagSet.Visit(func(f *flag.Flag) {
					switch f.Name {
					case "escape":
						cfg.Escape = escapeFlag
					case "escape-all":
						cfg.EscapeAll = escapeAllFlag
					case "tests":
						cfg.Tests = testsFlag
					case "max-struct-bytes":
						cfg.MaxStructBytes = maxStructBytes
					case "min-align-savings":
						cfg.MinAlignSavings = minAlignSavings
					case "severity":
						cfg.Severity = diagnostic.Severity(severityFlag)
					case "disable-rule":
						cfg.DisableRules = append(cfg.DisableRules, splitCSV(disableRaw)...)
					}
				})
			}

			if cfg.EscapeAll {
				cfg.Escape = true
			}
			if cfg.MaxStructBytes < 0 {
				_, _ = fmt.Fprintf(stderr, "goperf: invalid max-struct-bytes %d: must be >= 0\n", cfg.MaxStructBytes)
				return cli.ExitError
			}
			if cfg.MinAlignSavings < 0 {
				_, _ = fmt.Fprintf(stderr, "goperf: invalid min-align-savings %d: must be >= 0\n", cfg.MinAlignSavings)
				return cli.ExitError
			}
			if _, sevErr := diagnostic.ParseSeverity(string(cfg.Severity)); sevErr != nil {
				_, _ = fmt.Fprintf(stderr, "goperf: %v\n", sevErr)
				return cli.ExitError
			}

			failOn := cfgFile.Global.FailOn
			if common.FailOnSet {
				failOn = common.FailOn
			}

			if len(patterns) == 0 {
				patterns = []string{"./..."}
			}

			target, pkgErr := goperf.Load(ctx, workDir, patterns, cfg.Tests)
			if pkgErr != nil {
				_, _ = fmt.Fprintf(stderr, "goperf: %v\n", pkgErr)
				return cli.ExitError
			}

			findings, statErr := goperf.AnalyzeStatic(target, cfgFile.Global, cfg)
			if statErr != nil {
				_, _ = fmt.Fprintf(stderr, "goperf: %v\n", statErr)
				return cli.ExitError
			}

			if cfg.Escape {
				escFindings, escErr := goperf.AnalyzeEscape(ctx, target, cfgFile.Global, cfg, patterns)
				if escErr != nil {
					_, _ = fmt.Fprintf(stderr, "goperf: %v\n", escErr)
					return cli.ExitError
				}
				findings = append(findings, escFindings...)
			}

			report := diagnostic.BuildReport("goperf", version, findings)
			if writeErr := reporter.Write(stdout, common.Format, report); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "goperf: %v\n", writeErr)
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
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
