package service

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/gen2brain/beeep"
)

// EnsureAppIcon ensures the app icon is persisted to disk and desktop integration is established.
func EnsureAppIcon(iconBytes []byte) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return EnsureAppIconInDir(home, iconBytes)
}

// EnsureAppIconInDir persists the app icon to a specific home directory root (useful for tests and isolated environments).
func EnsureAppIconInDir(homeDir string, iconBytes []byte) string {
	beeep.AppName = "DevTool"
	if len(iconBytes) == 0 || homeDir == "" {
		return ""
	}

	appDir := filepath.Join(homeDir, ".devtool")
	_ = os.MkdirAll(appDir, 0700)
	iconPath := filepath.Join(appDir, "appicon.png")

	// Write or update icon file if needed
	if info, err := os.Stat(iconPath); err != nil || info.Size() != int64(len(iconBytes)) {
		_ = os.WriteFile(iconPath, iconBytes, 0644)
	}

	// On Linux, register .desktop files for desktop notification name & icon resolution in GNOME/KDE
	if runtime.GOOS == "linux" {
		registerLinuxDesktopEntry(homeDir, iconPath)
	}

	return iconPath
}

func registerLinuxDesktopEntry(home, iconPath string) {
	appsDir := filepath.Join(home, ".local", "share", "applications")
	_ = os.MkdirAll(appsDir, 0755)

	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=DevTool
Comment=Cross-platform CLI & Desktop workstation control center for developers
Icon=%s
Terminal=false
Categories=Development;
StartupWMClass=devtool
`, iconPath)

	desktopPaths := []string{
		filepath.Join(appsDir, "org.wails.devtool.desktop"),
		filepath.Join(appsDir, "devtool.desktop"),
	}

	for _, p := range desktopPaths {
		if _, err := os.Stat(p); err != nil {
			_ = os.WriteFile(p, []byte(content), 0644)
		}
	}
}

// OSDesktopNotifier sends native desktop notifications via the operating system notification subsystem.
type OSDesktopNotifier struct {
	iconPath string
}

// NewOSDesktopNotifier creates a real OS desktop notifier.
func NewOSDesktopNotifier(iconPath string) *OSDesktopNotifier {
	beeep.AppName = "DevTool"
	return &OSDesktopNotifier{iconPath: iconPath}
}

// Alert delivers a notification with an audio chime.
func (n *OSDesktopNotifier) Alert(title, message, iconPath string) error {
	if iconPath == "" {
		iconPath = n.iconPath
	}
	return beeep.Alert(title, message, iconPath)
}

// Notify delivers a silent banner notification.
func (n *OSDesktopNotifier) Notify(title, message, iconPath string) error {
	if iconPath == "" {
		iconPath = n.iconPath
	}
	return beeep.Notify(title, message, iconPath)
}

// MockDesktopNotifier is an in-memory implementation for testing without invoking OS popups.
type MockDesktopNotifier struct {
	mu           sync.Mutex
	AlertCalls   []NotificationCall
	NotifyCalls  []NotificationCall
	SimulateErr  error
}

// NotificationCall records a call to Alert or Notify.
type NotificationCall struct {
	Title    string
	Message  string
	IconPath string
}

// NewMockDesktopNotifier creates a mock desktop notifier.
func NewMockDesktopNotifier() *MockDesktopNotifier {
	return &MockDesktopNotifier{
		AlertCalls:  make([]NotificationCall, 0),
		NotifyCalls: make([]NotificationCall, 0),
	}
}

// Alert records the alert call.
func (m *MockDesktopNotifier) Alert(title, message, iconPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SimulateErr != nil {
		return m.SimulateErr
	}
	m.AlertCalls = append(m.AlertCalls, NotificationCall{
		Title:    title,
		Message:  message,
		IconPath: iconPath,
	})
	return nil
}

// Notify records the notify call.
func (m *MockDesktopNotifier) Notify(title, message, iconPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.SimulateErr != nil {
		return m.SimulateErr
	}
	m.NotifyCalls = append(m.NotifyCalls, NotificationCall{
		Title:    title,
		Message:  message,
		IconPath: iconPath,
	})
	return nil
}
