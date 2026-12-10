# devtool

Bộ công cụ dòng lệnh (CLI) viết bằng Go (`github.com/ducconit/devtool`), thiết kế theo dạng đa công cụ trong thư mục `./cmd/` để có thể cài đặt độc lập từng công cụ qua `go install`.

## Cài đặt

```bash
go install github.com/ducconit/devtool/cmd/<tên-công-cụ>@<version>
```

Ví dụ cài `goperf`:

```bash
go install github.com/ducconit/devtool/cmd/goperf@latest
```

## Cấu trúc dự án

```text
.
├── .devtool.yml          # File cấu hình dùng chung (mỗi công cụ 1 key riêng + global)
├── cmd/
│   └── goperf/           # CLI phân tích hiệu năng & tài nguyên code Go
├── docs/
│   ├── architecture.md   # Kiến trúc tổng thể & hướng dẫn thêm tool mới
│   ├── config.md         # Quy ước cấu hình dùng chung .devtool.yml
│   └── goperf.md         # Tài liệu chi tiết rule & cách dùng goperf
├── internal/
│   ├── cli/              # Router CLI nhẹ trên stdlib flag.FlagSet
│   ├── config/           # Đọc & decode .devtool.yml theo từng key công cụ
│   ├── diagnostic/       # Kiểu dữ liệu Finding, Severity, Report
│   ├── goperf/           # Engine phân tích tĩnh GP001-GP006 & escape analysis GP101
│   └── reporter/         # Formatter đầu ra text & json
├── skills/
│   ├── embed.go          # Nhúng SKILL.md vào binary để chạy `<tool> skill`
│   └── goperf/SKILL.md   # Hướng dẫn sử dụng goperf dành cho AI agent
├── AGENTS.md
└── README.md
```

## Công cụ hiện có

### `goperf` (`./cmd/goperf`)

Phân tích code Go để phát hiện các mẫu code chưa tối ưu tốc độ hoặc tốn tài nguyên bộ nhớ (copy struct lớn theo value, trộn lẫn pointer/value receiver, slice chưa pre-allocate, nối chuỗi trong vòng lặp, `defer` trong vòng lặp, copy `sync.*`, và compiler heap escape).

```bash
# Kiểm tra nhanh (phân tích tĩnh, mặc định)
goperf ./...

# Xuất JSON cho AI agent / CI
goperf --format json ./...

# Bật thêm compiler escape analysis (-gcflags="-m=2") có lọc nhiễu
goperf --escape ./...

# Xem tài liệu SKILL.md nhúng sẵn trong binary
goperf skill
```

## Tài liệu chi tiết

- [Kiến trúc & hướng dẫn mở rộng](./docs/architecture.md)
- [Cấu hình dùng chung `.devtool.yml`](./docs/config.md)
- [Hướng dẫn sử dụng & bộ rule `goperf`](./docs/goperf.md)
- [Agent Skill cho `goperf`](./skills/goperf/SKILL.md)

## Cấu hình dùng chung (`.devtool.yml`)

Các công cụ hoạt động ngay theo chế độ zero-config (không cần file config). Khi có `.devtool.yml` ở thư mục dự án, mỗi công cụ đọc key riêng của mình kèm phần `global:` dùng chung:

```yaml
global:
  exclude:
    - "**/vendor/**"
    - "**/*_gen.go"
    - "**/*.pb.go"
  fail_on: warn

goperf:
  escape: false
  escape_all: false
  tests: false
  max_struct_bytes: 64
  disable_rules: []
  only_rules: []
  severity: info
```
