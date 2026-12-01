# Ngăn Xếp Công Nghệ (Tech Stack)

Dự án **DevTool** được xây dựng dựa trên sự kết hợp giữa các công nghệ backend hiện đại của Go và frontend tân tiến nhất của hệ sinh thái Vue.

---

## 1. Bảng Tổng Hợp Công Nghệ

| Thành phần | Công nghệ | Phiên bản | Vai trò & Mục đích sử dụng |
|---|---|---|---|
| **Desktop Framework** | **Wails v3** | `v3.1.0` | Đóng gói ứng dụng desktop native đa nền tảng (Linux, macOS, Windows), nhúng backend Go và frontend SPA thành 1 file binary duy nhất (~25MB) |
| **Backend Runtime** | **Go (Golang)** | `1.27+` | Ngôn ngữ lập trình backend hiệu năng cao, quản trị tiến trình PTY, kết nối mạng và I/O |
| **Database Engine** | **SQLite (Pure Go)** | `modernc.org/sqlite` | Cơ sở dữ liệu nhúng, 100% Pure Go (Zero CGO), không cần cài đặt C toolchain khi build hoặc phân phối đa nền tảng |
| **SQL Compiler** | **sqlc** | `v1.31.1` | Biên dịch các câu truy vấn SQL thuần thành mã nguồn Go type-safe với `Querier` interface |
| **Database Migration** | **Goose v3** | `v3.29.0` | Quản lý migration phiên bản schema cơ sở dữ liệu, nhúng trực tiếp qua `embed.FS` để tự động nâng cấp schema khi mở app |
| **Frontend Framework**| **Vue 3.6 (Vapor)** | `^3.6.0-rc.14` | Framework UI giao diện kích hoạt chế độ **Vapor Mode** (loại bỏ VDOM, thao tác trực tiếp DOM) |
| **Vite Compiler** | **@vitejs/plugin-vue** | `^6.0.10` | Plugin Vite biên dịch Vue SFC với cấu hình `vapor: true` toàn cục |
| **Styling** | **Tailwind CSS v4** | `^4.3.4` | Framework CSS thế hệ mới nhất với `@tailwindcss/vite`, cấu trúc CSS-first |
| **UI Components** | **shadcn-vue** | `2.9.0` | Thư viện UI components xây dựng trên **Reka UI** primitives (chuẩn WAI-ARIA) |
| **Toast Engine** | **vue-sonner** | `2.0.9` | Hệ thống thông báo Toast hiển thị ở góc dưới bên phải (`bottom-right`) |
| **Package Manager** | **pnpm** | `11.25.0` | Trình quản lý gói Node.js tốc độ cao, tiết kiệm dung lượng đĩa qua cơ chế hardlink |
| **Distributed Tracing** | **OpenTelemetry SDK** | `v1.47.0` | Chuẩn thu thập traces mở (OTLP), theo dõi độ trễ bridge IPC calls và database operations |
| **Trace Collector & UI**| **Jaeger All-in-One** | `latest` | Collector & Web UI hiển thị waterfall trace latency, khởi chạy qua Docker Compose |
| **Continuous Profiler** | **Grafana Pyroscope** | `latest` | Tự động ghi nhận và trực quan hóa Flamegraphs CPU, RAM, Goroutines theo thời gian thực |
| **Ad-hoc Profiler** | **net/http/pprof** | Go Stdlib | Đo đạc chuyên sâu CPU và Heap trực tiếp trên tiến trình đang chạy (`127.0.0.1:6060`) |

---

## 2. Chi Tiết Các Công Nghệ Cốt Lõi

### A. Wails v3 (Desktop Framework)
- **Ưu điểm so với Electron / Tauri:**
  - Kích thước file thực thi nhỏ gọn (~25MB so với 150MB+ của Electron).
  - Tận dụng Webview native có sẵn của hệ điều hành (WebKitGTK trên Linux, WebKit trên macOS, WebView2 trên Windows) mà không cần đóng gói kèm trình duyệt Chromium nặng nề.
  - Bộ sinh mã tự động (**Wails Bindings**): Lệnh `wails3 generate bindings -ts` quét toàn bộ service Go và sinh ra các module TypeScript type-safe tương ứng tại `frontend/bindings/`.
- **Cấu hình cửa sổ:**
  - Kích hoạt `Frameless: true` để tạo giao diện borderless hiện đại, thanh thoát.
  - Sử dụng biến CSS `--wails-draggable: drag` tại khu vực thanh tab để người dùng có thể nhấp chuột và kéo thả di chuyển cửa sổ ứng dụng trên màn hình.

