package service_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"devtool/internal/service"
)

func TestEnsureAppIcon(t *testing.T) {
	tempHome := t.TempDir()
	mockIcon := []byte("fake-png-content-for-testing")
	iconPath := service.EnsureAppIconInDir(tempHome, mockIcon)

	if iconPath == "" {
		t.Fatalf("expected non-empty icon path")
	}

	if _, err := os.Stat(iconPath); err != nil {
		t.Fatalf("expected icon file to exist at %s: %v", iconPath, err)
	}

	if runtime.GOOS == "linux" {
		appsDir := filepath.Join(tempHome, ".local", "share", "applications")
		for _, name := range []string{
			service.LinuxAppID + ".desktop",
			"org.wails.devtool.desktop",
			"devtool.desktop",
		} {
			desktopFile := filepath.Join(appsDir, name)
			data, err := os.ReadFile(desktopFile)
			if err != nil {
				t.Errorf("expected linux desktop file to exist at %s: %v", desktopFile, err)
				continue
			}
			content := string(data)
			for _, want := range []string{
				"Exec=",
				"Icon=" + iconPath,
				"StartupNotify=true",
				"StartupWMClass=" + service.LinuxAppID,
			} {
				if !strings.Contains(content, want) {
					t.Errorf("%s missing %q; got:\n%s", name, want, content)
				}
			}
		}
	}
}

func TestEnsureAppIcon_HealsLegacyDesktopEntryAndPreservesCustom(t *testing.T) {
	tempHome := t.TempDir()
	appsDir := filepath.Join(tempHome, ".local", "share", "applications")
	if err := os.MkdirAll(appsDir, 0755); err != nil {
		t.Fatalf("mkdir apps dir: %v", err)
	}

	legacyEntry := `[Desktop Entry]
Type=Application
Name=DevTool
Comment=Cross-platform CLI & Desktop workstation control center for developers
Icon=/old/path/appicon.png
Terminal=false
Categories=Development;
StartupWMClass=devtool
`
	legacyPath := filepath.Join(appsDir, "devtool.desktop")
	if err := os.WriteFile(legacyPath, []byte(legacyEntry), 0644); err != nil {
		t.Fatalf("write legacy desktop file: %v", err)
	}

	customEntry := `[Desktop Entry]
Type=Application
Name=DevTool Custom
Exec=/custom/bin/devtool
Icon=/custom/icon.png
StartupNotify=true
StartupWMClass=` + service.LinuxAppID + `
`
	customPath := filepath.Join(appsDir, service.LinuxAppID+".desktop")
	if err := os.WriteFile(customPath, []byte(customEntry), 0644); err != nil {
		t.Fatalf("write custom desktop file: %v", err)
	}

	iconPath := service.EnsureAppIconInDir(tempHome, []byte("fake-png-content-for-testing"))
	if iconPath == "" {
		t.Fatalf("expected non-empty icon path")
	}

	if runtime.GOOS == "linux" {
		repairedBytes, err := os.ReadFile(legacyPath)
		if err != nil {
			t.Fatalf("read repaired desktop file: %v", err)
		}
		repaired := string(repairedBytes)
		for _, want := range []string{
			"Exec=",
			"Icon=" + iconPath,
			"StartupNotify=true",
			"StartupWMClass=" + service.LinuxAppID,
		} {
			if !strings.Contains(repaired, want) {
				t.Errorf("repaired legacy desktop file missing %q; got:\n%s", want, repaired)
			}
		}

		preservedBytes, err := os.ReadFile(customPath)
		if err != nil {
			t.Fatalf("read custom desktop file: %v", err)
		}
		if string(preservedBytes) != customEntry {
			t.Errorf("expected valid custom desktop file to be preserved; got:\n%s", string(preservedBytes))
		}
	}
}

func TestFormatDesktopExec(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "plain path",
			in:   "/usr/local/bin/devtool",
			want: "/usr/local/bin/devtool",
		},
		{
			name: "path with spaces",
			in:   "/opt/My Apps/devtool",
			want: `"/opt/My Apps/devtool"`,
		},
		{
			name: "path with percent and quotes",
			in:   `/opt/dev 100%/bin/"devtool"`,
			want: `"/opt/dev 100%%/bin/\"devtool\""`,
		},
		{
			name: "empty fallback",
			in:   "   ",
			want: "devtool",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := service.FormatDesktopExec(tc.in); got != tc.want {
				t.Errorf("FormatDesktopExec(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
