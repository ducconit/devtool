package goperf

import (
	"slices"

	"github.com/ducconit/devtool/internal/diagnostic"
)

const (
	RuleLargeStructCopy  = "GP001"
	RuleMixedReceiver    = "GP002"
	RuleSlicePrealloc    = "GP003"
	RuleStringConcatLoop = "GP004"
	RuleDeferInLoop      = "GP005"
	RuleSyncCopy         = "GP006"
	RuleStructAlignment  = "GP007"
	RuleHeapEscape       = "GP101"
)

// Config controls goperf analysis behavior and rule filtering.
type Config struct {
	Escape          bool                `yaml:"escape"`
	EscapeAll       bool                `yaml:"escape_all"`
	Tests           bool                `yaml:"tests"`
	MaxStructBytes  int64               `yaml:"max_struct_bytes"`
	MinAlignSavings int64               `yaml:"min_align_savings"`
	DisableRules    []string            `yaml:"disable_rules"`
	OnlyRules       []string            `yaml:"only_rules"`
	Severity        diagnostic.Severity `yaml:"severity"`
}

// DefaultConfig returns the default v1 configuration for goperf.
func DefaultConfig() *Config {
	return &Config{
		MaxStructBytes:  64,
		MinAlignSavings: 8,
		Severity:        diagnostic.SeverityInfo,
	}
}

// RuleEnabled reports whether ruleID at sev passes OnlyRules, DisableRules, and Severity filters.
func (c *Config) RuleEnabled(ruleID string, sev diagnostic.Severity) bool {
	minSev := c.Severity
	if minSev == "" {
		minSev = diagnostic.SeverityInfo
	}
	if !sev.Meets(minSev) {
		return false
	}
	if len(c.OnlyRules) > 0 && !slices.Contains(c.OnlyRules, ruleID) {
		return false
	}
	if slices.Contains(c.DisableRules, ruleID) {
		return false
	}
	return true
}
