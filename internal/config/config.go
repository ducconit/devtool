package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/ducconit/devtool/internal/diagnostic"
)

var candidateFilenames = []string{".devtool.yml", ".devtool.yaml"}

// GlobalConfig holds settings shared across all devtool binaries.
type GlobalConfig struct {
	Exclude []string            `yaml:"exclude"`
	FailOn  diagnostic.Severity `yaml:"fail_on"`
}

// DefaultGlobal returns the zero-config global defaults.
func DefaultGlobal() GlobalConfig {
	return GlobalConfig{
		Exclude: []string{"**/vendor/**", "**/*_gen.go", "**/*.pb.go"},
		FailOn:  diagnostic.SeverityWarn,
	}
}

// File represents a loaded (or default) .devtool.yml configuration.
type File struct {
	Path     string
	Global   GlobalConfig
	sections map[string]yaml.Node
}

// Load resolves and parses .devtool.yml. If explicitPath is empty, it walks
// upward from startDir up to the module/git root (or filesystem root). When no
// config file exists in auto-discovery mode, zero-config defaults are returned.
func Load(explicitPath, startDir string) (*File, error) {
	cfg := &File{
		Global:   DefaultGlobal(),
		sections: make(map[string]yaml.Node),
	}

	var path string
	if explicitPath != "" {
		info, err := os.Stat(explicitPath)
		if err != nil {
			return nil, fmt.Errorf("load config %q: %w", explicitPath, err)
		}
		if info.IsDir() {
			return nil, fmt.Errorf("load config %q: path is a directory", explicitPath)
		}
		path = explicitPath
	} else {
		found, err := discover(startDir)
		if err != nil {
			return nil, err
		}
		if found == "" {
			return cfg, nil
		}
		path = found
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var rawSections map[string]yaml.Node
	if err := yaml.Unmarshal(data, &rawSections); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}

	cfg.Path = path
	if rawSections != nil {
		cfg.sections = rawSections
	}

	if globalNode, ok := cfg.sections["global"]; ok {
		if err := globalNode.Decode(&cfg.Global); err != nil {
			return nil, fmt.Errorf("decode global config in %q: %w", path, err)
		}
		if _, err := diagnostic.ParseSeverity(string(cfg.Global.FailOn)); err != nil {
			return nil, fmt.Errorf("invalid global.fail_on in %q: %w", path, err)
		}
	}

	return cfg, nil
}

// DecodeSection decodes a tool-specific top-level key into out.
// If the section is not present in the config file, out is left unchanged.
func (f *File) DecodeSection(name string, out any) error {
	if f == nil || len(f.sections) == 0 {
		return nil
	}
	node, ok := f.sections[name]
	if !ok || node.Kind == 0 || node.Tag == "!!null" {
		return nil
	}
	if err := node.Decode(out); err != nil {
		return fmt.Errorf("decode %q config in %q: %w", name, f.Path, err)
	}
	return nil
}

func discover(startDir string) (string, error) {
	if startDir == "" {
		var err error
		startDir, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve working directory: %w", err)
		}
	}
	absDir, err := filepath.Abs(startDir)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path for %q: %w", startDir, err)
	}

	dir := absDir
	for {
		for _, name := range candidateFilenames {
			candidate := filepath.Join(dir, name)
			info, statErr := os.Stat(candidate)
			if statErr == nil && !info.IsDir() {
				return candidate, nil
			}
			if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
				return "", fmt.Errorf("stat %q: %w", candidate, statErr)
			}
		}

		if isRepoBoundary(dir) {
			return "", nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

func isRepoBoundary(dir string) bool {
	for _, marker := range []string{"go.mod", ".git"} {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return true
		}
	}
	return false
}
