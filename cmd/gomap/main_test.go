package main

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ducconit/devtool/internal/gomap"
)

func buildTestBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "gomap")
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
	if code != 0 || !strings.Contains(stdout, "gomap") {
		t.Fatalf("version failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	code, stdout, stderr = runBinary(t, bin, outsideDir, "skill")
	if code != 0 || !strings.Contains(stdout, "gomap") || !strings.Contains(stdout, "--unexported") {
		t.Fatalf("skill failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestCLIFormatsAndFlags(t *testing.T) {
	bin := buildTestBinary(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/mapcli\n\ngo 1.27.3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	src := `package mapcli

type Runner interface {
	Run() error
}

type App struct {
	A int
	B string
	C bool
	hidden int
}

func (a *App) Run() error { return nil }
func helper() {}
`
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runBinary(t, bin, dir, "--format", "text", "--max-fields", "2", "./...")
	if code != 0 {
		t.Fatalf("text mode code=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "# Go Map: example.com/mapcli") || !strings.Contains(stdout, "implements: mapcli.Runner") {
		t.Fatalf("unexpected markdown:\n%s", stdout)
	}

	code, stdout, stderr = runBinary(t, bin, dir, "--format", "json", "--unexported", "./...")
	if code != 0 {
		t.Fatalf("json mode code=%d stderr=%s", code, stderr)
	}
	var rep gomap.MapReport
	if err := json.Unmarshal([]byte(stdout), &rep); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, stdout)
	}
	if rep.Stats.Structs != 1 || rep.Stats.Funcs != 1 {
		t.Fatalf("unexpected stats with --unexported: %+v", rep.Stats)
	}

	codeBad, _, _ := runBinary(t, bin, dir, "--max-fields", "-1", "./...")
	if codeBad != 2 {
		t.Fatalf("negative --max-fields code=%d, want 2", codeBad)
	}

	codeCfg, _, _ := runBinary(t, bin, dir, "--config", filepath.Join(dir, "missing.yml"), "./...")
	if codeCfg != 2 {
		t.Fatalf("missing --config code=%d, want 2", codeCfg)
	}
}
