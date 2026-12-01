# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### Planned
- Terminal emulation inside the AI Agents Manager with full PTY support.
- Built-in Traefik/Caddy reverse proxy integration for automated local SSL termination (`https://*.test`).
- Secret key encryption with AES-GCM for the DSN Credentials Vault.
- System tray integration with quick-access menu and background daemon mode.

---

## [0.1.0] - 2026-11-05

### Added

#### Core Architecture & Platform
- **Native Desktop Foundation**: Engineered on Wails v3 Alpha with Go 1.27 and embedded assets. Single standalone binary distribution (~25MB) with instant startup.
- **Pure-Go SQLite Engine**: Zero CGO SQLite persistence powered by `modernc.org/sqlite` in WAL mode (`journal_mode=WAL`, `busy_timeout=5000ms`, `foreign_keys=1`) with automated Goose v3 migrations (`00001_init_schema.sql`).
- **Clean Architecture & DIP**: Bridge layer (`internal/bridge`) depends strictly on service interfaces, and services depend on consumer-side repository interfaces (`internal/db.Querier`).
- **Zero-Cloud & 100% Local Privacy**: Zero external cloud or VPS accounts required; all user data, credentials, and configuration reside in `~/.devtool/devtool.db`.

#### Frontend & UI/UX
- **Vue 3.6 Vapor Mode**: High-performance UI without Virtual DOM overhead, reducing memory footprint by ~50% with near-instant reactive DOM updates.
- **Modern Styling System**: Dracula-inspired dark theme with Tailwind CSS v4, custom theme variables, and shadcn-vue (Reka UI) components.
- **Flexible 3-Column Desktop Layout**:
  - Collapsible Left Sidebar featuring the official glowing squircle LD monogram, bottom collapse toggle, and global `Ctrl+B` / `Cmd+B` keyboard shortcut.
  - Multi-tab browser-style Center Workspace with persistent tab history.
  - Collapsible Right Inspector panel for contextual entity inspection and quick actions.
- **Dynamic Build Metadata in Footer**: Replaced static database label with dynamic version, build date, and git commit hash (`v0.1.0 - 2026.11.05 / 8614dae`).

#### Feature Modules
- **Terminal AI Agents Manager**:
  - Discover, launch, monitor, and terminate local terminal AI coding agents (Antigravity, Claude Code, Aider, OpenHands).
  - Track PID, HTTP/RPC port, project directory, status (`running`, `stopped`, `error`), and auto-restart policy.
- **DevOps Services Manager**:
  - Local Docker infrastructure orchestration for PostgreSQL, Redis, Mailpit, MinIO, RabbitMQ, and Meilisearch.
  - One-click start/stop, container status monitoring, port mapping, and health check inspection.
- **Domains & Local DNS**:
  - Manage custom local domains (`.test`, `.local`) without manual `/etc/hosts` editing.
  - SSL certificate generation, reverse proxy routing, and upstream service binding.
- **Zero-Cloud DSN Credentials Vault**:
  - Secure local credential vault for database connection strings and API keys.
  - Masked password displays, one-click copy to clipboard, and connection latency testing.
- **Server & VPS Manager**:
  - Manage remote VPS and bare-metal nodes with SSH credential mapping, uptime, and resource usage tracking.

#### Developer Experience, Testing & Observability
- **Developer Observability (Opt-in only)**: Built-in OpenTelemetry OTLP tracing, Pyroscope continuous CPU/memory profiling, and `net/http/pprof` endpoint (completely disabled by default for user privacy).
- **Environment Configuration**: Added `.env.example` covering all application, database, dev server, and diagnostic flags.
- **Brand Assets**: Extracted official glowing squircle "LD" monogram icon across all resolutions (`.png`, Windows `.ico`, macOS `.icns`) and created 1280x640 high-DPI Open Graph social preview banners (`docs/og-image.png`).
- **Comprehensive Test Suite**:
  - 100% Go unit and integration tests passing with ephemeral isolated SQLite databases (`testutil.SetupTestDB`).
  - Playwright End-to-End test suite covering sidebar toggles, navigation, tab switching, and keyboard shortcuts.
- **Automated CI/CD**: Multi-platform GitHub Actions release workflow (`.github/workflows/release.yml`) for automated builds and releases across Linux, macOS, and Windows.
