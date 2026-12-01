# Hướng Dẫn Phát Triển & Vận Hành (Development Guide)

Tài liệu này cung cấp hướng dẫn từng bước cho lập trình viên khi tham gia phát triển, mở rộng tính năng và biên dịch dự án **DevTool**.

---

## 1. Yêu Cầu Môi Trường (Prerequisites)

Để phát triển dự án, máy tính của bạn cần cài đặt sẵn các công cụ sau:

- **Go:** `1.27` trở lên (`go version`)
- **Node.js & pnpm:** Node `20+`, pnpm `10+` hoặc `11+` (`pnpm -v`)
- **Wails v3 CLI:** `v3.1.0` (`wails3 version`)
- **sqlc:** `v1.31` trở lên (`sqlc version`)
- **goose:** `v3.27` trở lên (`goose -version`)
- **Task runner (tuỳ chọn):** `task` hoặc dùng trực tiếp `wails3 task`

---

## 2. Khởi Tạo Môi Trường Lần Đầu (Initial Setup)

Chạy lệnh cài đặt toàn bộ dependencies cho cả Go backend và Vue frontend:

```bash
# Cài đặt tự động bằng Taskfile
task deps

# Hoặc cài đặt thủ công:
go mod tidy
cd frontend && pnpm install
```

---

## 3. Chế Độ Phát Triển (Development Mode)

### A. Chạy đầy đủ ứng dụng Desktop với Hot-Reload
Lệnh này sẽ khởi động đồng thời Vite dev server của frontend và watcher của backend Go:

```bash
task dev
# hoặc
wails3 dev -config ./build/config.yml
```
*Khi bạn chỉnh sửa mã nguồn Go hoặc Vue, ứng dụng sẽ tự động tải lại mà không cần khởi động lại thủ công.*

### B. Chỉ chạy riêng Frontend Dev Server (trên trình duyệt)
Nếu bạn chỉ muốn thiết kế giao diện:

```bash
task pnpm:dev
# hoặc
cd frontend && pnpm run dev
```

---

## 4. Quy Trình Sinh Mã Tự Động (Code Generation)

Dự án áp dụng 2 cơ chế sinh mã nghiêm ngặt:

### A. Sinh mã TypeScript Client Bindings từ Go Services
Mỗi khi bạn thêm mới hoặc sửa đổi các hàm trong `internal/bridge/app_service.go`, hãy chạy lệnh sau để Wails sinh lại các interface TypeScript:

```bash
task bindings:generate
# hoặc
wails3 generate bindings -ts
```
*File kết quả sẽ được cập nhật tại `frontend/bindings/`.*

### B. Biên dịch câu truy vấn SQL với `sqlc`
Mỗi khi bạn bổ sung bảng trong `migrations/*.sql` hoặc viết thêm query trong `queries/devtool.sql`:

```bash
task sqlc:generate
# hoặc
sqlc generate
```
*File kết quả sẽ được cập nhật tự động tại `internal/db/` với đầy đủ Querier interface và models.*

---

## 5. Kiểm Thử & Đảm Bảo Chất Lượng (Testing & QA)

Dự án áp dụng triệt để chiến lược kiểm thử đa tầng: **Go Backend Unit Tests (với DB phân lập ngẫu nhiên)** và **Playwright Frontend E2E Tests**.

### A. Nguyên Tắc Phân Lập Database Khi Test
- **Tuyệt đối không đụng đến DB thật:** Toàn bộ test của Go sử dụng helper `testutil.SetupTestDB(t)` để sinh một file SQLite với tên ngẫu nhiên (ví dụ `test_devtool_<random_hex>.db`) trong thư mục tạm `t.TempDir()`.
- **Tự động dọn dẹp:** Sau khi bài test kết thúc (PASS hoặc FAIL), hàm `t.Cleanup()` sẽ tự động đóng kết nối và xóa sạch các file `.db`, `.db-shm`, `.db-wal`.

```bash
# 1. Chạy toàn bộ Unit Tests của Go (kèm dọn dẹp DB tự động)
task test
# hoặc: go test -v ./...

# 2. Chạy Playwright End-to-End (E2E) Browser Tests
task test:e2e
# hoặc: cd frontend && pnpm run test:e2e

# 3. Chạy toàn bộ test suites (Go Unit Tests + Playwright E2E)
task test:all

# 4. Chạy kiểm tra kiểu tĩnh TypeScript cho toàn bộ components
task typecheck
# hoặc: cd frontend && pnpm run typecheck

# 5. Chạy build kiểm thử frontend production
task pnpm:build

# 6. Kiểm tra tĩnh mã nguồn Go
go vet ./...
```

---

## 6. Đóng Gói Binary Desktop Hoàn Chỉnh (Production Build)

Khi đóng gói phiên bản phát hành, toàn bộ tài nguyên tĩnh (HTML/CSS/JS) của frontend và các file schema migration sẽ được nhúng trực tiếp vào file thực thi nhị phân của Go:

```bash
# Biên dịch qua Taskfile
task build

# Hoặc biên dịch trực tiếp bằng go build
go build -v -o bin/devtool .
```
File thực thi cuối cùng sẽ nằm tại: `bin/devtool` (kích thước ~25MB).

---

## 7. Quản Trị Cơ Sở Dữ Liệu SQLite (Goose Migrations)

Theo mặc định, ứng dụng sẽ tự động áp dụng các migration khi khởi động thông qua `internal/database/database.go`. Nếu bạn muốn kiểm tra hoặc chạy migration thủ công:

