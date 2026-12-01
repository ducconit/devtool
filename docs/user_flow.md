# Luồng Trải Nghiệm Người Dùng (User Flow & Layout Mechanics)

Tài liệu này mô tả chi tiết kiến trúc giao diện 3 cột, luồng tương tác, hành vi cửa sổ frameless và hệ thống phản hồi người dùng trong **DevTool**.

---

## 1. Sơ Đồ Khung Giao Diện 3 Cột (3-Column Frameless Layout)

```text
┌─────────────────┬─────────────────────────────────────────────────────────┬──────────────────────┐
│  LEFT SIDEBAR   │                   CONTAINER PAGE                        │    RIGHT SIDEBAR     │
│  (Cao 100vh)    │                   (Cao 100vh)                           │  INSPECTOR (100vh)   │
├─────────────────┼─────────────────────────────────────────────────────────┼──────────────────────┤
│ [LD] DevTool ◂ │ [🏠 Dashboard] [🤖 Agents ×] [+]             [Inspect] ─ □ ✕ │ [Activity]       [✕] │
├─────────────────┼─────────────────────────────────────────────────────────┼──────────────────────┤
│ 🔍 Global Search│                                                         │ 📊 Live Telemetry    │
│                 │                                                         │   • 16 CPU Cores     │
│ 📁 WORKSTATION  │                                                         │   • 32 MB RAM Alloc  │
│  • Dashboard    │                   NỘI DUNG TAB ACTIVE                   │                      │
│  • Agents       │              (Giữ trạng thái qua KeepAlive)             │ 🔑 Quick DSN         │
│  • DevOps       │                                                         │   • Local Postgres   │
│                 │                                                         │   • Local Redis      │
│ 🌐 INFRA        │                                                         │                      │
│  • Domains      │                                                         │ 🛡️ Zero-Cloud Shield │
│  • DSN Vault    │                                                         │   100% Offline       │
│  • Servers      │                                                         │                      │
│                 │                                                         │                      │
│ 💻 SYSTEM       │                                                         │                      │
│  • Specs        │                                                         │                      │
├─────────────────┼─────────────────────────────────────────────────────────┤                      │
│ 🟢 SQLite (WAL) │                                           [Toast Notice]│                      │
└─────────────────┴─────────────────────────────────────────────────────────┴──────────────────────┘
```

---

## 2. Chi Tiết Hành Vi Từng Phân Vùng

### Cột 1: Left Sidebar (Thanh Điều Hướng Trái)
- **Chiều cao:** Cao trọn vẹn màn hình (`h-screen`).
- **Khả năng co giãn (Collapsible):**
  - Mở rộng (`w-64`): Hiển thị đầy đủ logo, nhãn tên, ô tìm kiếm và các mục có tên.
  - Thu gọn (`w-16`): Chỉ hiển thị icon để tối đa hóa không gian làm việc cho container chính. Nhấp nút toggle tại góc trên để chuyển đổi qua lại.
- **Tìm kiếm toàn cục & Bảng lệnh (Global Search & Command Palette):**
  - Nhấp vào mục Global Search (hoặc nút kính lúp khi thu gọn sidebar), nhấp nút Search trên Header, hoặc nhấn **`Ctrl+K`** (hay `Cmd+K` trên macOS) từ bất kỳ đâu sẽ mở **Global Search Dialog Modal**.
  - Cho phép tìm kiếm tức thì theo từ khóa, điều hướng giữa 7 tab trình duyệt, kích hoạt thao tác nhanh (Quick Actions) và điều khiển giao diện mà không cần rời tay khỏi bàn phím.
- **Phân nhóm điều hướng (Grouped Navigation):**
  - **Workstation:** Dashboard, Terminal Agents, DevOps Services.
  - **Networking & Infra:** Domains & DNS, DSN Vault, VPS & Servers.
  - **System:** System Specs.
- **Đèn hiệu SQLite WAL:** Góc dưới hiển thị trạng thái kết nối cơ sở dữ liệu nội bộ với chấm tròn xanh phát sáng.

