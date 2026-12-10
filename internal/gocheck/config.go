package gocheck

import (
	"fmt"
	"slices"
)

// MissingToolPolicy controls how gocheck behaves when an optional external tool is absent.
type MissingToolPolicy string

const (
	PolicyInfo  MissingToolPolicy = "info"
	PolicySkip  MissingToolPolicy = "skip"
	PolicyError MissingToolPolicy = "error"
)

const (
	ToolGofmt       = "gofmt"
	ToolGoVet       = "govet"
	ToolGofix       = "gofix"
	ToolGolangci    = "golangci"
	ToolGovulncheck = "govulncheck"
	ToolGoperf      = "goperf"
)

var validTools = []string{
	ToolGofmt,
	ToolGoVet,
	ToolGofix,
	ToolGolangci,
	ToolGovulncheck,
	ToolGoperf,
}

// Config controls gocheck orchestration and tool selection.
type Config struct {
	Tools       []string          `yaml:"tools"`
	Tests       bool              `yaml:"tests"`
	Escape      bool              `yaml:"escape"`
	MissingTool MissingToolPolicy `yaml:"missing_tool"`
	TimeoutSec  int               `yaml:"timeout_sec"`
}

// DefaultConfig returns zero-config defaults for gocheck.
func DefaultConfig() *Config {
	return &Config{
		Tools:       slices.Clone(validTools),
		MissingTool: PolicyInfo,
		TimeoutSec:  120,
	}
}

// Validate checks Config fields for invalid tool names, policies, or timeouts.
func (c *Config) Validate() error {
	if c == nil {
		return fmt.Errorf("nil gocheck config")
	}
	for _, t := range c.Tools {
		if !slices.Contains(validTools, t) {
			return fmt.Errorf("unknown gocheck tool %q: expected one of %v", t, validTools)
		}
	}
	switch c.MissingTool {
	case PolicyInfo, PolicySkip, PolicyError:
	default:
		return fmt.Errorf("invalid missing_tool policy %q: expected info, skip, or error", c.MissingTool)
	}
	if c.TimeoutSec <= 0 {
		return fmt.Errorf("invalid timeout_sec %d: must be > 0", c.TimeoutSec)
	}
	return nil
}