### B. SQLite + sqlc + Goose v3 (Local Persistence)
- **Pure-Go Driver (`modernc.org/sqlite`):**
  - Khắc phục triệt để nhược điểm của `mattn/go-sqlite3` vốn đòi hỏi gcc / CGO phức tạp khi cross-compile giữa Linux, macOS và Windows.
  - Tốc độ truy vấn SQLite cục bộ đạt dưới 1ms cho hầu hết các tác vụ đọc/ghi metadata.
- **Tự động áp dụng Migrations (Zero-Config DB):**
  - Toàn bộ file migration trong `migrations/*.sql` được nhúng thẳng vào binary thông qua Go `embed.FS`.
  - Khi người dùng khởi chạy DevTool, hàm `database.InitDB` sẽ tự động tạo thư mục `~/.devtool/`, khởi tạo `devtool.db` và chạy `goose.Up` nâng cấp schema lên phiên bản mới nhất mà không yêu cầu thao tác thủ công từ lập trình viên.

### C. Vue 3.6 Vapor Mode (Ultra-Fast Frontend)
- **Cơ chế Vapor:**
  - Không tạo cây Virtual DOM, không tốn chi phí diffing VDOM mỗi lần reactive state thay đổi.
  - Thay vào đó, compiler sinh ra mã JavaScript thao tác trực tiếp trên các node DOM cụ thể thông qua tín hiệu reactive (Signals / Ref).
  - Kết quả: Tốc độ phản hồi đạt mức tức thì, mức chiếm dụng bộ nhớ RAM của frontend giảm từ 40-60% so với Vue 3 VDOM thông thường.
- **Tương thích TypeScript Tooling:**
  - Kích hoạt `vapor: true` tại `vite.config.ts` để Vite compiler xử lý toàn bộ các component `<script setup lang="ts">`.
  - Đảm bảo lệnh kiểm tra tĩnh `vue-tsc --noEmit` và IDE Volar hoạt động trơn tru với 0 lỗi cảnh báo cú pháp.

### D. Tailwind CSS v4 & shadcn-vue
- **Tailwind v4 tokens:** Khai báo trực tiếp trong `frontend/src/style.css` thông qua `@import "tailwindcss";`, `@layer base` và khối `@theme`.
- **shadcn-vue:** Tích hợp đầy đủ các components (`Button`, `Card`, `Badge`, `Dialog`, `Tabs`, `Input`, `DropdownMenu`, `Sonner`,...) tuân thủ triệt để bảng màu tối (Dark Mode) dành cho giới lập trình viên và kỹ sư hệ thống.

### E. Quan Sát & Đo Lường Hiệu Năng (Observability & Profiling - Developer Only)
> [!NOTE]
> **Chỉ Dành Cho Nhà Phát Triển (Developer-Only):**
> Bộ công cụ telemetry (OpenTelemetry, Pyroscope, pprof) **chỉ phục vụ lập trình viên** trong quá trình đo lường latency, phân tích memory leak và tối ưu hóa hiệu năng ứng dụng. Trong các bản đóng gói phát hành cho người dùng cuối (End-User Production Build với `-tags production`), toàn bộ tính năng này **mặc định bị khóa hoàn toàn**, không mở bất kỳ cổng mạng nào và không thu thập bất kỳ dữ liệu nào.

- **OpenTelemetry Tracing:**
  - Tích hợp tại `internal/telemetry/telemetry.go` và bọc các tầng Wails Bridge (`internal/bridge/app_service.go`).
  - Gửi dữ liệu traces qua giao thức OTLP gRPC đến Jaeger (`127.0.0.1:4317`) với cơ chế fail-safe: nếu collector chưa chạy, ứng dụng vẫn vận hành mượt mà mà không bị block hay giật lag.
- **Grafana Pyroscope (Continuous Profiling):**
  - Chụp ảnh profiling liên tục (CPU, Alloc Space, Alloc Objects, Goroutines) gửi về Pyroscope Server (`http://127.0.0.1:4040`).
- **net/http/pprof Endpoint:**
  - Mở cổng nội bộ bảo mật (`127.0.0.1:6060`) chỉ lắng nghe trên localhost để lập trình viên có thể kết xuất flamegraph phân tích bottleneck tức thì bằng lệnh `go tool pprof`.
