---
name: goperf
description: Analyze Go code for performance, memory allocation, pointer vs. value struct usage, and compiler heap escapes using the goperf CLI.
---

# goperf — Go Performance & Resource Analyzer

`goperf` is a Go static and compiler-backed analyzer designed for both developers and AI coding agents.

## When to Run

- Before finishing a Go implementation or refactoring hot paths.
- When reviewing whether structs should be passed by value vs. pointer (`GP001`, `GP002`).
- When investigating unexpected heap allocations or GC pressure (`--escape` / `GP101`).

## Agent Workflow

1. **Fast static check (JSON output for machine parsing):**
   ```bash
   goperf --format json ./...
   ```
2. **Deep compiler escape analysis (requires compilable packages):**
   ```bash
   goperf --format json --escape ./...
   ```
   Works from module root or any module subdirectory. Add `--escape-all` only when you need raw un-filtered heap escapes outside loops/interfaces/large structs.
3. **Include test files when auditing test helpers or benchmarks:**
   ```bash
   goperf --format json --tests ./...
   goperf --format json --escape --tests ./...
   ```

## Exit Codes

- `0`: Clean, or all findings are below the `--fail-on` threshold.
- `1`: Findings detected at or above `--fail-on` (`warn` by default).
- `2`: Invalid CLI flags, malformed `.devtool.yml`, or Go package load/build failure.

## Rule Reference

| Rule | Default Severity | Meaning | Typical Fix |
| :--- | :--- | :--- | :--- |
| `GP001` | `warn` | Large struct (`> max_struct_bytes`, default `64`) copied by value in params, returns, or `range` | Pass/return `*T` or iterate by index (`for i := range s`) |
| `GP002` | `warn` | Struct (including generic structs) mixes value and pointer receivers | Standardize all methods of the type on pointer (or value) receivers |
| `GP003` | `warn` | Zero-cap slice (`var s []T` or `make([]T, 0)`) appended in loop over known length | Pre-allocate with `make([]T, 0, len(src))` |
| `GP004` | `warn` | String concatenation (`+=`) inside a loop | Use `strings.Builder` (`WriteString`) |
| `GP005` | `warn` | `defer` called inside a `for`/`range` loop | Extract the loop body into a helper function so resources release per iteration |
| `GP006` | `warn` | Struct containing `sync.Mutex`/`RWMutex`/`WaitGroup`/`Once` (or alias) copied by value | Pass/store/receive by pointer (`*T`) |
| `GP007` | `info` | Struct field order wastes alignment padding (`>= min_align_savings`, default `8` bytes) | Reorder fields by alignment descending (zero-sized fields first) |
| `GP101` | `info` | Compiler escape analysis (`--escape`) reports heap escape in loop, interface boxing, or large struct | Keep values on stack on hot paths, avoid interface boxing, or reuse buffers |

## Interpreting & Triaging Findings

- **Do NOT blindly replace `[]T` with `[]*T` for `GP001` on stdlib generic callbacks:** If `GP001` flags `slices.SortFunc(items, func(a, b T) int)`, converting `[]T` to `[]*T` introduces N heap allocations. Keep `[]T` contiguous when the slice size is small/moderate or only sorted infrequently.
- **Evaluate `GP101` (`info`) by hot-path impact:** Returning a newly built slice (`append(out, ...)`), constructing a config/report once at startup, or formatting cold-path errors naturally allocates on the heap. Prioritize `GP101` findings inside tight loops, request handlers, or per-item serialization paths.
- **Use `--disable-rule` or `.devtool.yml` for intentional suppressions:** Pass `--disable-rule GP001,GP004` or configure `goperf.disable_rules` in `.devtool.yml`.

## Configuration (`.devtool.yml`)

`goperf` reads the `goperf:` section and shared `global:` settings from `.devtool.yml` (discovered upward from the working directory up to `go.mod`/`.git`, or specified via `--config`):

```yaml
global:
  exclude:
    - "**/vendor/**"
    - "**/*_gen.go"
    - "**/*.pb.go"
  fail_on: warn

goperf:
  escape: false
  escape_all: false
  tests: false
  max_struct_bytes: 64
  min_align_savings: 8
  disable_rules: []
  only_rules: []
  severity: info
```
