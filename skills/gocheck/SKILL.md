---
name: gocheck
description: Unified Go quality, modernization, security, and performance check orchestrator wrapping gofmt, go vet, go fix (read-only), golangci-lint, govulncheck, and goperf into one deterministic JSON or text diagnostic report.
---

# `gocheck` Agent Manual

Use `gocheck` as the single verification gate before concluding Go changes. Instead of invoking and parsing separate tools, `gocheck` executes `gofmt`, `go vet`, `go fix` (read-only via `go vet -vettool=<GOTOOLDIR>/fix -json`), `golangci-lint`, `govulncheck`, and in-process `goperf` concurrently and outputs a unified `diagnostic.Report`.

## Quick Commands

```bash
# Run all configured checks in JSON format (preferred for agents)
gocheck --format json ./...

# Run a fast local subset without external binaries
gocheck --format json --tools gofmt,govet,gofix,goperf ./...

# Skip specific checks
gocheck --skip govulncheck ./...

# Enforce all optional tools exist (CI strict mode)
gocheck --missing-tool error ./...
```

## Flags & Configuration (`.devtool.yml`)

- `--tools`: Comma-separated list (`gofmt,govet,gofix,golangci,govulncheck,goperf`)
- `--skip`: Comma-separated tools to exclude from the active list
- `--tests`: Include `*_test.go` files
- `--escape`: Enable `goperf --escape` (`GP101`)
- `--missing-tool`: Policy when `golangci-lint` or `govulncheck` is missing (`info`, `skip`, or `error`)
- `--timeout`: Overall execution timeout in seconds (default `120`)
- `--format`: `text` or `json`
- `--fail-on`: Exit-1 severity threshold (`info`, `warn`, or `error`)

## Rule Prefix Mapping

- `gofmt`: Unformatted Go file
- `govet/<analyzer>`: `go vet` diagnostic
- `gofix/<analyzer>`: Read-only Go modernization hint from `go tool fix` (`info` severity; never modifies files)
- `golangci/<linter>`: `golangci-lint` (v1 or v2) diagnostic
- `govulncheck/<OSV>`: Vulnerable dependency (`error` if call stack is reachable, `warn` if module-level)
- `goperf/<GPxxx>`: In-process `goperf` diagnostic
- `gocheck/missing-tool`: Optional external binary missing (`info` under default `missing_tool: info`)

## Exit Codes

- `0`: Clean or all findings below `--fail-on`
- `1`: At least one finding meets `--fail-on`
- `2`: Invalid CLI flags, `.devtool.yml` error, or tool execution/build failure
