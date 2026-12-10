# Hướng dẫn sử dụng `goperf`

`goperf` phân tích mã nguồn Go để phát hiện các mẫu code làm giảm hiệu năng, sao chép bộ nhớ thừa hoặc đẩy giá trị ra heap không cần thiết.

## Cài đặt & Chạy nhanh

```bash
# Cài đặt binary độc lập
go install github.com/ducconit/devtool/cmd/goperf@latest

# Chạy phân tích tĩnh (mặc định, cực nhanh)
goperf ./...

# Chạy kèm compiler escape analysis (-gcflags="-m=2")
goperf --escape ./...

# Quét thêm file *_test.go và xuất JSON cho CI / AI agent
goperf --format json --tests ./...
```

---

## Chi tiết các Rules

### 1. Nhóm phân tích tĩnh (Mặc định: `warn`)

#### `GP001` (`large-struct-copy`)
- **Phát hiện:** Truyền tham số, trả về hoặc lặp `for _, v := range items` theo giá trị đối với struct có kích thước `> max_struct_bytes` (mặc định `64` bytes). *(Tự động bỏ qua generic struct chứa type parameter chưa khởi tạo cụ thể.)*
- **Cách sửa thông thường:** Truyền/trả về con trỏ `*T`, hoặc duyệt slice theo chỉ mục `for i := range items` và đọc `&items[i]`.
- **Ngoại lệ có chủ đích (không nên sửa máy móc):** Callback bắt buộc dùng giá trị như `slices.SortFunc(items, func(a, b T) int)` — giữ slice `[]T` liên tục trong bộ nhớ thường nhanh và ít áp lực GC hơn hẳn việc đổi sang `[]*T` (gây N cấp phát trên heap).

#### `GP002` (`mixed-receiver`)
- **Phát hiện:** Một struct (kể cả generic struct `Box[T]`) có phương thức vừa dùng value receiver `(T)` vừa dùng pointer receiver `(*T)`.
- **Cách sửa:** Thống nhất toàn bộ method của struct về pointer receiver `(*T)` (hoặc value receiver nếu struct nhỏ, bất biến).

#### `GP003` (`slice-prealloc`)
- **Phát hiện:** Khai báo `var s []T` hoặc `make([]T, 0)` rồi gọi `s = append(s, ...)` trực tiếp trong vòng lặp `for` / `range` có độ dài nguồn xác định (`len(...)`), bỏ qua `make([]T, len)` có độ dài khác `0` và bỏ qua vòng lặp lồng nhau điều kiện.
- **Cách sửa:** Khởi tạo trước dung lượng với `make([]T, 0, len(src))`.

#### `GP004` (`string-concat-loop`)
- **Phát hiện:** Cộng chuỗi bằng `+=` bên trong vòng lặp `for` / `range` (tạo chuỗi mới ở mỗi lần lặp).
- **Cách sửa:** Dùng `strings.Builder` (`WriteString`).

#### `GP005` (`defer-in-loop`)
- **Phát hiện:** Gọi `defer` trực tiếp bên trong vòng lặp `for` / `range` (tài nguyên chỉ được giải phóng khi hàm bao ngoài kết thúc). Không báo nhầm nếu `defer` nằm trong closure/hàm con tách riêng.
- **Cách sửa:** Tách thân vòng lặp ra một helper function riêng để `defer` chạy sau mỗi lần lặp.

#### `GP006` (`sync-copy`)
- **Phát hiện:** Sao chép giá trị của struct chứa `sync.Mutex`, `sync.RWMutex`, `sync.WaitGroup` hoặc `sync.Once` (kể cả qua type alias hoặc value receiver).
- **Cách sửa:** Luôn truyền và dùng con trỏ `*T`.

#### `GP007` (`struct-field-alignment`)
- **Phát hiện:** Thứ tự khai báo field trong struct làm phát sinh padding dư thừa từ `min_align_savings` bytes trở lên (mặc định `8` bytes, độ nghiêm trọng `info`). Tự động bỏ qua generic struct chứa type parameter.
- **Cách sửa:** Sắp xếp lại các field theo alignment giảm dần (đưa các field zero-sized như `struct{}` lên đầu để tránh trailing padding).

---

### 2. Nhóm phân tích Compiler Escape (`--escape`, mặc định: `info`)

#### `GP101` (`heap-escape`)
- **Cơ chế:** Chạy `go build -gcflags="-m=2"` (và `go test -c -gcflags="-m=2"` cho từng package có test khi bật `--tests`), đọc chẩn đoán `escapes to heap` / `moved to heap` từ chính Go compiler và đối chiếu ngược về AST + `go/types`.
- **Lọc nhiễu mặc định:** Ẩn các escape thông thường ngoài vòng lặp (như trả về `&SmallStruct{}` hoặc `fmt.Errorf` / `errors.New`) để chỉ giữ lại:
  1. Escape xảy ra **bên trong vòng lặp** (`inside loop`).
  2. Escape do **ép kiểu vào interface** (`interface boxing`, bỏ qua `error` thông thường).
  3. Escape liên quan tới **struct lớn** `>= max_struct_bytes` (`large struct`).
- Dùng `--escape-all` nếu muốn xem toàn bộ dòng escape thô của compiler.

---

## Kinh nghiệm áp dụng thực tế trên chính repo `devtool`

Khi chạy thử `goperf` trên chính codebase `devtool`:
- Lần chạy đầu phát hiện **11 cảnh báo `GP001`/`GP003`**: nhiều hàm nội bộ nhận/trả `goperf.Config` (80 bytes) và `diagnostic.Report` (88 bytes) theo value, cộng với 1 slice `collectTestPackagePaths` chưa pre-allocate và 1 trường hợp `append` trong vòng lặp lồng nhau.
- Sau khi chuyển `Config` và `Report` sang con trỏ (`*Config`, `*Report`), bổ sung kiểm tra hằng số `0` + vòng lặp lồng nhau cho `GP003` và pre-allocate slice:
  - `go run ./cmd/goperf ./...` giảm từ **11 warn** xuống còn **1 warn** duy nhất tại `slices.SortFunc(sorted, func(a, b Finding) int)` — trường hợp cố ý giữ `[]Finding` liên tục thay vì `[]*Finding` như đã nêu ở mục `GP001`.
