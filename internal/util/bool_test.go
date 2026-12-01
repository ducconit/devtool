package util_test

import (
	"testing"

	"devtool/internal/util"
)

func TestParseBool(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		fallback []bool
		want     bool
	}{
		// Truthy cases
		{"true lowercase", "true", nil, true},
		{"true uppercase", "TRUE", nil, true},
		{"true mixed", "True", nil, true},
		{"one", "1", nil, true},
		{"yes", "yes", nil, true},
		{"on", "on", nil, true},
		{"t", "t", nil, true},
		{"with spaces", "  true  ", nil, true},

		// Falsy cases
		{"false lowercase", "false", nil, false},
		{"false uppercase", "FALSE", nil, false},
		{"zero", "0", nil, false},
		{"no", "no", nil, false},
		{"off", "off", nil, false},
		{"f", "f", nil, false},

		// Fallback cases
		{"empty with no fallback", "", nil, false},
		{"empty with true fallback", "", []bool{true}, true},
		{"empty with false fallback", "", []bool{false}, false},
		{"whitespace with true fallback", "   ", []bool{true}, true},
		{"invalid with true fallback", "invalid_val", []bool{true}, true},
		{"explicit false ignores true fallback", "false", []bool{true}, false},
		{"explicit 0 ignores true fallback", "0", []bool{true}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := util.ParseBool(tt.input, tt.fallback...)
			if got != tt.want {
				t.Errorf("ParseBool(%q, %v) = %v; want %v", tt.input, tt.fallback, got, tt.want)
			}
		})
	}
}

func TestIsTruthy(t *testing.T) {
	if !util.IsTruthy("true") {
		t.Errorf("expected IsTruthy('true') to be true")
	}
	if !util.IsTruthy("1") {
		t.Errorf("expected IsTruthy('1') to be true")
	}
	if util.IsTruthy("false") {
		t.Errorf("expected IsTruthy('false') to be false")
	}
	if util.IsTruthy("") {
		t.Errorf("expected IsTruthy('') to be false")
	}
}
