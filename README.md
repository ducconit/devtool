# devtool

Bộ công cụ dòng lệnh (CLI) viết bằng Go (`github.com/ducconit/devtool`), thiết kế theo dạng đa công cụ trong thư mục `./cmd/` để có thể cài đặt độc lập từng công cụ qua `go install`.

## Cài đặt

```bash
go install github.com/ducconit/devtool/cmd/<tên-công-cụ>@<version>
```

Ví dụ cài từng công cụ:

```bash
go install github.com/ducconit/devtool/cmd/goperf@latest
go install github.com/ducconit/devtool/cmd/gocheck@latest
go install github.com/ducconit/devtool/cmd/gomap@latest
go install github.com/ducconit/devtool/cmd/profcheck@latest
```

## Cấu trúc dự án

```text
.
├── .devtool.yml          # File cấu hình dùng chung (mỗi công cụ 1 key riêng + global)
├── cmd/
│   ├── goperf/           # CLI phân tích hiệu năng & tài nguyên code Go
│   ├── gocheck/          # CLI điều phối gofmt, go vet, golangci-lint, govulncheck, goperf
│   ├── gomap/            # CLI xuất bản đồ kiến trúc Go siêu gọn cho AI agent
│   └── profcheck/        # CLI chạy benchmark & lọc nhiễu pprof theo file:line
├── docs/
│   ├── architecture.md   # Kiến trúc tổng thể & hướng dẫn thêm tool mới
│   ├── config.md         # Quy ước cấu hình dùng chung .devtool.yml
│   ├── goperf.md         # Tài liệu chi tiết rule & cách dùng goperf
│   ├── gocheck.md        # Tài liệu điều phối các công cụ kiểm tra Go
│   ├── gomap.md          # Tài liệu xuất bản đồ kiến trúc cho LLM
│   └── profcheck.md      # Tài liệu phân tích benchmark & pprof
├── internal/
│   ├── cli/              # Router CLI nhẹ trên stdlib flag.FlagSet
│   ├── config/           # Đọc & decode .devtool.yml theo từng key công cụ
│   ├── diagnostic/       # Kiểu dữ liệu Finding, Severity, Report
│   ├── glob/             # Glob matcher hỗ trợ ** dùng chung
│   ├── goload/           # Loader go/packages & lọc global.exclude dùng chung
│   ├── reporter/         # Formatter đầu ra text & json
│   ├── goperf/           # Engine phân tích tĩnh GP001-GP007 & escape analysis GP101
│   ├── gocheck/          # Orchestrator & parser cho tool cộng đồng
│   ├── gomap/            # Bộ trích xuất AST/type & formatter Markdown/JSON
│   └── profcheck/        # Trình chạy go test -bench & parser pprof -top -lines
├── skills/
│   ├── embed.go          # Nhúng */SKILL.md vào binary để chạy `<tool> skill`
│   ├── goperf/SKILL.md
│   ├── gocheck/SKILL.md
│   ├── gomap/SKILL.md
│   └── profcheck/SKILL.md
├── AGENTS.md
└── README.md
```

## Các công cụ hiện có

### 1. `goperf` (`./cmd/goperf`)
Phân tích tĩnh hiệu năng & bộ nhớ (`GP001`–`GP007`, gồm struct padding alignment) và compiler escape analysis (`--escape` / `GP101`).

```bash
goperf ./...
goperf --format json --escape ./...
goperf skill
```

### 2. `gocheck` (`./cmd/gocheck`)
Điều phối song song `gofmt`, `go vet`, `go tool fix` (chỉ đọc, không tự sửa code), `golangci-lint`, `govulncheck` và `goperf` (chạy trực tiếp in-process), chuẩn hóa mọi chẩn đoán về một JSON/text `Report` duy nhất.

```bash
gocheck ./...
gocheck --format json ./...
gocheck --missing-tool error ./...
```

### 3. `gomap` (`./cmd/gomap`)
Tạo bản đồ kiến trúc Go gọn nhẹ (package graph, entrypoints, interface, struct và các interface đang implement, bỏ body hàm) để AI agent nắm ngữ cảnh nhanh và tiết kiệm token.

```bash
gomap ./...
gomap --format json ./...
gomap --unexported ./internal/...
```

### 4. `profcheck` (`./cmd/profcheck`)
Chạy `go test -bench -benchmem` (hoặc đọc `--cpu` / `--mem` có sẵn), chạy `go tool pprof -top -lines` và lọc bỏ nhiễu `runtime.*`/`testing.*` để chỉ ra Top N hotspot (`PC001`–`PC003`) kèm `file:line`.

```bash
profcheck ./...
profcheck --bench BenchmarkParse --benchtime 500ms ./internal/...
profcheck --cpu cpu.pprof --mem mem.pprof --format json
```

## Tài liệu chi tiết

- [Kiến trúc & hướng dẫn mở rộng](./docs/architecture.md)
- [Cấu hình dùng chung `.devtool.yml`](./docs/config.md)
- [Hướng dẫn `goperf`](./docs/goperf.md) · [Skill](./skills/goperf/SKILL.md)
- [Hướng dẫn `gocheck`](./docs/gocheck.md) · [Skill](./skills/gocheck/SKILL.md)
- [Hướng dẫn `gomap`](./docs/gomap.md) · [Skill](./skills/gomap/SKILL.md)
- [Hướng dẫn `profcheck`](./docs/profcheck.md) · [Skill](./skills/profcheck/SKILL.md)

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
  min_align_savings: 8
  disable_rules: []
  only_rules: []
  severity: info

gocheck:
  tools: [gofmt, govet, gofix, golangci, govulncheck, goperf]
  tests: false
  escape: false
  missing_tool: info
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
