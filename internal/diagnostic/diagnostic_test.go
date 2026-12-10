package diagnostic

import (
	"reflect"
	"testing"
)

func TestParseSeverity(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Severity
		wantErr bool
	}{
		{name: "info", input: "info", want: SeverityInfo},
		{name: "warn", input: "warn", want: SeverityWarn},
		{name: "error", input: "error", want: SeverityError},
		{name: "empty", input: "", wantErr: true},
		{name: "invalid", input: "fatal", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseSeverity(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseSeverity(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("ParseSeverity(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestSeverityMeets(t *testing.T) {
	tests := []struct {
		sev       Severity
		threshold Severity
		want      bool
	}{
		{sev: SeverityInfo, threshold: SeverityInfo, want: true},
		{sev: SeverityInfo, threshold: SeverityWarn, want: false},
		{sev: SeverityWarn, threshold: SeverityInfo, want: true},
		{sev: SeverityWarn, threshold: SeverityWarn, want: true},
		{sev: SeverityWarn, threshold: SeverityError, want: false},
		{sev: SeverityError, threshold: SeverityWarn, want: true},
		{sev: SeverityError, threshold: SeverityError, want: true},
	}

	for _, tc := range tests {
		if got := tc.sev.Meets(tc.threshold); got != tc.want {
			t.Errorf("%q.Meets(%q) = %v, want %v", tc.sev, tc.threshold, got, tc.want)
		}
	}
}

func TestBuildReport(t *testing.T) {
	input := []Finding{
		{Rule: "GP002", Severity: SeverityWarn, File: "b.go", Line: 10, Col: 2, Message: "m2"},
		{Rule: "GP004", Severity: SeverityInfo, File: "a.go", Line: 20, Col: 1, Message: "m4"},
		{Rule: "GP001", Severity: SeverityError, File: "a.go", Line: 5, Col: 8, Message: "m1"},
		{Rule: "GP001", Severity: SeverityWarn, File: "a.go", Line: 5, Col: 2, Message: "m0"},
	}

	got := BuildReport("goperf", "0.1.0", input)

	if got.Tool != "goperf" || got.Version != "0.1.0" {
		t.Fatalf("unexpected header: %+v", got)
	}
	wantOrder := []string{"m0", "m1", "m4", "m2"}
	var gotOrder []string
	for _, f := range got.Findings {
		gotOrder = append(gotOrder, f.Message)
	}
	if !reflect.DeepEqual(gotOrder, wantOrder) {
		t.Fatalf("sorted messages = %v, want %v", gotOrder, wantOrder)
	}

	wantSummary := Summary{Total: 4, Error: 1, Warn: 2, Info: 1}
	if got.Summary != wantSummary {
		t.Fatalf("summary = %+v, want %+v", got.Summary, wantSummary)
	}
}

func TestHasFailure(t *testing.T) {
	findings := []Finding{
		{Rule: "GP101", Severity: SeverityInfo},
		{Rule: "GP001", Severity: SeverityWarn},
	}

	if !HasFailure(findings, SeverityInfo) {
		t.Error("expected failure at info threshold")
	}
	if !HasFailure(findings, SeverityWarn) {
		t.Error("expected failure at warn threshold")
	}
	if HasFailure(findings, SeverityError) {
		t.Error("did not expect failure at error threshold")
	}
	if HasFailure(nil, SeverityInfo) {
		t.Error("did not expect failure for empty findings")
	}
}
