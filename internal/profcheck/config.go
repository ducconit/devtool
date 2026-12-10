package profcheck

import (
	"fmt"
	"strings"
)

const (
	RuleCPUHotspot   = "PC001"
	RuleAllocSpace   = "PC002"
	RuleAllocObjects = "PC003"
)

// Config controls benchmark profiling and pprof hotspot extraction.
type Config struct {
	Bench       string  `yaml:"bench"`
	BenchTime   string  `yaml:"bench_time"`
	Top         int     `yaml:"top"`
	AllFrames   bool    `yaml:"all_frames"`
	WarnPercent float64 `yaml:"warn_percent"`
	CPUProfile  string  `yaml:"cpu_profile"`
	MemProfile  string  `yaml:"mem_profile"`
}

// DefaultConfig returns sensible defaults for profcheck.
func DefaultConfig() *Config {
	return &Config{
		Bench:       ".",
		BenchTime:   "1s",
		Top:         10,
		WarnPercent: 15.0,
	}
}

// Validate checks Config fields for invalid values.
func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("nil profcheck config")
	}
	if strings.TrimSpace(c.Bench) == "" && c.CPUProfile == "" && c.MemProfile == "" {
		return fmt.Errorf("bench pattern must not be empty")
	}
	if c.Top <= 0 {
		return fmt.Errorf("invalid top %d: must be > 0", c.Top)
	}
	if c.WarnPercent < 0 {
		return fmt.Errorf("invalid warn_percent %.2f: must be >= 0", c.WarnPercent)
	}
	return nil
}