```bash
# Kiểm tra trạng thái các migration đã áp dụng
task migrate:status

# Chạy migration nâng cấp schema
task migrate:up
```
File database thực tế của người dùng nằm tại: `~/.devtool/devtool.db`.

---

## 8. Đo Lường Hiệu Năng & Tracing (Performance & Observability)

DevTool tích hợp sẵn bộ công cụ quan sát hiệu năng chuẩn công nghiệp kết hợp với Docker Compose:

> [!IMPORTANT]
> **Chỉ Phục Vụ Developer & Tắt Tuyệt Đối Với End-User (Developer-Only / Privacy by Default):**
> Telemetry chỉ phục vụ nhà phát triển nhằm đo lường latency, tìm bottleneck và tối ưu hóa hiệu năng ứng dụng.
> - **Đối với End-User (Bản build phát hành với `-tags production`):** Tính năng này **mặc định bị khóa cứng 100%**, không mở cổng mạng, không thu thập và không gửi bất kỳ dữ liệu nào ra bên ngoài.
> - **Đối với Developer (Bản dev):** Mặc định vẫn là `false` (tắt). Chỉ khi developer chủ động bật qua các biến môi trường có tiền tố `DEVTOOL_`, hệ thống mới bắt đầu thu thập.

### A. Bật / Tắt Thu Thập Bằng Biến Môi Trường `DEVTOOL_`
Bạn có thể bật toàn bộ hoặc từng phần khi cần debug hoặc phân tích hiệu năng:

| Biến môi trường | Giá trị | Ý nghĩa |
| :--- | :--- | :--- |
| `DEVTOOL_TELEMETRY_ENABLED` | `true` / `false` *(Mặc định: `false`)* | Công tắc tổng: Bật hoặc tắt toàn bộ (Tracing + Profiling + Pprof) |
| `DEVTOOL_ENABLE_TRACING` | `true` / `false` *(Mặc định: `false`)* | Bật riêng gửi OTLP Traces sang Jaeger (`127.0.0.1:4317`) |
| `DEVTOOL_ENABLE_PROFILING` | `true` / `false` *(Mặc định: `false`)* | Bật riêng gửi Flamegraph CPU/RAM sang Pyroscope (`:4040`) |
| `DEVTOOL_ENABLE_PPROF` | `true` / `false` *(Mặc định: `false`)* | Bật riêng mở endpoint pprof trên localhost (`127.0.0.1:6060`) |

```bash
# Ví dụ 1: Bật toàn bộ tính năng quan sát khi phát triển:
DEVTOOL_TELEMETRY_ENABLED=true task dev

# Ví dụ 2: Chỉ bật riêng pprof để đo memory/CPU bằng flamegraph:
DEVTOOL_ENABLE_PPROF=true task dev
```

### B. Khởi Động Bộ Thu Thập Telemetry (Jaeger & Pyroscope)
Sử dụng Docker Compose để bật Jaeger All-in-One và Grafana Pyroscope trên máy cá nhân:

```bash
# Khởi động dịch vụ trong nền
task telemetry:up
# hoặc: docker compose -f docker-compose.telemetry.yml up -d

# Xem trạng thái các container
task telemetry:status

# Tắt dịch vụ khi không sử dụng
task telemetry:down
```

### C. Địa Chỉ Web UI & Cổng Thu Thập
- **Jaeger Web UI (Tracing):** `http://localhost:16686` (OTLP gRPC: `127.0.0.1:4317`, OTLP HTTP: `127.0.0.1:4318`)
- **Pyroscope Web UI (Flamegraphs):** `http://localhost:4040`
- **Pprof Endpoint (Go Stdlib):** `http://127.0.0.1:6060/debug/pprof/` *(chỉ mở khi `DEVTOOL_ENABLE_PPROF=true`)*

### D. Phân Tích Hiệu Năng Chuyên Sâu với `pprof`
Khi ứng dụng đang chạy với `DEVTOOL_ENABLE_PPROF=true`, bạn có thể phân tích CPU hoặc Memory Leak bằng giao diện web Flamegraph trực quan:

```bash
# Đo CPU trong 10 giây và tự động mở trình duyệt xem Flamegraph
task pprof:web
# hoặc: go tool pprof -http=:8081 http://127.0.0.1:6060/debug/pprof/profile?seconds=10

# Phân tích cấp phát bộ nhớ RAM (Heap Allocation)
task pprof:heap
# hoặc: go tool pprof -http=:8081 http://127.0.0.1:6060/debug/pprof/heap
```

### E. Tuỳ Biến Cổng Host Khi Bị Trùng Lặp (Port Overrides)
Nếu máy tính của bạn đã có tiến trình khác chiếm dụng các cổng mặc định (`16686`, `4317`, `4318`, `4040`), bạn có thể dễ dàng override thông qua biến môi trường khi chạy Docker Compose và ứng dụng DevTool:

```bash
# Ví dụ: Chạy Jaeger UI ở port 26686, gRPC ở port 14317, Pyroscope ở port 14040
JAEGER_UI_PORT=26686 OTLP_GRPC_PORT=14317 PYROSCOPE_PORT=14040 task telemetry:up

# Chạy backend DevTool bật telemetry và trỏ đúng vào các cổng đã đổi
DEVTOOL_TELEMETRY_ENABLED=true DEVTOOL_OTLP_ENDPOINT=127.0.0.1:14317 DEVTOOL_PYROSCOPE_SERVER=http://127.0.0.1:14040 task dev
```

*(Ghi chú: Module `telemetry` được thiết kế fail-safe; nếu Docker Compose chưa bật, ứng dụng vẫn khởi động bình thường với 0 độ trễ).*
