package reporter

import (
	"bytes"
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ducconit/devtool/internal/diagnostic"
)

func TestParseFormat(t *testing.T) {
	tests := []struct {
		input   string
		want    Format
		wantErr bool
	}{
		{input: "text", want: FormatText},
		{input: "json", want: FormatJSON},
		{input: "xml", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tc := range tests {
		got, err := ParseFormat(tc.input)
		if (err != nil) != tc.wantErr {
			t.Fatalf("ParseFormat(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
		}
		if got != tc.want {
			t.Fatalf("ParseFormat(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestWriteJSON(t *testing.T) {
	t.Run("empty findings encodes array not null", func(t *testing.T) {
		var buf bytes.Buffer
		report := diagnostic.BuildReport("goperf", "0.1.0", nil)
		if err := Write(&buf, FormatJSON, report); err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		var raw map[string]any
		if err := json.Unmarshal(buf.Bytes(), &raw); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, buf.String())
		}
		if raw["tool"] != "goperf" || raw["version"] != "0.1.0" {
			t.Fatalf("unexpected header: %v", raw)
		}
		findings, ok := raw["findings"].([]any)
		if !ok || len(findings) != 0 {
			t.Fatalf("findings = %T %v, want non-null empty []", raw["findings"], raw["findings"])
		}
	})

	t.Run("with findings preserves fields", func(t *testing.T) {
		var buf bytes.Buffer
		report := diagnostic.BuildReport("goperf", "0.1.0", []diagnostic.Finding{
			{
				Rule:       "GP001",
				Severity:   diagnostic.SeverityWarn,
				File:       "internal/service/user.go",
				Line:       42,
				Col:        18,
				Message:    "struct UserPayload (128 bytes) passed by value",
				Suggestion: "Change parameter to *UserPayload",
			},
		})
		if err := Write(&buf, FormatJSON, report); err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		var decoded diagnostic.Report
		if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
			t.Fatalf("unmarshal error: %v", err)
		}
		if decoded.Summary.Total != 1 || decoded.Summary.Warn != 1 || len(decoded.Findings) != 1 {
			t.Fatalf("unexpected decoded report: %+v", decoded)
		}
		if decoded.Findings[0].Rule != "GP001" || decoded.Findings[0].Line != 42 {
			t.Fatalf("unexpected finding: %+v", decoded.Findings[0])
		}
	})
}

func TestWriteText(t *testing.T) {
	var buf bytes.Buffer
	report := diagnostic.BuildReport("goperf", "0.1.0", []diagnostic.Finding{
		{
			Rule:       "GP001",
			Severity:   diagnostic.SeverityWarn,
			File:       "internal/a.go",
			Line:       10,
			Col:        5,
			Message:    "large struct copy",
			Suggestion: "pass pointer",
		},
	})

	if err := Write(&buf, FormatText, report); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"internal/a.go:10:5 [warn] GP001: large struct copy",
		"suggestion: pass pointer",
		"total=1",
		"warn=1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("text output missing %q:\n%s", want, out)
		}
	}
}

func TestRelativePath(t *testing.T) {
	base := filepath.Join(string(filepath.Separator), "repo")
	target := filepath.Join(base, "internal", "a.go")

	if got := RelativePath(base, target); got != "internal/a.go" {
		t.Fatalf("RelativePath(%q, %q) = %q, want internal/a.go", base, target, got)
	}
}
