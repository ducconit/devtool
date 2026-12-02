# DevTool

<div align="center">
  <img src="./docs/og-image.png" alt="DevTool — Cross-Platform CLI &amp; Desktop Workstation Control Center" width="100%" />
</div>

<br />

<div align="center">
  <img src="./build/appicon.png" width="96" height="96" alt="DevTool Logo" />
  <h3>Cross-Platform CLI &amp; Desktop Workstation Control Center for Developers</h3>
</div>

**DevTool** là bộ công cụ **CLI + Desktop App** đa nền tảng (Linux, macOS, Windows) dành cho Developers và DevOps Engineers, chia sẻ chung một lõi Go và cơ sở dữ liệu SQLite cục bộ (`~/.devtool/devtool.db`, WAL mode).

---

## Định Hướng Tính Năng (3 Trụ Cột Chính)

- **Local Environment Manager (kiểu Lerd):** Quản lý dịch vụ DevOps nội bộ (Docker/Podman, DB, Queue), ánh xạ tên miền local, TLS và cấu hình kết nối DSN.
- **VPS & Remote SSH Manager (kiểu Termius / UniTerm):** Quản lý danh sách server/VPS, thông tin xác thực SSH, kiểm tra kết nối và thao tác nhanh từ cả CLI lẫn Desktop.
- **AI Agent & Harness Integration (kiểu Orca / T3):** Điều phối và theo dõi các terminal AI coding agents ngay trên máy trạm cá nhân mà không phụ thuộc cloud trung gian.

---

## Ngăn Xếp Công Nghệ (Tech Stack)

- **Desktop Framework:** [Wails v3](https://v3.wails.io/) (`v3.1.0`)
- **Backend & CLI:** Go 1.27+, Pure-Go SQLite (`modernc.org/sqlite`), `sqlc`, `goose` v3
- **Frontend:** Vue 3.5+, TypeScript, Vite, Tailwind CSS v4, `shadcn-vue` (`reka-ui`), `vue-sonner`
- **Package Manager:** `pnpm` (Node.js >= 26)

---

## Khởi Chạy Nhanh

### 1. Thiết lập môi trường & dependencies
```bash
make deps
# hoặc: go mod tidy && cd frontend && pnpm install
```

### 2. Cấu hình môi trường (tùy chọn)
```bash
cp .env.example .env
```

### 3. Chạy Desktop App (Live reload)
```bash
make dev
# hoặc: task dev / wails3 dev -config ./build/config.yml
```

### 4. Build & chạy CLI (`devtool-cli`)
```bash
make build-cli
./bin/devtool-cli help
./bin/devtool-cli status --json
```

### 5. Đóng gói Desktop Binary độc lập
```bash
make build
# File thực thi tại: bin/devtool
```

---

## Tài Liệu Chi Tiết (`./docs/`)

- [Tài Liệu Tổng Quan](./docs/README.md)
- [Kiến Trúc Hệ Thống](./docs/architecture.md)
- [Ngăn Xếp Công Nghệ](./docs/tech_stack.md)
- [Danh Mục Tính Năng](./docs/features.md)
- [Luồng Trải Nghiệm Người Dùng](./docs/user_flow.md)
- [Hướng Dẫn Phát Triển & Testing](./docs/development_guide.md)
- [Quy Chuẩn Thiết Kế Giao Diện](./DESIGN.md)
- [Hướng Dẫn Dành Cho AI Coding Agents](./AGENTS.md)
