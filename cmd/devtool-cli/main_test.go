package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_Version(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "devtool-cli ") {
		t.Fatalf("unexpected version output: %q", stdout.String())
	}
}

func TestRun_HelpAndEmptyArgs(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"-h"}, {"--help"}} {
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("args %v: expected exit code 0, got %d", args, code)
		}
		out := stdout.String()
		for _, expected := range []string{"status", "version", "env", "vps", "agent"} {
			if !strings.Contains(out, expected) {
				t.Fatalf("args %v: expected help output to mention %q, got %q", args, expected, out)
			}
		}
	}
}

func TestRun_UnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"does-not-exist"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Fatalf("expected error in stderr, got %q", stderr.String())
	}
}

func TestRun_StatusTextAndJSON(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "cli_test.db")

	var stdoutText, stderrText bytes.Buffer
	code := run([]string{"status", "--db", dbPath}, &stdoutText, &stderrText)
	if code != 0 {
		t.Fatalf("status text failed with code %d: %s", code, stderrText.String())
	}
	if !strings.Contains(stdoutText.String(), "DevTool CLI") || !strings.Contains(stdoutText.String(), "Agents:") {
		t.Fatalf("unexpected status text output: %q", stdoutText.String())
	}

	var stdoutJSON, stderrJSON bytes.Buffer
	code = run([]string{"status", "--db", dbPath, "--json"}, &stdoutJSON, &stderrJSON)
	if code != 0 {
		t.Fatalf("status json failed with code %d: %s", code, stderrJSON.String())
	}

	var report statusReport
	if err := json.Unmarshal(stdoutJSON.Bytes(), &report); err != nil {
		t.Fatalf("failed to decode status JSON %q: %v", stdoutJSON.String(), err)
	}
	if report.Version != version {
		t.Fatalf("expected version %q, got %q", version, report.Version)
	}
}
