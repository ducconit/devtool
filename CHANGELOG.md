# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

---

## [0.1.0] - 2026-12-02

### Added

#### Core Architecture & Persistence
- **Wails v3 Desktop & Standalone CLI**: Built with Go `1.27` and Wails `v3.1.0` (`devtool`), sharing a pure-Go SQLite WAL database (`~/.devtool/devtool.db`) with `devtool-cli` via `modernc.org/sqlite`, `sqlc`, and embedded Goose v3 migrations.
- **Clean Architecture & Strict DIP**: Bridge layer (`internal/bridge`) depends strictly on service interfaces (`internal/service`), backed by repository abstractions (`internal/repository`) and TypeScript Wails bindings (`frontend/bindings`).
- **Local-First Privacy**: Telemetry and profiling remain opt-in and compiled out in `-tags production` builds.

#### Project-Centric Isolated Workspaces
- **2-Group Sidebar & Workspace Overview**: Resizable and collapsible left sidebar (`200px`–`360px`) grouping Projects, Database Connections, and Managed Workstation Services, with pin/filter/sort controls and per-project isolation.
- **Create, Edit & Delete Flows**: Quick Create (`~/workspace/<slug>`) and Existing Folder modes with automatic `devtool.yml` / `devtool.yaml` parsing, metadata editing modal, and safe delete confirmation dialog (preserving source folders on disk).
- **Automatic Project Inspection**: Detects `.git` branch conditionally (hidden when no `.git`), scans project languages (`Go`, `TypeScript`, `Vue`, `PHP`, `Python`, etc.), and auto-detects frameworks (`Laravel`, `Vue.js`, `React`, `Next.js`, `Nuxt.js`, `NestJS`, `Express`, `Medusa.js`, `Wails`, `FastAPI`, `Vite`, etc.), including monorepo layouts and manual `Re-scan`.
- **Context-Aware Header & Activity Log**: Minimal 44px context header (`Workspace`, `VPS / SSH`, `Activity Log`), Global Command Search (`Ctrl+K`), System Status Menu, Notifications Bell, and persistent Activity & Audit Log with search/severity/scope filters and JSON export.

#### Managed Services & Observability Stack
- **Container Engine Support (Podman / Docker)**: Start, stop, restart, recreate with custom ports/env/volumes/limits, live log streaming, interactive container shell execution, and volume-wiping container **Reset**.
- **Embedded Web UI Proxy & Observability**: Reverse proxy embedding for service consoles (RustFS, Meilisearch, RabbitMQ, Mailpit, Adminer, Sockudo Control Deck) and observability tools (**Grafana**, **VictoriaMetrics**, **VictoriaLogs**, **vmagent**, **Vector**) featuring Grafana auto-login/auto-fill and auto-provisioned VictoriaMetrics + VictoriaLogs datasources.

#### Database Studio & SSH Tunneling
- **Multi-Driver Database Client**: Connect to PostgreSQL, MySQL, MariaDB, and SQLite directly or over SSH tunnels with host-key (`known_hosts`) trust confirmation, Schema Explorer, Table Records browser, SQL Query Console, and SQL Import/Export.

#### Verification & CI/CD
- **Automated Testing**: Isolated temporary SQLite unit/integration tests across Go packages and 18 Playwright E2E browser journeys covering workspace CRUD, database studio, managed services, observability UI, and audit logging.
- **GitHub Actions CI & Release Workflows**: Multi-platform release packaging (`linux-amd64`, `windows-amd64`, `darwin-arm64`, `darwin-amd64`) triggered on `v*` tags.
