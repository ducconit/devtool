# `gomap` — Bản đồ kiến trúc Go siêu gọn cho AI Agent

`gomap` dùng `go/packages` và `go/types` để trích xuất "bộ xương" của một Go module (package graph, phụ thuộc nội bộ, entrypoint `main`/`init`, interface, struct fields/methods, các interface mà struct đang implement và exported functions) mà **bỏ qua phần thân hàm**, giúp AI agent hoặc developer mới nắm toàn cảnh codebase trong vài giây với lượng token tối thiểu.

## Cài đặt

```bash
go install github.com/ducconit/devtool/cmd/gomap@latest
```

## Cách dùng phổ biến

```bash
# Xuất Markdown gọn (mặc định --format text)
gomap ./...

# Xuất JSON có cấu trúc
gomap --format json ./...

# Quét thêm ký hiệu unexported trong thư mục internal
gomap --unexported ./internal/...
```

## Cấu hình trong `.devtool.yml`

```yaml
gomap:
  tests: false
  unexported: false
  deps: true
  entrypoints: true
  max_fields: 12
  max_methods: 0
```
