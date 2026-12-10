package diagnostic

import (
	"cmp"
	"fmt"
	"slices"
)

// Severity represents the impact level of a diagnostic finding.
type Severity string

const (
	SeverityInfo  Severity = "info"
	SeverityWarn  Severity = "warn"
	SeverityError Severity = "error"
)

// ParseSeverity validates and converts a raw severity string.
func ParseSeverity(s string) (Severity, error) {
	switch Severity(s) {
	case SeverityInfo:
		return SeverityInfo, nil
	case SeverityWarn:
		return SeverityWarn, nil
	case SeverityError:
		return SeverityError, nil
	default:
		return "", fmt.Errorf("invalid severity %q: expected info, warn, or error", s)
	}
}

// Rank returns the numeric ordering weight of the severity.
func (s Severity) Rank() int {
	switch s {
	case SeverityInfo:
		return 1
	case SeverityWarn:
		return 2
	case SeverityError:
		return 3
	default:
		return 0
	}
}

// Meets reports whether s is at least as severe as threshold.
func (s Severity) Meets(threshold Severity) bool {
	return s.Rank() >= threshold.Rank() && s.Rank() > 0
}

// Finding describes a single diagnostic issue detected by a tool.
type Finding struct {
	Rule       string   `json:"rule"`
	Severity   Severity `json:"severity"`
	File       string   `json:"file"`
	Line       int      `json:"line"`
	Col        int      `json:"col"`
	Message    string   `json:"message"`
	Suggestion string   `json:"suggestion,omitempty"`
}

// Summary counts findings by severity.
type Summary struct {
	Total int `json:"total"`
	Error int `json:"error"`
	Warn  int `json:"warn"`
	Info  int `json:"info"`
}

// Report is the top-level diagnostic output envelope.
type Report struct {
	Tool     string    `json:"tool"`
	Version  string    `json:"version"`
	Findings []Finding `json:"findings"`
	Summary  Summary   `json:"summary"`
}

// BuildReport sorts a copy of findings deterministically and summarizes severity counts.
func BuildReport(tool, version string, findings []Finding) *Report {
	sorted := make([]Finding, len(findings))
	copy(sorted, findings)
	slices.SortFunc(sorted, func(a, b Finding) int {
		return cmp.Or(
			cmp.Compare(a.File, b.File),
			cmp.Compare(a.Line, b.Line),
			cmp.Compare(a.Col, b.Col),
			cmp.Compare(a.Rule, b.Rule),
			cmp.Compare(a.Message, b.Message),
		)
	})

	var summary Summary
	summary.Total = len(sorted)
	for i := range sorted {
		switch sorted[i].Severity {
		case SeverityError:
			summary.Error++
		case SeverityWarn:
			summary.Warn++
		case SeverityInfo:
			summary.Info++
		}
	}

	return &Report{
		Tool:     tool,
		Version:  version,
		Findings: sorted,
		Summary:  summary,
	}
}

// HasFailure reports whether any finding meets or exceeds failOn.
func HasFailure(findings []Finding, failOn Severity) bool {
	for i := range findings {
		if findings[i].Severity.Meets(failOn) {
			return true
		}
	}
	return false
}
