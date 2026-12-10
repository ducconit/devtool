package reporter

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/ducconit/devtool/internal/diagnostic"
)

// Format identifies a supported report output format.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

// ParseFormat validates and converts a raw format string.
func ParseFormat(s string) (Format, error) {
	switch Format(s) {
	case FormatText:
		return FormatText, nil
	case FormatJSON:
		return FormatJSON, nil
	default:
		return "", fmt.Errorf("invalid format %q: expected text or json", s)
	}
}

// Write renders report to w using the requested format.
func Write(w io.Writer, format Format, report *diagnostic.Report) error {
	if report == nil {
		return fmt.Errorf("nil report")
	}
	if report.Findings == nil {
		report.Findings = []diagnostic.Finding{}
	}
	switch format {
	case FormatJSON:
		if err := json.MarshalWrite(w, report, jsontext.WithIndent("  ")); err != nil {
			return fmt.Errorf("encode json report: %w", err)
		}
		if _, err := io.WriteString(w, "\n"); err != nil {
			return fmt.Errorf("encode json report newline: %w", err)
		}
		return nil
	case FormatText:
		return writeText(w, report)
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

func writeText(w io.Writer, report *diagnostic.Report) error {
	for i := range report.Findings {
		f := &report.Findings[i]
		if _, err := fmt.Fprintf(w, "%s:%d:%d [%s] %s: %s\n",
			f.File, f.Line, f.Col, f.Severity, f.Rule, f.Message); err != nil {
			return err
		}
		if f.Suggestion != "" {
			if _, err := fmt.Fprintf(w, "  suggestion: %s\n", f.Suggestion); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "%s summary: total=%d error=%d warn=%d info=%d\n",
		report.Tool, report.Summary.Total, report.Summary.Error, report.Summary.Warn, report.Summary.Info)
	return err
}

// RelativePath returns targetPath relative to baseDir using forward slashes when possible.
func RelativePath(baseDir, targetPath string) string {
	if baseDir == "" {
		return filepath.ToSlash(filepath.Clean(targetPath))
	}
	rel, err := filepath.Rel(baseDir, targetPath)
	if err != nil || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." {
		return filepath.ToSlash(filepath.Clean(targetPath))
	}
	return filepath.ToSlash(rel)
}
