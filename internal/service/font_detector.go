package service

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// FontDetector defines the Strategy interface for detecting system and fallback fonts.
type FontDetector interface {
	DetectFonts(ctx context.Context) []string
}

// Curated baseline fonts guaranteed to exist or act as clean cross-platform fallbacks.
var curatedBaselineFonts = []string{
	"Arial",
	"Cascadia Code",
	"Consolas",
	"Courier New",
	"DejaVu Sans",
	"DejaVu Sans Mono",
	"Fira Code",
	"Georgia",
	"Impact",
	"Inter",
	"JetBrains Mono",
	"Menlo",
	"Monaco",
	"Noto Sans",
	"Open Sans",
	"Plus Jakarta Sans",
	"Roboto",
	"Segoe UI",
	"Source Code Pro",
	"Times New Roman",
	"Trebuchet MS",
	"Ubuntu",
	"Ubuntu Mono",
	"Verdana",
}

// SystemFontDetector is the concrete Strategy implementation using OS utilities and directory scans.
type SystemFontDetector struct {
	cachedFonts []string
	mu          sync.RWMutex
}

// NewSystemFontDetector creates a new SystemFontDetector instance.
func NewSystemFontDetector() *SystemFontDetector {
	return &SystemFontDetector{}
}

// DetectFonts scans host system fonts with thread-safe caching.
func (d *SystemFontDetector) DetectFonts(ctx context.Context) []string {
	d.mu.RLock()
	if len(d.cachedFonts) > 0 {
		out := make([]string, len(d.cachedFonts))
		copy(out, d.cachedFonts)
		d.mu.RUnlock()
		return out
	}
	d.mu.RUnlock()

	fonts := d.scanSystemFonts(ctx)

	d.mu.Lock()
	d.cachedFonts = fonts
	d.mu.Unlock()

	out := make([]string, len(fonts))
	copy(out, fonts)
	return out
}

func (d *SystemFontDetector) scanSystemFonts(ctx context.Context) []string {
	fontSet := make(map[string]struct{})

	// Add curated baselines
	for _, f := range curatedBaselineFonts {
		fontSet[f] = struct{}{}
	}

	// 1. Linux/Unix with fontconfig fc-list
	if fcPath, err := exec.LookPath("fc-list"); err == nil && fcPath != "" {
		ctxTimeout, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctxTimeout, "fc-list", ":", "family")
		if output, err := cmd.Output(); err == nil {
			lines := strings.Split(string(output), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" {
					continue
				}
				// fc-list separates aliases by comma
				parts := strings.Split(line, ",")
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p != "" && !strings.HasPrefix(p, ".") && !strings.HasPrefix(p, "@") {
						fontSet[p] = struct{}{}
					}
				}
			}
		}
	}

	// 2. Directory scanning for macOS / Windows if fc-list wasn't available
	var fontDirs []string
	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		fontDirs = []string{
			"/System/Library/Fonts",
			"/Library/Fonts",
			filepath.Join(home, "Library", "Fonts"),
		}
	case "windows":
		winDir := os.Getenv("WINDIR")
		if winDir == "" {
			winDir = `C:\Windows`
		}
		fontDirs = []string{filepath.Join(winDir, "Fonts")}
	}

	for _, dir := range fontDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			ext := strings.ToLower(filepath.Ext(name))
			if ext == ".ttf" || ext == ".otf" || ext == ".ttc" || ext == ".dfont" {
				base := strings.TrimSuffix(name, filepath.Ext(name))
				cleanName := cleanFontFileName(base)
				if cleanName != "" {
					fontSet[cleanName] = struct{}{}
				}
			}
		}
	}

	result := make([]string, 0, len(fontSet))
	for f := range fontSet {
		result = append(result, f)
	}

	slices.SortFunc(result, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})

	return result
}

var fontVariants = [...]string{
	"Regular", "Bold", "Italic", "SemiBold", "Light",
	"Medium", "Black", "Thin", "ExtraLight", "ExtraBold",
}

func cleanFontFileName(name string) string {
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")
	for _, v := range fontVariants {
		name = strings.TrimSuffix(name, " "+v)
		name = strings.TrimSuffix(name, v)
	}
	return strings.TrimSpace(name)
}
