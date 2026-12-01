# Tính Năng Hệ Thống (Features Catalog)

> [!NOTE]
> **Chiến lược triển khai cuốn chiếu (Step-by-step Implementation):**
> Nhằm đảm bảo mã nguồn gọn gàng, tránh chồng chéo logic và kiểm soát chặt chẽ chất lượng qua unit test/E2E test, các tính năng và trang con được triển khai lần lượt từng bước độc lập. Hiện tại khung sườn ứng dụng (3-column frameless layout, multi-tab browser, global search dialog, telemetry fail-safe) và Dashboard nền tảng đã sẵn sàng.

---

## 1. Phân Hệ Dashboard (Bàn Làm Việc Trung Tâm)

- **Mục đích:** Cung cấp cái nhìn toàn cảnh về tình trạng vận hành của máy trạm cá nhân ngay khi khởi động ứng dụng.
- **Thành phần hiển thị:**
  - **Banner Chào Mừng:** Thể hiện cam kết kiến trúc *100% Localhost • Zero-Cloud*.
  - **4 Thẻ Chỉ Số Đo Lường (KPIs):**
    - Tổng số Terminal Agent và số lượng agent đang chạy ngầm (`running`).
    - Tổng số dịch vụ DevOps cục bộ và số lượng dịch vụ đang hoạt động (`active`).
    - Số lượng Domain ánh xạ nội bộ và số lượng chuỗi DSN lưu trữ.
    - Số lượng máy chủ VPS / SSH Server quản lý.
  - **Điều hướng nhanh:** Nhấp chuột vào bất kỳ thẻ chỉ số nào sẽ tự động mở tab tương ứng trên thanh tab trình duyệt.

---

## 2. Phân Hệ Quản Lý Terminal Agents (Terminal Agents Manager)

- **Mục đích:** Theo dõi, quản trị vòng đời và cấu hình các trợ lý lập trình AI dòng lệnh (CLI AI Agents) chạy trực tiếp trên máy tính.
- **Tính năng chính:**
  - **Đăng ký Agent mới:**
    - Cung cấp sẵn các mẫu cấu hình nhanh (**Presets**): *Antigravity CLI*, *Claude Code*, *Aider Pair*, *OpenHands*.
    - Thiết lập tên định danh, câu lệnh thực thi dòng lệnh (`command`), và thư mục dự án (`work_dir`).
  - **Quản lý trạng thái:**
    - Nút **Start** (biểu tượng Play) chuyển trạng thái agent sang `running`.
    - Nút **Stop** (biểu tượng Square) chuyển trạng thái agent sang `stopped`.
    - Nút **Delete** (biểu tượng Trash) xóa vĩnh viễn cấu hình agent khỏi SQLite.
  - **Huy hiệu trạng thái trực quan:** `running` (xanh lá cây), `stopped` (xám), `error` (đỏ).

---

## 3. Phân Hệ Dịch Vụ DevOps Cục Bộ (DevOps Services Manager)

- **Mục đích:** Quản lý các dịch vụ nền, container Docker, proxy chuyển tiếp hoặc các tunnel (ngrok, Cloudflare Tunnel).
- **Tính năng chính:**
  - **Đăng ký dịch vụ:**
    - Khai báo tên dịch vụ (ví dụ: *PostgreSQL Main DB*, *Redis Cache*, *Mock Payment API*).
    - Phân loại: `docker`, `tunnel`, `proxy`, `process`.
    - Cổng mạng cục bộ (`port`) và đường dẫn mục tiêu (`target_url`).
  - **Bật/Tắt Dịch Vụ (Toggle Service):** 1 chạm chuyển đổi qua lại giữa trạng thái `active` và `stopped`.
  - **Hiển thị trực quan:** Cổng port in đậm kèm đường dẫn URL để lập trình viên kiểm tra nhanh.

---

## 4. Phân Hệ Tên Miền & DNS Cục Bộ (Domains & DNS Resolver)

- **Mục đích:** Ánh xạ các tên miền thử nghiệm nội bộ (`*.devtool.test`, `api.internal`) trỏ về `127.0.0.1` hoặc IP trong mạng LAN.
- **Tính năng chính:**
  - Thêm mới ánh xạ tên miền kèm địa chỉ IP đích.
  - Chọn nhà cung cấp định tuyến: `local`, `cloudflare`, `hosts`.
  - Bật/Tắt cờ hỗ trợ chứng chỉ bảo mật nội bộ `SSL Enabled`.
  - Danh sách thẻ Card hiển thị rõ ràng thông tin domain, IP và biểu tượng xác thực SSL.

---

