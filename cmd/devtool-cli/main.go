package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"devtool/internal/database"
	"devtool/internal/db"
	"devtool/internal/repository"
	"devtool/internal/service"
)

var version = "0.2.0"

type statusReport struct {
	Version  string `json:"version"`
	Agents   int    `json:"agents"`
	Services int    `json:"services"`
	Domains  int    `json:"domains"`
	Servers  int    `json:"servers"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}

	switch args[0] {
	case "version", "-v", "--version":
		_, _ = fmt.Fprintf(stdout, "devtool-cli %s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	case "status":
		return runStatus(args[1:], stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "unknown command %q\nRun 'devtool-cli help' for usage.\n", args[0])
		return 1
	}
}

func runStatus(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dbPath := fs.String("db", "", "path to SQLite database (defaults to DEVTOOL_DB_PATH or ~/.devtool/devtool.db)")
	asJSON := fs.Bool("json", false, "output status as JSON")
	if err := fs.Parse(args); err != nil {
		return 1
	}

	sqlDB, err := database.InitDB(*dbPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "failed to initialize database: %v\n", err)
		return 1
	}
	defer func() { _ = sqlDB.Close() }()

	querier := db.New(sqlDB)
	repo := repository.NewSQLiteRepository(querier)

	agentSvc := service.NewAgentService(repo)
	devopsSvc := service.NewDevOpsService(repo)
	domainSvc := service.NewDomainService(repo)
	serverSvc := service.NewServerService(repo)

	ctx := context.Background()

	agents, err := agentSvc.ListAgents(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "failed to list agents: %v\n", err)
		return 1
	}
	services, err := devopsSvc.ListServices(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "failed to list services: %v\n", err)
		return 1
	}
	domains, err := domainSvc.ListDomains(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "failed to list domains: %v\n", err)
		return 1
	}
	servers, err := serverSvc.ListServers(ctx)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "failed to list servers: %v\n", err)
		return 1
	}

	report := statusReport{
		Version:  version,
		Agents:   len(agents),
		Services: len(services),
		Domains:  len(domains),
		Servers:  len(servers),
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			_, _ = fmt.Fprintf(stderr, "failed to encode status JSON: %v\n", err)
			return 1
		}
		return 0
	}

	_, _ = fmt.Fprintf(stdout, "DevTool CLI %s\n", report.Version)
	_, _ = fmt.Fprintf(stdout, "  Agents:   %d\n", report.Agents)
	_, _ = fmt.Fprintf(stdout, "  Services: %d\n", report.Services)
	_, _ = fmt.Fprintf(stdout, "  Domains:  %d\n", report.Domains)
	_, _ = fmt.Fprintf(stdout, "  Servers:  %d\n", report.Servers)
	return 0
}

func printUsage(w io.Writer) {
	_, _ = fmt.Fprint(w, `DevTool CLI — Developer Workstation Control Center

Usage:
  devtool-cli <command> [flags]

Available Commands:
  status      Show workstation summary from the shared DevTool store
  version     Print the CLI version
  help        Show this help message

Planned Module Groups:
  env         Local development environments (services, domains, runtimes)
  vps         Remote VPS & SSH connection management
  agent       AI coding agent & harness orchestration
`)
}
