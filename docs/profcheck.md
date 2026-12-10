# `profcheck` — Phân tích Benchmark & `pprof` lọc nhiễu theo `file:line`

`profcheck` bọc `go test -bench -benchmem` và `go tool pprof -top -lines`, tự động lọc bỏ các frame của `runtime.*`, `testing.*` và stdlib để chỉ ra **Top N hàm của chính repo** đang tốn CPU (`PC001`), dung lượng cấp phát (`PC002`) và số lần cấp phát (`PC003`) kèm vị trí `file:line`.

## Cài đặt

```bash
go install github.com/ducconit/devtool/cmd/profcheck@latest
```

## Cách dùng phổ biến

```bash
# Tự tìm package có Benchmark* và chạy pprof
profcheck ./...

# Xuất JSON cho AI agent với benchtime ngắn
profcheck --format json --bench BenchmarkParse --benchtime 200ms ./internal/...

# Phân tích trực tiếp file pprof có sẵn (không chạy lại benchmark)
profcheck --cpu cpu.pprof --mem mem.pprof --format json
```

## Cấu hình trong `.devtool.yml`

```yaml
profcheck:
  bench: "."
  bench_time: "1s"
  top: 10
  all_frames: false
  warn_percent: 15.0
  cpu_profile: ""
  mem_profile: ""
```
