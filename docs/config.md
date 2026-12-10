# Cấu hình dùng chung (`.devtool.yml`)

Bộ công cụ `devtool` sử dụng chung một file cấu hình `.devtool.yml` (hoặc `.devtool.yaml`) đặt tại thư mục gốc của dự án.

## Nguyên tắc hoạt động

- **Zero-config mặc định:** Nếu dự án không có `.devtool.yml`, mọi công cụ vẫn chạy bình thường với cấu hình mặc định.
- **Tìm kiếm tự động:** Khi không truyền `--config`, `internal/config.Load` đi ngược từ thư mục làm việc hiện tại lên các thư mục cha cho tới khi gặp `.devtool.yml` / `.devtool.yaml`, và **dừng tại ranh giới `go.mod` hoặc `.git`** để tránh đọc nhầm file cấu hình của thư mục bên ngoài repo.
- **Lỗi tường minh khi chỉ định `--config`:** Nếu người dùng truyền `--config <path>` mà file không tồn tại hoặc sai cú pháp YAML, công cụ trả về lỗi và thoát với mã `2`.

## Cấu trúc chia sẻ key theo từng công cụ

Mỗi công cụ chỉ giải mã key cấp cao nhất mang tên mình thông qua `DecodeSection("<tool>", &cfg)`. Nhờ vậy, khi thêm công cụ mới vào `./cmd/<tool>`, không cần sửa code đọc config của các công cụ khác.

```yaml
global:
  exclude:
    - "**/vendor/**"
    - "**/*_gen.go"
    - "**/*.pb.go"
  fail_on: warn               # Ngưỡng thoát exit code 1 mặc định: info | warn | error

goperf:
  escape: false               # Bật go build -gcflags="-m=2"
  escape_all: false           # Tắt bộ lọc nhiễu của GP101 (hiện toàn bộ escapes)
  tests: false                # Quét thêm *_test.go
  max_struct_bytes: 64        # Ngưỡng cảnh báo GP001 (bytes)
  min_align_savings: 8        # Ngưỡng tiết kiệm padding tối thiểu cho GP007 (bytes)
  disable_rules: []           # Danh sách rule bỏ qua, vd: ["GP004"]
  only_rules: []              # Nếu khác rỗng, chỉ chạy các rule trong danh sách
  severity: info              # Mức tối thiểu được in ra: info | warn | error

gocheck:
  tools: [gofmt, govet, gofix, golangci, govulncheck, goperf]
  tests: false
  escape: false
  missing_tool: info          # info | skip | error khi thiếu tool ngoài
  timeout_sec: 120

gomap:
  tests: false
  unexported: false
  deps: true
  entrypoints: true
  max_fields: 12
  max_methods: 0

profcheck:
  bench: "."
  bench_time: "1s"
  top: 10
  all_frames: false
  warn_percent: 15.0
  cpu_profile: ""
  mem_profile: ""
```

## Thứ tự ưu tiên (Precedence)

Từ thấp đến cao:
1. Giá trị mặc định trong code (`DefaultGlobal()`, `goperf.DefaultConfig()`).
2. Giá trị đọc từ `.devtool.yml`.
3. Cờ truyền trực tiếp trên CLI (`--fail-on`, `--escape`, `--max-struct-bytes`, `--severity`, `--disable-rule`, ...).
