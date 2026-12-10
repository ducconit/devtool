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
	bin := filepath.Join(t.TempDir(), "gocheck")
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
	if code != 0 || !strings.Contains(stdout, "gocheck") {
		t.Fatalf("version failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = runBinary(t, bin, outsideDir, "skill")
	if code != 0 || !strings.Contains(stdout, "gocheck") || !strings.Contains(stdout, "--tools") {
		t.Fatalf("skill failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIFlagsAndExitCodes(t *testing.T) {
	bin := buildTestBinary(t)

	t.Run("clean module with gofmt,govet,goperf exits 0", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/clean\n\ngo 1.27.3\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package clean\n\nfunc Add(a, b int) int { return a + b }\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		code, stdout, stderr := runBinary(t, bin, dir, "--format", "json", "--tools", "gofmt,govet,goperf", "./...")
		if code != 0 {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		var rep diagnostic.Report
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, stdout)
		}
		if rep.Tool != "gocheck" || rep.Summary.Total != 0 {
			t.Fatalf("unexpected report: %+v", rep)
		}
	})

	t.Run("findings exit 1 and respect --fail-on error and --skip", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/warn\n\ngo 1.27.3\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		src := "package warn\n\ntype Big struct{ Data [128]byte }\n\nfunc Take(b Big) byte { return b.Data[0] }\n"
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}

		code, stdout, stderr := runBinary(t, bin, dir, "--format", "json", "--skip", "golangci,govulncheck", "./...")
		if code != 1 {
			t.Fatalf("code = %d, want 1 (stderr: %s)", code, stderr)
		}
		var rep diagnostic.Report
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, stdout)
		}
		if rep.Summary.Warn == 0 {
			t.Fatalf("expected warn findings, got %+v", rep)
		}

		codeErr, _, stderr2 := runBinary(t, bin, dir, "--skip", "golangci,govulncheck", "--fail-on", "error", "./...")
		if codeErr != 0 {
			t.Fatalf("code = %d, want 0 with --fail-on error (stderr: %s)", codeErr, stderr2)
		}
	})

	t.Run("invalid tool or missing explicit config exits 2", func(t *testing.T) {
		dir := t.TempDir()
		code, _, _ := runBinary(t, bin, dir, "--tools", "unknown", "./...")
		if code != 2 {
			t.Fatalf("invalid --tools code = %d, want 2", code)
		}

		code2, _, _ := runBinary(t, bin, dir, "--config", filepath.Join(dir, "missing.yml"), "./...")
		if code2 != 2 {
			t.Fatalf("missing --config code = %d, want 2", code2)
		}
	})
}
