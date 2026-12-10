# Kiến trúc `devtool`

`github.com/ducconit/devtool` là monorepo chứa các công cụ dòng lệnh (CLI) viết bằng Go, tổ chức theo nguyên tắc mỗi công cụ có thể cài đặt độc lập qua `go install`:

```bash
go install github.com/ducconit/devtool/cmd/<tên-công-cụ>@<version>
```

## Cấu trúc thư mục

```text
.
├── .devtool.yml          # Cấu hình dùng chung giữa các công cụ (mỗi tool 1 key riêng)
├── cmd/
│   └── <tool>/           # Entrypoint tối giản (goperf, gocheck, gomap, profcheck)
├── docs/                 # Tài liệu kiến trúc, cấu hình và hướng dẫn sử dụng công cụ
├── internal/
│   ├── cli/              # Router CLI nhẹ trên stdlib flag.FlagSet
│   ├── config/           # Cơ chế tìm .devtool.yml và decode section theo từng tool
│   ├── diagnostic/       # Chuẩn Finding, Severity, Summary, Report dùng chung
│   ├── glob/             # Matcher ** glob cho global.exclude
│   ├── goload/           # Loader go/packages dùng chung và lọc file theo exclude
│   ├── reporter/         # Formatter text & json dùng chung
│   └── <tool>/           # Logic lõi của từng công cụ (goperf, gocheck, gomap, profcheck)
└── skills/
    ├── embed.go          # Nhúng */SKILL.md vào binary bằng //go:embed
    └── <tool>/SKILL.md   # Tài liệu vận hành công cụ cho AI coding agents
```

## Nguyên tắc thiết kế

1. **Binary gọn nhẹ, ít dependency:**
   - Không dùng các framework CLI/config lớn như `cobra` hay `viper`.
   - `./internal/cli` xây trên `flag.FlagSet` của thư viện chuẩn, cung cấp sẵn `--config`, `--format` (`text` | `json`), `--fail-on` (`info` | `warn` | `error`), `-h`/`--help` và hai subcommand chuẩn `version`, `skill`.
2. **Định hướng AI Agent (`Agent-Ready`):**
   - Mọi công cụ đều xuất được JSON chuẩn hóa (`--format json`) để agent hoặc CI parse trực tiếp không cần cào text.
   - Tài liệu `./skills/<tool>/SKILL.md` được nhúng trực tiếp vào binary qua `skills.Get("<tool>")`, giúp lệnh `<tool> skill` hoạt động ở bất kỳ thư mục nào sau khi cài bằng `go install`.
3. **Mã thoát (Exit Codes) nhất quán:**
   - `0`: Thành công, không có finding đạt ngưỡng `--fail-on` (hoặc chạy `version` / `skill` / `--help`).
   - `1`: Phát hiện finding có mức độ `>= --fail-on`.
   - `2`: Lỗi tham số CLI, lỗi parse `.devtool.yml`, hoặc lỗi tải/biên dịch package Go mục tiêu.

## Hướng dẫn thêm công cụ mới (`./cmd/<newtool>`)

1. Tạo package lõi `./internal/<newtool>` với struct `Config` riêng và hàm `DefaultConfig()`.
2. Tạo `./skills/<newtool>/SKILL.md` (tự động được `./skills/embed.go` nhúng thông qua `//go:embed */SKILL.md`).
3. Tạo `./cmd/<newtool>/main.go` dùng `internal/cli.App`, `internal/config.Load`, `cfgFile.DecodeSection("<newtool>", cfg)` và `internal/reporter.Write`.
4. Thêm section mặc định `<newtool>:` vào [.devtool.yml](../.devtool.yml) và cập nhật [README.md](../README.md).
