# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

---

## [0.3.0] - 2026-12-04

### Added

#### Local Payment Service (VietQR Emulator)
- **Local VietQR HTTP Server**: Configurable local emulator (`127.0.0.1:18765` by default) implementing VietQR integration endpoints (`POST /vqr/api/token_generate`, `POST /vqr/api/qr/generate-customer`, `POST /vqr/bank/api/test/transaction-callback`, `GET /vqr/qr/<id>`, and `GET /health`).
- **Multi-Project Credential Management**: Full SQLite-backed CRUD (`migrations/00005_payment_vietqr.sql`) for payment projects, generating Basic Auth credentials, client secrets, callback URLs/paths (`/api/token_generate`, `/bank/api/transaction-sync`), configurable token TTLs, and bank account metadata per project.
- **EMVCo VietQR Payload & Transaction Lifecycle**: Pure-Go EMVCo QR payload and CRC16-CCITT generator (`vietqr_emvco.go`), HTML receipt/QR preview, transaction listing with search, project/status filters, pagination, **Simulate Incoming** test transactions, and manual **Mark Paid** with outgoing merchant webhook delivery and response inspection.
- **Real-Time Workspace UI**: Dedicated Payment console integrated into the global service rail (`VietQRControlDeck`, `VietQRProjectsTab`, `VietQRTransactionsTab`, `VietQRApiGuideTab`) with live `vietqr:tx_updated` event updates.

### Fixed

#### Linux System Tray Stability & Single-Instance Guard
- **Single-Instance Enforcement**: Enabled `SingleInstanceOptions` (`dev.devtool.app`) in `main.go` so re-launching DevTool while running in the tray focuses and restores the active window instead of spawning duplicate processes and stacked system tray icons.
- **GNOME Shell Wayland Tray Crash (Force Logout) Prevention**: Fixed Linux `.desktop` entry generation to include a properly quoted/escaped `Exec=` path, `Version=1.0`, `StartupNotify=true`, and `StartupWMClass=dev.devtool.app` (with auto-healing for legacy `.desktop` files lacking `Exec=`), configured `Linux.ApplicationID`/`ProgramName`, set `tray.SetLabel("DevTool")`, guarded `WindowClosing` with `isQuitting`, decoupled tray quit from the synchronous D-Bus click handler, and added graceful D-Bus `StatusNotifierItem` unexport & `ReleaseName` cleanup before GTK teardown.
- **Graceful Service Shutdown**: Added `vietqrSvc.Shutdown` into `App.OnShutdown`.

### Verification
- Verified Go unit/integration suite (`go test -count=1 -race -timeout 120s ./...` including VietQR HTTP emulator, EMVCo CRC16, repository pagination/filtering, and Linux `.desktop` auto-heal tests), frontend typecheck & production build, and **24 Playwright E2E browser specs**.

---

## [0.2.0] - 2026-12-02

### Added

#### Termius-Style Multi-Tab & Split SSH Terminal
- **Interactive PTY Terminal Sessions**: Real interactive SSH shells powered by `@xterm/xterm` (`6.0`) and `@xterm/addon-fit` over `golang.org/x/crypto/ssh`, featuring real-time output streaming (`ssh:output` event + sequence-ordered polling fallback), dynamic PTY resize, keepalives, and explicit disconnect/reconnect controls.
- **Multi-Tab & Arbitrary Split Panes**: Open multiple SSH server tabs side-by-side or split any active terminal pane horizontally and vertically with draggable resize dividers, per-pane host switching (`Split Host`), and workspace maximize mode.
- **Host-Key Verification & Credential Prompts**: First-time SSH host-key fingerprint prompt (`Trust & Connect` persisted to `~/.ssh/known_hosts`), mismatch warning, and on-demand SSH password prompt that preserves entered credentials across host-key confirmation.

#### SSH Snippets & Bottleneck Diagnostics
- **Always-Discoverable Snippets Drawer**: Default-open Snippets panel inside Terminal mode with quick triggers from the `VPS / SSH` header (`Snippets`), Terminal toolbar (`Snippets`), and every pane header (`⚡`).
- **Built-In Performance & Bottleneck Presets**: Ready-to-run diagnostic commands for identifying CPU (`vmstat`, `mpstat`, load average), RAM/Swap/OOM (`free -h`, top memory processes), Disk space & I/O bottlenecks (`df -hT`, `iostat`/`lsblk`), Network sockets (`ss -tulnp`), and Nginx/Systemd/Docker logs.
- **1-Click Run, Paste & Broadcast**: Execute immediately (`Run`), insert into prompt without newline (`Paste`), broadcast to all split panes in the active tab (`Run All`), search/filter by category, and create/delete persistent custom snippets in SQLite.

#### VPS / SSH Security, Password Storage & Portability
- **AES-256-GCM Encrypted Password Storage**: Encrypted SSH passwords at rest using a local machine vault key (`~/.devtool/secret.key`, `0600`), show/hide toggle (`PasswordInput`), encrypted indicator badge, and 1-click decrypted **Copy Pass** with audit logging.
- **Save & Connect**: Dedicated `Save & Connect` action in the SSH Terminal password overlay that encrypts and persists the password into SQLite only after SSH handshake, host-key trust, and authentication succeed.
- **Unified VPS Import & Export**: Export and import SSH/VPS host inventories via OpenSSH Config (`~/.ssh/config`), CSV, and JSON (secrets never exported in plaintext), complete with duplicate detection and activity logs.

#### Application Self-Updater & Branding
- **GitHub Releases Auto-Updater**: Background update checking, configurable check interval and opt-in auto-update settings, header/status-bar update badge, release notes viewer, and atomic binary self-update (`UpdateService`).
- **Branding Assets**: Updated DevTool `1280x640` Open Graph social banner and embedded project README visuals.

### Fixed
- **Optional Timestamp Parsing**: Custom `UnmarshalJSON` across core domain models (`Agent`, `ServiceItem`, `DomainItem`, `DSNRecord`, `ServerItem`) safely treats omitted, `null`, or empty `created_at`/`updated_at` strings as zero values during Wails RPC calls.

### Verification
- Expanded Go unit/integration test suite (including in-process SSH server tests for PTY I/O, host-key trust, encrypted password reuse, and verified `Save & Connect`) and expanded Playwright E2E coverage to **23 browser specs**.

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
