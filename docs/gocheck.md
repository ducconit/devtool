# `gocheck` — Điều phối kiểm tra chất lượng, bảo mật và hiệu năng Go

`gocheck` không viết lại các linter sẵn có của cộng đồng mà kết nối `gofmt`, `go vet`, `go tool fix` (chế độ chỉ đọc không sửa file), `golangci-lint` (hỗ trợ cả v1 và v2), `govulncheck` và `goperf` (chạy trực tiếp in-process) qua một cổng `text`/`json` và bộ mã thoát `0`/`1`/`2` thống nhất.

## Cài đặt

```bash
go install github.com/ducconit/devtool/cmd/gocheck@latest
```

## Cách dùng phổ biến

```bash
# Chạy toàn bộ bộ kiểm tra mặc định
gocheck ./...

# Xuất JSON chuẩn hóa cho AI agent / CI
gocheck --format json ./...

# Chạy tập công cụ nội bộ + toolchain chuẩn, bỏ qua tool chưa cài
gocheck --missing-tool skip ./...

# Bật chế độ strict trong CI (bắt buộc đủ golangci-lint & govulncheck)
gocheck --missing-tool error --fail-on warn ./...
```

## Cấu hình trong `.devtool.yml`

```yaml
gocheck:
  tools:
    - gofmt
    - govet
    - gofix
    - golangci
    - govulncheck
    - goperf
  tests: false
  escape: false
  missing_tool: info      # info | skip | error
  timeout_sec: 120
```

`gocheck` đồng thời đọc `global:` (`exclude`, `fail_on`) và `goperf:` từ cùng `.devtool.yml`.
