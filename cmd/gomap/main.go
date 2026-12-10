package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ducconit/devtool/internal/cli"
	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/goload"
	"github.com/ducconit/devtool/internal/gomap"
	"github.com/ducconit/devtool/skills"
)

var version = "0.1.0"

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	skillDoc, err := skills.Get("gomap")
	if err != nil {
		skillDoc = ""
	}

	var (
		flagSet         *flag.FlagSet
		testsFlag       bool
		unexportedFlag  bool
		depsFlag        bool
		entrypointsFlag bool
		maxFieldsFlag   int
		maxMethodsFlag  int
	)

	app := cli.App{
		Name:     "gomap",
		Version:  version,
		Summary:  "Generate a compact Go codebase architecture map for LLM context and developers",
		SkillDoc: skillDoc,
		RegisterFlags: func(fs *flag.FlagSet) {
			flagSet = fs
			defaults := gomap.DefaultConfig()
			fs.BoolVar(&testsFlag, "tests", defaults.Tests, "include *_test.go files")
			fs.BoolVar(&unexportedFlag, "unexported", defaults.Unexported, "include unexported types, fields, and functions")
			fs.BoolVar(&depsFlag, "deps", defaults.Deps, "include internal package dependency graph")
			fs.BoolVar(&entrypointsFlag, "entrypoints", defaults.Entrypoints, "include main and init entrypoints")
			fs.IntVar(&maxFieldsFlag, "max-fields", defaults.MaxFields, "max fields displayed per struct (0 = unlimited)")
			fs.IntVar(&maxMethodsFlag, "max-methods", defaults.MaxMethods, "max methods displayed per type (0 = unlimited)")
		},
		Run: func(ctx context.Context, common cli.CommonFlags, patterns []string) int {
			workDir, wdErr := os.Getwd()
			if wdErr != nil {
				_, _ = fmt.Fprintf(stderr, "gomap: resolve working directory: %v\n", wdErr)
				return cli.ExitError
			}

			cfgFile, loadErr := config.Load(common.ConfigPath, workDir)
			if loadErr != nil {
				_, _ = fmt.Fprintf(stderr, "gomap: %v\n", loadErr)
				return cli.ExitError
			}

			cfg := gomap.DefaultConfig()
			if secErr := cfgFile.DecodeSection("gomap", cfg); secErr != nil {
				_, _ = fmt.Fprintf(stderr, "gomap: %v\n", secErr)
				return cli.ExitError
			}

			if flagSet != nil {
				flagSet.Visit(func(f *flag.Flag) {
					switch f.Name {
					case "tests":
						cfg.Tests = testsFlag
					case "unexported":
						cfg.Unexported = unexportedFlag
					case "deps":
						cfg.Deps = depsFlag
					case "entrypoints":
						cfg.Entrypoints = entrypointsFlag
					case "max-fields":
						cfg.MaxFields = maxFieldsFlag
					case "max-methods":
						cfg.MaxMethods = maxMethodsFlag
					}
				})
			}

			if valErr := cfg.Validate(); valErr != nil {
				_, _ = fmt.Fprintf(stderr, "gomap: %v\n", valErr)
				return cli.ExitError
			}

			if len(patterns) == 0 {
				patterns = []string{"./..."}
			}

			target, pkgErr := goload.Load(ctx, workDir, patterns, cfg.Tests, goload.DefaultMode)
			if pkgErr != nil {
				_, _ = fmt.Fprintf(stderr, "gomap: %v\n", pkgErr)
				return cli.ExitError
			}

			report, buildErr := gomap.Build(target, cfgFile.Global, cfg)
			if buildErr != nil {
				_, _ = fmt.Fprintf(stderr, "gomap: %v\n", buildErr)
				return cli.ExitError
			}
			report.Version = version

			if writeErr := gomap.Write(stdout, common.Format, report); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "gomap: %v\n", writeErr)
				return cli.ExitError
			}
			return cli.ExitOK
		},
	}

	return app.Execute(ctx, args, stdout, stderr)
}