## 5. Kho Khóa Kết Nối & DSN (DSN Vault)

- **Mục đích:** Lưu trữ tập trung và an toàn các chuỗi kết nối nhạy cảm (Database DSNs, API connection strings) trong SQLite cục bộ, bảo vệ quyền riêng tư tuyệt đối.
- **Tính năng chính:**
  - **Hỗ trợ đa dạng dịch vụ:** PostgreSQL, MySQL, Redis, SQLite, MongoDB, S3 Object Storage, RabbitMQ.
  - **Phân loại môi trường:** `local`, `staging`, `production`.
  - **Cơ chế che dấu bí mật (Masked DSN):** Chuỗi DSN trên giao diện được tự động làm mờ phần mật khẩu (`postgres://user:••••••••@127.0.0.1:5432/app`) để tránh lộ thông tin khi quay màn hình hoặc chia sẻ màn hình.
  - **Sao chép 1 chạm (One-Click Copy):** Nhấp nút "Copy DSN" để sao chép chuỗi kết nối gốc vào clipboard máy tính và hiển thị thông báo Toast xác nhận.

---

## 6. Phân Hệ Máy Chủ Từ Xa & VPS (VPS & Remote Servers)

- **Mục đích:** Quản lý thông tin kết nối SSH tới các máy chủ VPS, Cloud VM, Homelab mà không cần mở file cấu hình `~/.ssh/config` thủ công.
- **Tính năng chính:**
  - Lưu trữ thông tin host (IP/FQDN), cổng SSH (mặc định 22), tài khoản đăng nhập (`root`, `ubuntu`), loại xác thực (`ssh_key`, `agent`, `password`), và đường dẫn file private key (`~/.ssh/id_rsa`).
  - **Kiểm tra thông mạng tức thì (Test Reachability):**
    - Nhấp nút "Test Reachability", backend Go sẽ khởi tạo kết nối `net.Dialer` qua TCP timeout 2 giây tới cổng SSH của server.
    - Cập nhật trạng thái `online` (xanh) hoặc `offline` (đỏ) ngay lập tức và bắn Toast thông báo.
  - Hiển thị sẵn cú pháp lệnh SSH mẫu (`ssh user@host -p port`) để copy chạy trực tiếp trong terminal khi cần.

---

## 7. Phân Hệ Giám Sát & Thông Số Hệ Thống (System Overview & Inspector)

- **Mục đích:** Cung cấp thông số vận hành thực tế của máy trạm và ứng dụng.
- **Thông số hiển thị:**
  - **Hệ điều hành & Kiến trúc:** Linux / macOS / Windows (`amd64`, `arm64`).
  - **Số lõi CPU logic (Logical Cores).**
  - **Mức RAM cấp phát:** Bộ nhớ Heap của Go runtime và tổng RAM do hệ thống cấp.
  - **Phiên bản công nghệ:** Go version, Wails runtime v3.1, trạng thái SQLite WAL.

---

## 8. Tìm Kiếm Toàn Cục & Bảng Lệnh (Global Search & Command Palette Modal)

- **Mục đích:** Cung cấp trải nghiệm tìm kiếm và điều hướng nhanh chuẩn Command Center cho toàn bộ ứng dụng.
- **Kích hoạt:**
  - Nhấp chuột vào nút **Global Search** ở Left Sidebar (kể cả khi sidebar đang mở rộng hay thu gọn).
  - Nhấp chuột vào nút **Search** (`Ctrl K`) trên thanh tiêu đề Header.
  - Nhấn tổ hợp phím tắt toàn cục **`Ctrl + K`** (hoặc `Cmd + K` trên macOS).
- **Tính năng chính:**
  - **Lọc động thời gian thực (Real-time Filtering):** Tìm kiếm tức thì theo từ khóa, tên phân hệ, mô tả chức năng hoặc danh mục.
  - **Nhóm chức năng trực quan:**
    - **Navigation:** Mở nhanh các tab (Dashboard, Terminal Agents, DevOps Services, Domains, DSN Vault, VPS & Servers, System Specs).
    - **Quick Actions:** Thao tác tạo nhanh Agent mới, đăng ký Docker Service, thêm Domain Route, toggle Right Inspector hoặc Left Sidebar.
    - **Observability (Dev Mode):** Mở nhanh giao diện Jaeger Tracing (`:16686`) hoặc Pyroscope Profiling (`:4040`) trên trình duyệt.
  - **Hỗ trợ bàn phím chuyên nghiệp:** Phím mũi tên `↑` `↓` để chuyển vùng chọn, `Enter` để thực thi/mở tab, `Esc` để đóng modal.
