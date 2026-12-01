# DevTool — Frontend Design System Contract (`DESIGN.md`)

## 1. Design Philosophy & Aesthetic
- **Project-Centric Isolated Workspace (1DevTool-inspired)**: Each project owns an isolated workspace context (local runtime/services, `.test` TLS domain, AI agent & `devtool-cli` panes, DSN vault, and linked VPS targets). Switching projects swaps every tool's context cleanly without cross-project clutter.
- **Midnight Ice + Baby Blue Visual Identity**: High-contrast dark-first workstation palette designed for extended terminal and infrastructure sessions, with subtle Baby Blue (`#93C5FD`) focus glow and zero generic visual clutter.
- **Strict Structural Hierarchy**: Depth comes from luminance steps (`#060A14` rail/terminal → `#090E1A` canvas → `#0F172A` elevated panels) and `1px` borders (`#1E293B`).

---

## 2. Typography & Fonts
- **Primary Interface Font**: `ui-sans-serif`, `system-ui`, `-apple-system`, `BlinkMacSystemFont`, `"Segoe UI"`, `Roboto`, sans-serif.
- **Monospaced Font (Terminals, Metrics, Routes, DSN)**: `ui-monospace`, `SFMono-Regular`, `Menlo`, `Monaco`, `Consolas`, monospace with `tabular-nums`.

---

## 3. Color Tokens & Contrast Rules (`frontend/src/style.css`)

### Baby Blue Scale
- `50`: `#EEF6FF`, `100`: `#DBEAFE`, `200`: `#BFDBFE`, `300` (Primary Accent): `#93C5FD`, `400`: `#60A5FA`, `500`: `#3B82F6`, `600`: `#2563EB`, `700`: `#1D4ED8`, `800`: `#1E40AF`, `900`: `#172554`.

### WCAG Contrast Guardrails
- **Dark Mode (Default)**: `#93C5FD` on `#090E1A` / `#172554` achieves `12.9:1` (AAA). Primary CTA buttons with `#93C5FD` background MUST use dark `#090E1A` (`--primary-foreground`) text.
- **Light Mode (Future Theme Parity)**: Never place `#93C5FD` text or `#93C5FD` + white-text buttons on `#FFFFFF` (`1.5:1` fail). Use `50–200` for backgrounds/borders, `600` (`#2563EB`) for primary white-text CTAs, and `900` (`#172554`) for text.

### Midnight Ice Tokens (`.dark` / `:root`)
| Token | Value | Usage |
|---|---|---|
| `--background` | `#090E1A` | Main workspace canvas |
| `--sidebar` | `#060A14` | `56px` Project Rail & embedded terminal wells |
| `--card` | `#0F172A` | Elevated panels & cards |
| `--border` | `#1E293B` | `1px` structural hairline borders |
| `--primary` | `#93C5FD` | Active tool tab, primary CTA, focus highlight |
| `--primary-foreground` | `#090E1A` | Text/icon inside `--primary` surfaces |
| `--muted-foreground` | `#94A3B8` | Secondary labels, timestamps, metadata |
| `--status-emerald` | `#34D399` | Healthy containers, online VPS, active agents |
| `--status-amber` | `#FBBF24` | Warnings, idle/elevated latency states |
| `--destructive` | `#F87171` | Errors & stopped/failed states |

---

## 4. Brand Mark & UI Layout Blueprint (Project-Centric Isolated Workspace)

- **Brand Mark (Concept 2 — Standalone Chamfered Terminal Mark)**: Chamfered Midnight Ice (`#090E1A` → `#0F172A`) terminal frame without outer ring, luminous Baby Blue (`#DBEAFE` → `#93C5FD` → `#3B82F6`) `>_` prompt glyph, and subtle `#34D399` emerald status indicator (`./build/appicon.png`, `./frontend/src/assets/brand/devtool-logo.svg`, `./frontend/public/favicon*`).
- **Frameless Wails v3 Shell**: Window background RGB `(9, 14, 26)` matching `#090E1A`, top `44px` (`h-11`) draggable header (`--wails-draggable: drag`).
- **Collapsible & Resizable Workstation Sidebar (`200px`–`360px`, default `240px` open ↔ `0px` closed, `#060A14`)**:
  - Top `44px` (`h-11`) brand cell aligned flush with the main header seam, displaying the Terminal Mark logo, `DevTool` wordmark, and collapse toggle (`Ctrl+B`, width and open state persisted in `localStorage`, double-click right edge handle to reset).
  - **Projects** group (`DT`, `SH`, `WB`, `+` add project) with Filter & Sort popover (default: `Recently updated`), pinnable project rows, git branch, and active services ratio.
  - **Services** group anchored at the bottom with collapsible **Database** (`PostgreSQL`, `MySQL`, `Redis`) plus standalone shared services (`RustFS`, `Meilisearch`, `OTEL`), each with a `⚙` Container Config button and live power toggle.
- **Option 2 Service Workspace (`service-detail` mode)**:
  - Clicking a service opens its dedicated IDE-style page with top control header (`Status`, `Restart`, `Start`/`Stop`, `Open ↗`) and underline tabs (`Web UI` / `Overview` | `Config` | `Inspect`).
  - Clicking `⚙` opens the `Config` tab directly to edit Docker/Podman image, host IP/port mappings, secret-masked env vars, volume mounts, memory limit, and live `docker`/`podman run` preview.
  - Docked collapsible bottom drawer provides `Logs (<container>)` and interactive `Container Shell` (`status`, `ports`, `env`).
- **Project Context Header (`h-11` / `44px`)**:
  - Left: Persistent Left Sidebar open button + compact brand icon (only when sidebar is collapsed), active project name, Git branch pill, clickable local domain pill (`https://*.test`).
  - Center: Recessed segmented tool mode switcher (`Workspace` | `Services` | `DB / DSN` | `VPS / SSH` | `Logs`).
  - Right: `⌘K` search trigger, Right Inspector toggle (`Ctrl+I`), Notification Bell popover, Settings button (`Ctrl+,`), and frameless window controls (`Minimize`, `Maximize`, `Close`).
- **Workspace Cockpit (`Workspace` mode — Default)**:
  - **Top Telemetry Ribbon**: Compact 4-card strip summarizing Local Stack runtime/count, active AI Agent count, Linked VPS online/tunnels, and clickable Local Route.
  - **Left Column (`lg:col-span-8`)**: Full-height **AI Agents & Persistent Tmux Terminals** console + expandable `devtool-cli` shell pane + docked Baby Blue prompt composer (`@file`, `@logs`, `@dsn`, `@vps` context chips + `Send ↵`).
  - **Right Column (`lg:col-span-4`)**:
    - **Project Local Stack**: Runtime, database, cache, and TLS toggles + full-width `Send Logs to Agent` action.
    - **Linked VPS & Deploy**: Attached SSH servers with live latency, `SSH` command trigger, and `Tunnel` toggle.
- **Full-Width Bottom Workstation Status Bar (`h-7` / `28px`, `#060A14`)**: Spans the entire window width with a clean left hardware summary trigger (`CPU Cores • RAM`, opening a detailed Device & Runtime Status dropdown with OS/Arch, Hostname, Container Engine, SQLite WAL, and Go/Wails runtime) and right build metadata (`version • buildDate • hash`).
- **Optional Right Inspector (`RightSidebar`)**: Hidden by default; toggleable via header button, `Ctrl+I`, or `Ctrl+K` (`Toggle Right Inspector`) strictly below the `44px` header.
