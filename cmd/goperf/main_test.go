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
	bin := filepath.Join(t.TempDir(), "goperf")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func writeCleanModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/clean\n\ngo 1.27.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package clean\n\nfunc Add(a, b int) int { return a + b }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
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

func TestCLIExitCodes(t *testing.T) {
	bin := buildTestBinary(t)
	sampleDir, err := filepath.Abs(filepath.Join("..", "..", "internal", "goperf", "testdata", "fixturemod"))
	if err != nil {
		t.Fatal(err)
	}
	brokenDir, err := filepath.Abs(filepath.Join("..", "..", "internal", "goperf", "testdata", "brokenmod"))
	if err != nil {
		t.Fatal(err)
	}

	t.Run("clean module exits 0 and emits valid json", func(t *testing.T) {
		cleanDir := writeCleanModule(t)
		code, stdout, stderr := runBinary(t, bin, cleanDir, "--format", "json", "./...")
		if code != 0 {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		var rep diagnostic.Report
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, stdout)
		}
		if rep.Tool != "goperf" || rep.Summary.Total != 0 || rep.Findings == nil {
			t.Fatalf("unexpected report: %+v", rep)
		}
	})

	t.Run("findings respect fail-on threshold", func(t *testing.T) {
		code, stdout, stderr := runBinary(t, bin, sampleDir, "--format", "json", "./sample/...")
		if code != 1 {
			t.Fatalf("code = %d, want 1 (stderr: %s)", code, stderr)
		}
		var rep diagnostic.Report
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, stdout)
		}
		if rep.Summary.Warn == 0 {
			t.Fatalf("expected warn findings, got %+v", rep.Summary)
		}

		codeErrThresh, _, stderr2 := runBinary(t, bin, sampleDir, "--fail-on", "error", "--format", "json", "./sample/...")
		if codeErrThresh != 0 {
			t.Fatalf("with --fail-on error code = %d, want 0 (stderr: %s)", codeErrThresh, stderr2)
		}
	})

	t.Run("missing explicit config or invalid format exits 2", func(t *testing.T) {
		cleanDir := writeCleanModule(t)
		code, _, _ := runBinary(t, bin, cleanDir, "--config", filepath.Join(cleanDir, "missing.yml"), "./...")
		if code != 2 {
			t.Fatalf("missing config code = %d, want 2", code)
		}

		code2, _, _ := runBinary(t, bin, cleanDir, "--format", "xml", "./...")
		if code2 != 2 {
			t.Fatalf("invalid format code = %d, want 2", code2)
		}

		code3, _, _ := runBinary(t, bin, cleanDir, "--min-align-savings", "-1", "./...")
		if code3 != 2 {
			t.Fatalf("negative min-align-savings code = %d, want 2", code3)
		}
	})

	t.Run("min-align-savings flag overrides default", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/aligncli\n\ngo 1.27.3\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package aligncli\n\ntype S struct{ a bool; b int64; c bool }\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		code, stdout, stderr := runBinary(t, bin, dir, "--format", "json", "--min-align-savings", "16", "./...")
		if code != 0 {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		var rep diagnostic.Report
		if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
			t.Fatalf("invalid json: %v\n%s", err, stdout)
		}
		if rep.Summary.Total != 0 {
			t.Fatalf("expected 0 findings with --min-align-savings 16, got %+v", rep.Findings)
		}
	})

	t.Run("uncompilable package with escape exits 2", func(t *testing.T) {
		code, _, stderr := runBinary(t, bin, brokenDir, "--escape", "./...")
		if code != 2 {
			t.Fatalf("broken package code = %d, want 2 (stderr: %s)", code, stderr)
		}
	})
}

func TestCLISkillRunsOutsideRepo(t *testing.T) {
	bin := buildTestBinary(t)
	outsideDir := t.TempDir()

	code, stdout, stderr := runBinary(t, bin, outsideDir, "skill")
	if code != 0 {
		t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if !strings.Contains(stdout, "goperf") || !strings.Contains(stdout, "GP001") {
		t.Fatalf("unexpected skill output:\n%s", stdout)
	}
}
