# Kiến Trúc Hệ Thống (Architecture)

## 1. Triết Lý Thiết Kế: Zero-Cloud & Local-First

**DevTool** là một Desktop Control Center hoạt động hoàn toàn cục bộ trên máy trạm của lập trình viên (Developer & DevOps Workstation). Toàn bộ dữ liệu cấu hình, danh sách agent, dịch vụ nội bộ, chuỗi kết nối DSN nhạy cảm và thông tin VPS/server đều được lưu trữ trực tiếp trong cơ sở dữ liệu SQLite cục bộ tại thư mục người dùng (`~/.devtool/devtool.db`).

Ứng dụng không yêu cầu bất kỳ tài khoản đám mây hay máy chủ VPS trung gian nào để vận hành.

---

## 2. Mô Hình Clean Architecture & Phân Tách Ranh Giới (DIP)

Dự án áp dụng chặt chẽ nguyên lý **Dependency Inversion Principle (DIP)**:

```text
┌────────────────────────────────────────────────────────┐
│                   Vue 3.6 Vapor Frontend               │
└───────────────────────────┬────────────────────────────┘
                            │ Wails v3 IPC (RPC Bindings)
┌───────────────────────────▼────────────────────────────┐
│         Wails Bridge Handler (internal/bridge)         │
│          Phụ thuộc DUY NHẤT vào Service Interfaces     │
└───────────────────────────┬────────────────────────────┘
                            │ Service Interfaces
┌───────────────────────────▼────────────────────────────┐
│             Business Logic (internal/service)          │
│       Khai báo Consumer-Side Repository Interfaces     │
└───────────────────────────┬────────────────────────────┘
                            │ Repository Interfaces
┌───────────────────────────▼────────────────────────────┐
│      SQLite Repository Adapter (internal/repository)   │
│             Hiện thực hoá qua internal/db.Querier      │
└───────────────────────────┬────────────────────────────┘
                            │ SQL Queries (sqlc)
┌───────────────────────────▼────────────────────────────┐
│       SQLite Engine + Goose Migrations (WAL Mode)      │
└────────────────────────────────────────────────────────┘
```

### Chi tiết các tầng trách nhiệm:

1. **Tầng Wails Bridge (`internal/bridge/`):**
   - File: `app_service.go`
   - Struct: `DevToolService`
   - Nhận vào các interface: `AgentService`, `DevOpsService`, `DomainService`, `DSNService`, `ServerService`, `SystemService`.
   - Tuyệt đối không import hoặc phụ thuộc trực tiếp vào các concrete struct của service layer.
   - Các phương thức exported của `DevToolService` được Wails v3 tự động biên dịch thành TypeScript client bindings tại `frontend/bindings/`.

2. **Tầng Business Service (`internal/service/`):**
   - File: `interfaces.go` & `services.go`
   - Định nghĩa consumer-side repository interfaces (`AgentRepository`, `DevOpsRepository`, `DomainRepository`, `DSNRepository`, `ServerRepository`).
   - Xử lý nghiệp vụ: kiểm tra tính hợp lệ, sinh ID ngẫu nhiên, thay đổi trạng thái (running, stopped, active, offline), kiểm tra kết nối mạng (TCP dial ping).

3. **Tầng Repository Adapter (`internal/repository/`):**
   - File: `sqlite_repository.go`
   - Struct: `SQLiteRepository`
   - Hiện thực hoá toàn bộ các consumer-side repository interfaces thông qua `internal/db.Querier` do `sqlc` sinh ra.

4. **Tầng Database & Persistence (`internal/database/` & `internal/db/`):**
   - File: `internal/database/database.go`
   - Sử dụng driver Pure-Go `modernc.org/sqlite` (không phụ thuộc CGO, tương thích chéo 100% Linux, macOS, Windows).
   - Thiết lập SQLite connection pool:
     - `journal_mode = WAL` (Write-Ahead Logging) cho phép nhiều luồng đọc đồng thời mà không nghẽn.
     - `busy_timeout = 5000ms`.
     - `SetMaxOpenConns(1)` để đảm bảo an toàn đơn ghi (single writer) của SQLite trong môi trường đa luồng desktop.
   - Tự động chạy Goose migrations từ embedded filesystem (`migrations.FS`).

---

## 3. Kiến Trúc Frontend (Vue 3.6 Vapor SPA)

Frontend nằm tại thư mục `frontend/` với các đặc điểm:

1. **Vapor Mode:**
   - Kích hoạt qua cấu hình Vite: `vue({ vapor: true })` trong `vite.config.ts`.
   - Biên dịch template Vue thành các thao tác DOM mệnh lệnh trực tiếp, không sử dụng Virtual DOM (VDOM), giảm thiểu tối đa RAM tiêu thụ và tăng tốc độ render.
2. **Hệ thống Design & Styling:**
   - Tailwind CSS v4 thông qua `@tailwindcss/vite` và CSS-first theme tokens tại `src/style.css`.
   - Thư viện linh kiện `shadcn-vue` kết hợp Reka UI primitives, hỗ trợ đầy đủ accessibility (WAI-ARIA).
3. **Cơ chế Đa Tab Kiểu Trình Duyệt:**
   - Phân tách độc lập giữa danh mục điều hướng (Left Sidebar) và không gian làm việc đa tab (Container Page).
   - Hỗ trợ mở song song nhiều tab làm việc, đóng tab linh hoạt, và cache trạng thái qua `<KeepAlive>`.
