package main

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ducconit/devtool/internal/diagnostic"
)

func buildTestBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "profcheck")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func runBinary(t *testing.T, bin, dir string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("exec failed: %v", err)
		}
	}
	return code, stdout.String(), stderr.String()
}

func TestCLIVersionAndSkill(t *testing.T) {
	bin := buildTestBinary(t)
	outsideDir := t.TempDir()

	code, stdout, stderr := runBinary(t, bin, outsideDir, "version")
	if code != 0 || !strings.Contains(stdout, "profcheck") {
		t.Fatalf("version failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = runBinary(t, bin, outsideDir, "skill")
	if code != 0 || !strings.Contains(stdout, "profcheck") || !strings.Contains(stdout, "PC001") {
		t.Fatalf("skill failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIProfileAndErrors(t *testing.T) {
	bin := buildTestBinary(t)

	t.Run("real microbenchmark emits json report", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/profcli\n\ngo 1.27.3\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		codeSrc := `package profcli

import "strings"

func JoinSlow(n int) string {
	var parts []string
	for i := 0; i < n; i++ {
		parts = append(parts, "item")
	}
	return strings.Join(parts, ",")
}
`
		benchSrc := `package profcli

import "testing"

var sink string

func BenchmarkJoinSlow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = JoinSlow(64)
	}
}
`
		if err := os.WriteFile(filepath.Join(dir, "work.go"), []byte(codeSrc), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "work_test.go"), []byte(benchSrc), 0o600); err != nil {
			t.Fatal(err)
		}

		code, stdout, stderr := runBinary(t, bin, dir, "--format", "json", "--benchtime", "20ms", "--fail-on", "error", "./...")
		if code != 0 {
			t.Fatalf("code = %d, want 0 with --fail-on error (stderr: %s)", code, stderr)
		}
		var rep diagnostic.Report
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, stdout)
		}
		if rep.Tool != "profcheck" {
			t.Fatalf("unexpected tool %q", rep.Tool)
		}
	})

	t.Run("invalid flags or missing cpu profile exits 2", func(t *testing.T) {
		dir := t.TempDir()
		if code, _, _ := runBinary(t, bin, dir, "--top", "0", "./..."); code != 2 {
			t.Fatalf("--top 0 code = %d, want 2", code)
		}
		if code, _, _ := runBinary(t, bin, dir, "--warn-percent", "-1", "./..."); code != 2 {
			t.Fatalf("--warn-percent -1 code = %d, want 2", code)
		}
		if code, _, _ := runBinary(t, bin, dir, "--cpu", filepath.Join(dir, "missing.prof")); code != 2 {
			t.Fatalf("missing --cpu code = %d, want 2", code)
		}
	})
}