### Cột 2: Container Page (Không Gian Làm Việc Trung Tâm)
- **Header (Thanh Tab Kiểu Trình Duyệt):**
  - **Tab mặc định:** Khi ứng dụng khởi chạy, tự động mở sẵn tab **Dashboard**. Tab này là tab gốc (không hiển thị nút đóng).
  - **Tương tác mở tab:**
    - Khi người dùng nhấp vào bất kỳ mục nào ở Left Sidebar:
      - Nếu tab đó đã mở trước đó: Tự động chuyển tiêu điểm (focus/switch) sang tab đó.
      - Nếu tab đó chưa mở: Tự động tạo và chèn thêm một tab mới vào thanh tab và kích hoạt ngay.
    - Nhấp nút `+` để mở nhanh tab làm việc mới.
  - **Đóng tab:**
    - Mỗi tab phụ đều có nút `X`. Khi đóng tab đang active, hệ thống tự động chuyển tiêu điểm về tab liền kề phía trước.
    - Nếu người dùng đóng toàn bộ các tab, tab **Dashboard** sẽ tự động được phục hồi.
  - **Kéo thả cửa sổ (Frameless Drag Area):**
    - Khoảng trống trên thanh header được gắn cờ `--wails-draggable: drag`, cho phép nhấp giữ chuột và kéo di chuyển cửa sổ ứng dụng trên màn hình máy tính.
  - **Bộ nút điều khiển cửa sổ (Window Controls):**
    - Nút thu nhỏ cửa sổ xuống thanh taskbar (`—`).
    - Nút phóng to / phục hồi kích thước cửa sổ (`□`).
    - Nút đóng ứng dụng (`✕`).
- **Body Content:**
  - Hiển thị component view tương ứng với tab đang active.
  - Được bọc trong thẻ `<KeepAlive>`, đảm bảo khi bạn chuyển tab sang làm việc với DevOps rồi quay lại Terminal Agents, các form nhập liệu và trạng thái trang vẫn được bảo toàn nguyên vẹn mà không bị reload.

### Cột 3: Right Sidebar (Inspector & Live Monitor)
- **Chiều cao:** Cao trọn vẹn màn hình (`h-screen`).
- **Đặc tính:** Dạng drawer / sheet bên phải, có thể đóng/mở mượt mà bằng nút **Inspector** trên thanh tab hoặc nút đóng `PanelRightClose`.
- **Nội dung:**
  - **Live Telemetry:** Hiển thị tức thời số lõi CPU, mức RAM heap cấp phát của app, phiên bản Go và Wails v3.
  - **Quick DSN Snippets:** Cung cấp sẵn các chuỗi kết nối chuẩn thông dụng cho Localhost (PostgreSQL `127.0.0.1:5432`, Redis `127.0.0.1:6379`) để lập trình viên copy chỉ với 1 click.
  - **Bảo chứng bảo mật (Zero-Cloud Shield):** Khẳng định tính riêng tư tuyệt đối của máy trạm.

---

## 3. Hệ Thống Thông Báo Phản Hồi (Toast Feedback Loop)

Dự án sử dụng thư viện **`vue-sonner`** để hiển thị thông báo trạng thái:
- **Vị trí cố định:** Góc **dưới cùng bên phải (`bottom-right`)** của màn hình.
- **Phong cách:** Giao diện tối (`theme="dark"`), hỗ trợ hiển thị màu sắc theo ngữ cảnh (`richColors`):
  - `toast.success`: Khởi chạy thành công Agent, copy thành công chuỗi DSN, thêm mới dịch vụ/domain, ping server thành công (`online`).
  - `toast.info`: Dừng tiến trình Agent, deactive dịch vụ.
  - `toast.warning`: Ping server không phản hồi (`offline`).
  - `toast.error`: Báo lỗi khi thao tác cơ sở dữ liệu hoặc thông tin không hợp lệ.
