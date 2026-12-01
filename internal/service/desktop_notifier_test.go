package service_test

import (
	"os"
	"path/filepath"
	"runtime"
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
		desktopFile := filepath.Join(tempHome, ".local", "share", "applications", "org.wails.devtool.desktop")
		if _, err := os.Stat(desktopFile); err != nil {
			t.Errorf("expected linux desktop file to exist at %s: %v", desktopFile, err)
		}
	}
}
