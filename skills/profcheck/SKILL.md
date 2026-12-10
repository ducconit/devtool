---
name: profcheck
description: Run Go benchmarks or ingest existing pprof CPU/memory profiles, filter out runtime and stdlib noise, and surface top repository hotspots mapped to file:line.
---

# `profcheck` Agent Manual

Use `profcheck` when optimizing Go hot paths. It runs `go test -bench` + `go tool pprof -top -lines` (or parses existing `--cpu` / `--mem` profiles), strips `runtime.*` and `testing.*` noise while preserving accurate global percentages, and reports top repository hotspots as structured JSON or text.

## Quick Commands

```bash
# Run benchmarks and report top CPU + memory hotspots
profcheck --format json ./...

# Focus on a specific benchmark with custom benchtime
profcheck --bench BenchmarkParse --benchtime 500ms ./internal/...

# Analyze existing production/CI pprof files without running tests
profcheck --cpu cpu.pprof --mem mem.pprof --format json
```

## Flags & Configuration (`.devtool.yml`)

- `--bench`: Benchmark regex passed to `go test -bench` (default `.`)
- `--benchtime`: Duration passed to `go test -benchtime` (default `1s`)
- `--top`: Max hotspots reported per profile (default `10`)
- `--all-frames`: Include `runtime.*`, `testing.*`, and external frames
- `--warn-percent`: Minimum `flat%` threshold to emit `warn` severity (default `15.0`)
- `--cpu` / `--mem`: Existing CPU/memory pprof file paths (skip running benchmarks)
- `--format`: `text` or `json`
- `--fail-on`: Exit-1 severity threshold (`info`, `warn`, or `error`)

## Rules

- `PC001`: CPU hotspot (`flat%` / `cum%` in repo code)
- `PC002`: Allocation bytes hotspot (`alloc_space`)
- `PC003`: Allocation object count hotspot (`alloc_objects`)

Entries with `flat% >= warn_percent` (default `15.0`) are reported as `warn`; others are `info`.

## Workflow With `goperf`

1. Run `profcheck --format json ./...` to identify the real runtime bottleneck (`file:line`).
2. Run `goperf --escape <pkg>` on the identified package to pinpoint heap escapes (`GP101`) or struct copies (`GP001`).

## Exit Codes

- `0`: Clean or all hotspots below `--fail-on`
- `1`: At least one hotspot meets `--fail-on`
- `2`: Invalid CLI flags, missing explicit profile, no `Benchmark*` functions found, or benchmark/pprof failure
