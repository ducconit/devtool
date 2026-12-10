package skills

import (
	"strings"
	"testing"
)

func TestGet(t *testing.T) {
	cases := []struct {
		tool string
		want []string
	}{
		{tool: "goperf", want: []string{"goperf", "--format json", "--escape", "GP001", "GP007", "GP101"}},
		{tool: "gocheck", want: []string{"gocheck", "--tools", "gofmt", "gofix", "govulncheck"}},
		{tool: "gomap", want: []string{"gomap", "--unexported", "--max-fields"}},
		{tool: "profcheck", want: []string{"profcheck", "PC001", "PC002", "PC003"}},
	}

	for _, tc := range cases {
		doc, err := Get(tc.tool)
		if err != nil {
			t.Fatalf("Get(%q) error = %v", tc.tool, err)
		}
		for _, want := range tc.want {
			if !strings.Contains(doc, want) {
				t.Errorf("%s SKILL.md missing %q", tc.tool, want)
			}
		}
	}

	if _, err := Get("unknown"); err == nil {
		t.Fatal("Get(\"unknown\") expected error, got nil")
	}
	if _, err := Get("../escape"); err == nil {
		t.Fatal("Get(\"../escape\") expected error, got nil")
	}
}
