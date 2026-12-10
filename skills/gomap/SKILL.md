---
name: gomap
description: Generate a token-efficient Go codebase architectural map (packages, internal dependencies, entrypoints, interfaces, structs, and interface implementations) for LLM context and human onboarding.
---

# `gomap` Agent Manual

Run `gomap` at the start of a Go coding session to understand package layout, internal dependencies, interfaces, and concrete implementations without reading full function bodies.

## Quick Commands

```bash
# Compact Markdown skeleton (default --format text)
gomap ./...

# Structured JSON map for programmatic parsing
gomap --format json ./...

# Include unexported symbols inside internal packages
gomap --unexported ./internal/...
```

## Flags & Configuration (`.devtool.yml`)

- `--tests`: Include `*_test.go` files
- `--unexported`: Include unexported types, fields, and functions
- `--deps`: Include internal package dependency graph (default `true`)
- `--entrypoints`: Include `main` and `init` entrypoints (default `true`)
- `--max-fields`: Max struct fields shown per struct (`0` = unlimited, default `12`)
- `--max-methods`: Max methods shown per type (`0` = unlimited)
- `--format`: `text` (Markdown) or `json`

## Exit Codes

- `0`: Map generated successfully
- `2`: Invalid CLI flags, `.devtool.yml` error, or Go package load error
