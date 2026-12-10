package skills

import (
	"strings"
	"testing"
)

func TestGet(t *testing.T) {
	doc, err := Get("goperf")
	if err != nil {
		t.Fatalf("Get(\"goperf\") error = %v", err)
	}
	for _, want := range []string{"goperf", "--format json", "--escape", "GP001", "GP101"} {
		if !strings.Contains(doc, want) {
			t.Errorf("goperf SKILL.md missing %q", want)
		}
	}

	if _, err := Get("unknown"); err == nil {
		t.Fatal("Get(\"unknown\") expected error, got nil")
	}
	if _, err := Get("../escape"); err == nil {
		t.Fatal("Get(\"../escape\") expected error, got nil")
	}
}
