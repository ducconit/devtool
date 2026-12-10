package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ducconit/devtool/internal/cli"
	"github.com/ducconit/devtool/internal/config"
	"github.com/ducconit/devtool/internal/diagnostic"
	"github.com/ducconit/devtool/internal/profcheck"
	"github.com/ducconit/devtool/internal/reporter"
	"github.com/ducconit/devtool/skills"
)

var version = "0.1.0"

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	skillDoc, err := skills.Get("profcheck")
	if err != nil {
		skillDoc = ""
	}

	var (
		flagSet         *flag.FlagSet
		benchFlag       string
		benchTimeFlag   string
		topFlag         int
		allFramesFlag   bool
		warnPercentFlag float64
		cpuFlag         string
		memFlag         string
	)

	app := cli.App{
		Name:     "profcheck",
		Version:  version,
		Summary:  "Run Go benchmarks or inspect pprof profiles and report top repository hotspots",
		SkillDoc: skillDoc,
		RegisterFlags: func(fs *flag.FlagSet) {
			flagSet = fs
			defaults := profcheck.DefaultConfig()
			fs.StringVar(&benchFlag, "bench", defaults.Bench, "benchmark regex passed to go test -bench")
			fs.StringVar(&benchTimeFlag, "benchtime", defaults.BenchTime, "benchmark duration passed to go test -benchtime")
			fs.IntVar(&topFlag, "top", defaults.Top, "maximum hotspots reported per profile")
			fs.BoolVar(&allFramesFlag, "all-frames", defaults.AllFrames, "include runtime/stdlib/external frames")
			fs.Float64Var(&warnPercentFlag, "warn-percent", defaults.WarnPercent, "minimum flat% threshold to emit warn severity")
			fs.StringVar(&cpuFlag, "cpu", defaults.CPUProfile, "analyze existing CPU pprof file instead of running benchmarks")
			fs.StringVar(&memFlag, "mem", defaults.MemProfile, "analyze existing memory pprof file instead of running benchmarks")
		},
		Run: func(ctx context.Context, common cli.CommonFlags, patterns []string) int {
			workDir, wdErr := os.Getwd()
			if wdErr != nil {
				_, _ = fmt.Fprintf(stderr, "profcheck: resolve working directory: %v\n", wdErr)
				return cli.ExitError
			}

			cfgFile, loadErr := config.Load(common.ConfigPath, workDir)
			if loadErr != nil {
				_, _ = fmt.Fprintf(stderr, "profcheck: %v\n", loadErr)
				return cli.ExitError
			}

			cfg := profcheck.DefaultConfig()
			if secErr := cfgFile.DecodeSection("profcheck", cfg); secErr != nil {
				_, _ = fmt.Fprintf(stderr, "profcheck: %v\n", secErr)
				return cli.ExitError
			}

			if flagSet != nil {
				flagSet.Visit(func(f *flag.Flag) {
					switch f.Name {
					case "bench":
						cfg.Bench = benchFlag
					case "benchtime":
						cfg.BenchTime = benchTimeFlag
					case "top":
						cfg.Top = topFlag
					case "all-frames":
						cfg.AllFrames = allFramesFlag
					case "warn-percent":
						cfg.WarnPercent = warnPercentFlag
					case "cpu":
						cfg.CPUProfile = cpuFlag
					case "mem":
						cfg.MemProfile = memFlag
					}
				})
			}

			if valErr := cfg.Validate(); valErr != nil {
				_, _ = fmt.Fprintf(stderr, "profcheck: %v\n", valErr)
				return cli.ExitError
			}

			failOn := cfgFile.Global.FailOn
			if common.FailOnSet {
				failOn = common.FailOn
			}

			if len(patterns) == 0 {
				patterns = []string{"./..."}
			}

			findings, runErr := profcheck.Run(ctx, workDir, patterns, cfgFile.Global, cfg, nil)
			if runErr != nil {
				_, _ = fmt.Fprintf(stderr, "profcheck: %v\n", runErr)
				return cli.ExitError
			}

			report := diagnostic.BuildReport("profcheck", version, findings)
			if writeErr := reporter.Write(stdout, common.Format, report); writeErr != nil {
				_, _ = fmt.Fprintf(stderr, "profcheck: %v\n", writeErr)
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
