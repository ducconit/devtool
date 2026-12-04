package service

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/gen2brain/beeep"
)

// LinuxAppID is the canonical reverse-DNS application ID used for GTK, Wayland app_id,
// D-Bus single-instance locking, and XDG desktop entry matching.
const LinuxAppID = "dev.devtool.app"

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
	registerLinuxDesktopEntryWithExec(home, iconPath, resolveExecutablePath())
}

func resolveExecutablePath() string {
	exe, err := os.Executable()
	if err != nil || strings.TrimSpace(exe) == "" {
		return "devtool"
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && strings.TrimSpace(resolved) != "" {
		return resolved
	}
	return exe
}

// FormatDesktopExec formats an executable path for an XDG Desktop Entry Exec= key,
// escaping field-code '%' markers and quoting paths with whitespace or reserved characters.
func FormatDesktopExec(execPath string) string {
	p := strings.TrimSpace(execPath)
	if p == "" {
		return "devtool"
	}
	needsQuotes := false
	for _, r := range p {
		switch r {
		case ' ', '\t', '\n', '\r', '"', '\'', '\\', '>', '<', '~', '|', '&', ';', '$', '*', '?', '#', '(', ')', '`':
			needsQuotes = true
		}
		if needsQuotes {
			break
		}
	}
	p = strings.ReplaceAll(p, "%", "%%")
	if !needsQuotes {
		return p
	}
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"`", "\\`",
		`$`, `\$`,
	)
	return `"` + replacer.Replace(p) + `"`
}

func registerLinuxDesktopEntryWithExec(home, iconPath, execPath string) {
	appsDir := filepath.Join(home, ".local", "share", "applications")
	_ = os.MkdirAll(appsDir, 0755)

	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Version=1.0
Name=DevTool
Comment=Cross-platform CLI & Desktop workstation control center for developers
Exec=%s
Icon=%s
Terminal=false
Categories=Development;
StartupNotify=true
StartupWMClass=%s
`, FormatDesktopExec(execPath), iconPath, LinuxAppID)

	desktopPaths := []string{
		filepath.Join(appsDir, LinuxAppID+".desktop"),
		filepath.Join(appsDir, "org.wails.devtool.desktop"),
		filepath.Join(appsDir, "devtool.desktop"),
	}

	for _, p := range desktopPaths {
		if shouldRewriteDesktopEntry(p) {
			_ = os.WriteFile(p, []byte(content), 0644)
		}
	}
}

func shouldRewriteDesktopEntry(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return true
	}
	content := string(data)
	if !hasDesktopKey(content, "Exec=") {
		return true
	}
	hasLegacyWMClass := false
	hasCanonicalWMClass := false
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "StartupWMClass=devtool" {
			hasLegacyWMClass = true
		}
		if trimmed == "StartupWMClass="+LinuxAppID {
			hasCanonicalWMClass = true
		}
	}
	return hasLegacyWMClass && !hasCanonicalWMClass
}

func hasDesktopKey(content, prefix string) bool {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, prefix) && strings.TrimSpace(strings.TrimPrefix(trimmed, prefix)) != "" {
			return true
		}
	}
	return false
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
