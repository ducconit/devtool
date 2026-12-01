package service

import (
	"context"
	"os"
	"runtime"
	"strings"

	"devtool/internal/domain"
)

type systemService struct{}

// NewSystemService creates a new SystemService instance.
func NewSystemService() SystemService {
	return &systemService{}
}

func (s *systemService) GetStats(ctx context.Context) (domain.SystemStats, error) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "localhost"
	}

	return domain.SystemStats{
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Hostname:    hostname,
		NumCPU:      runtime.NumCPU(),
		GoVersion:   strings.TrimPrefix(runtime.Version(), "go"),
		MemoryAlloc: m.Alloc / 1024 / 1024,
		MemoryTotal: m.Sys / 1024 / 1024,
	}, nil
}
