# DevTool — Frontend Design System Contract (DESIGN.md)

## 1. Design Philosophy & Aesthetic
- **Developer-First Dense Workspace**: Information-rich, high density, dark-mode native interface designed for developers and DevOps engineers.
- **Instantaneous Feedback (Vue 3.6 Vapor)**: Direct DOM manipulation with zero VDOM overhead for fluid transitions, instant responsiveness, and minimal RAM footprint.
- **Consistent Visual Hierarchy**: Clear delineation between background, elevated cards (`bg-card`), interactive elements, and monospaced telemetry.

---

## 2. Typography & Fonts
- **Primary Interface Font**: `Geist`, `ui-sans-serif`, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto.
- **Monospaced Font (Data & Terminals)**: `ui-monospace`, `SFMono-Regular`, Menlo, Monaco, Consolas, "Liberation Mono", monospace.
  - Used for: CLI commands, DSN strings, IP addresses, ports, file paths, and status chips.

---

## 3. Color Tokens & Theming (Tailwind CSS v4)

Tailwind v4 tokens are declared in `frontend/src/style.css` via CSS variables:

| Token | HSL / Value | Usage |
|---|---|---|
| `--background` | `224 71% 4%` | Root workspace background (deep midnight) |
| `--card` | `224 71% 4%` / elevated `0.7` | Surface cards & panels |
| `--border` | `216 34% 17%` | Subtle borders separating cards & sections |
| `--primary` | `217.2 91.2% 59.8%` | Brand blue for active states, CTA buttons |
| `--muted-foreground` | `215.4 16.3% 56.9%` | Secondary labels, descriptions, and hints |
| `--destructive` | `0 62.8% 30.6%` | Deletion, stopped status, connection failure |
| Emerald / Success | `emerald-400 / 500` | Running agents, active services, online servers |

---

## 4. Component Standards (shadcn-vue & Reka UI)
- **Buttons (`Button`)**: Standard sizes `sm` (32px), `default` (36px), `lg` (40px). Primary for action completion, `outline` for secondary actions, `ghost` for icon buttons.
- **Badges (`Badge`)**: Monospaced status indicators (`default`, `secondary`, `destructive`, `outline`).
- **Cards (`Card`)**: Rounded corners (`rounded-xl`), subtle borders (`border-border`), containing header with icon, title, description, and action footer.
- **Dialogs (`Dialog`)**: Modal overlays with backdrop blur for registering agents, services, domains, and servers.
- **Tabs (`Tabs`)**: Segmented pill controls for top-level module switching.

---

## 5. UI Layout Blueprint (3-Column Frameless Architecture)

- **Native Frame Removal**: Wails v3 window uses `Frameless: true` and `--wails-draggable: drag` for a modern, seamless borderless desktop surface.
- **Left Sidebar (`h-screen`, collapsible `w-64` / `w-16`)**:
  - **Top**: Brand icon "LD", application title, toggle collapse/expand button.
  - **Body**: Real-time global search input (`Ctrl+K`), grouped navigation items (`Workstation`, `Networking & Infra`, `System`) with icons.
  - **Bottom**: SQLite WAL live status chip with pulsing activity indicator.
- **Container Page (`flex-1 h-screen flex flex-col min-w-0`)**:
  - **Header (Browser-Style Tabs Bar)**:
    - Multi-tab strip (defaulting to 1 "Dashboard" tab).
    - Dynamic tab creation when clicking sidebar items or "+" button.
    - Tab close button (`X`) with smooth active tab auto-fallback.
    - Draggable window titlebar area with custom Minimize, Maximize, and Close controls.
    - Inspector toggle button for Right Sidebar.
  - **Body**: Active tab component viewport with persistent keep-alive state.
  - **Full-Width Workspace Views (No Artificial Max-Width)**: All workspace tab views (Dashboard, Settings, Agents, Services, Domains, DSN, Servers) MUST utilize 100% full width (`w-full`) of the container viewport. Never apply `max-w-*` constraints (such as `max-w-6xl`, `max-w-5xl`) or horizontal auto-margins (`mx-auto`) to workspace tab pages, ensuring high density and responsive layouts utilize the user's entire screen surface. (Dialog modals such as `GlobalSearchDialog` retain standard dialog widths).
- **Right Sidebar / Inspector (`h-screen`, collapsible `w-80`)**:
  - Drawer/sheet style panel displaying live hardware telemetry (CPU, Memory, OS), quick DSN connection snippets, and zero-cloud privacy indicators.
- **Toast Notifications (`vue-sonner`)**:
  - Positioned at `bottom-right` with dark mode theme and rich color accents for all CRUD operations and copy-to-clipboard actions.
