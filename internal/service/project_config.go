package service

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"devtool/internal/domain"
	"go.yaml.in/yaml/v3"
)

const maxDevToolYMLBytes = 256 * 1024

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func slugifyProjectName(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	lastDash := false
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	res := strings.Trim(b.String(), "-")
	if res == "" {
		return "project"
	}
	return res
}

func deriveProjectCode(name string) string {
	var letters []byte
	for _, r := range strings.ToUpper(strings.TrimSpace(name)) {
		if r >= 'A' && r <= 'Z' || (r >= '0' && r <= '9') {
			letters = append(letters, byte(r))
			if len(letters) >= 2 {
				break
			}
		}
	}
	if len(letters) == 0 {
		return "PR"
	}
	return string(letters)
}

func detectGitInfo(dir string) (bool, string) {
	gitDotPath := filepath.Join(dir, ".git")
	info, err := os.Stat(gitDotPath)
	if err != nil {
		return false, ""
	}

	var headPath string
	if info.IsDir() {
		headPath = filepath.Join(gitDotPath, "HEAD")
	} else {
		f, openErr := os.Open(gitDotPath)
		if openErr != nil {
			return false, ""
		}
		raw, readErr := io.ReadAll(io.LimitReader(f, 1024))
		_ = f.Close()
		if readErr != nil {
			return false, ""
		}
		line := strings.TrimSpace(string(raw))
		if len(line) < 7 || !strings.EqualFold(line[:7], "gitdir:") {
			return false, ""
		}
		target := strings.TrimSpace(line[7:])
		if target == "" {
			return false, ""
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(dir, target)
		}
		headPath = filepath.Join(filepath.Clean(target), "HEAD")
	}

	f, err := os.Open(headPath)
	if err != nil {
		return false, ""
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, 256))
	if err != nil {
		return true, "HEAD"
	}
	trimmed := strings.TrimSpace(string(data))
	const prefix = "ref: refs/heads/"
	if strings.HasPrefix(trimmed, prefix) {
		branch := strings.TrimSpace(strings.TrimPrefix(trimmed, prefix))
		if branch != "" {
			return true, branch
		}
	}
	if len(trimmed) >= 7 {
		return true, trimmed[:7]
	}
	return true, "HEAD"
}

var skipLanguageScanDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	"dist":         true,
	"build":        true,
	"target":       true,
	".next":        true,
	".nuxt":        true,
	".venv":        true,
	"venv":         true,
	"__pycache__":  true,
	"bin":          true,
	"coverage":     true,
	".cache":       true,
	".idea":        true,
	".vscode":      true,
}

var manifestLanguageWeights = map[string]string{
	"go.mod":              "Go",
	"tsconfig.json":       "TypeScript",
	"pyproject.toml":      "Python",
	"requirements.txt":    "Python",
	"pipfile":             "Python",
	"composer.json":       "PHP",
	"cargo.toml":          "Rust",
	"pom.xml":             "Java",
	"build.gradle":        "Java",
	"build.gradle.kts":    "Kotlin",
	"gemfile":             "Ruby",
	"pubspec.yaml":        "Dart",
	"package.swift":       "Swift",
	"dockerfile":          "Docker",
	"docker-compose.yml":  "Docker",
	"docker-compose.yaml": "Docker",
	"compose.yml":         "Docker",
}

var extLanguageWeights = map[string]string{
	".go":     "Go",
	".ts":     "TypeScript",
	".tsx":    "TypeScript",
	".mts":    "TypeScript",
	".cts":    "TypeScript",
	".js":     "JavaScript",
	".jsx":    "JavaScript",
	".mjs":    "JavaScript",
	".cjs":    "JavaScript",
	".vue":    "Vue",
	".svelte": "Svelte",
	".html":   "HTML",
	".htm":    "HTML",
	".css":    "CSS",
	".scss":   "CSS",
	".sass":   "CSS",
	".less":   "CSS",
	".py":     "Python",
	".php":    "PHP",
	".rs":     "Rust",
	".java":   "Java",
	".kt":     "Kotlin",
	".kts":    "Kotlin",
	".cs":     "C#",
	".csproj": "C#",
	".c":      "C / C++",
	".h":      "C / C++",
	".cpp":    "C / C++",
	".cc":     "C / C++",
	".hpp":    "C / C++",
	".rb":     "Ruby",
	".dart":   "Dart",
	".swift":  "Swift",
	".sql":    "SQL",
	".sh":     "Shell",
	".bash":   "Shell",
	".zsh":    "Shell",
}

func detectProjectLanguages(dir string) []string {
	scores := make(map[string]int)
	visited := 0
	const maxEntries = 2000

	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		visited++
		if visited > maxEntries {
			return fs.SkipAll
		}

		rel, relErr := filepath.Rel(dir, p)
		if relErr != nil {
			return nil
		}
		if rel == "." {
			return nil
		}

		depth := strings.Count(filepath.ToSlash(rel), "/") + 1
		name := d.Name()
		if d.IsDir() {
			if skipLanguageScanDirs[name] || strings.HasPrefix(name, ".") || depth > 3 {
				return filepath.SkipDir
			}
			return nil
		}
		if depth > 4 {
			return nil
		}

		lowerName := strings.ToLower(name)
		if lang, ok := manifestLanguageWeights[lowerName]; ok {
			scores[lang] += 3
		}
		ext := strings.ToLower(filepath.Ext(lowerName))
		if lang, ok := extLanguageWeights[ext]; ok {
			scores[lang] += 1
		}
		return nil
	})

	langs := make([]string, 0, len(scores))
	for lang := range scores {
		langs = append(langs, lang)
	}
	sort.Slice(langs, func(i, j int) bool {
		if scores[langs[i]] != scores[langs[j]] {
			return scores[langs[i]] > scores[langs[j]]
		}
		return langs[i] < langs[j]
	})
	return langs
}

func detectProjectRuntime(dir string) string {
	hasGo := fileExists(filepath.Join(dir, "go.mod"))
	hasFrontendVite := fileExists(filepath.Join(dir, "frontend", "package.json"))
	switch {
	case hasGo && hasFrontendVite:
		return "Go + Vite"
	case hasGo:
		return "Go"
	case fileExists(filepath.Join(dir, "composer.json")):
		return "PHP"
	case fileExists(filepath.Join(dir, "Cargo.toml")):
		return "Rust"
	case fileExists(filepath.Join(dir, "pyproject.toml")) || fileExists(filepath.Join(dir, "requirements.txt")):
		return "Python"
	case fileExists(filepath.Join(dir, "package.json")):
		return "Node.js"
	default:
		return "Go 1.27"
	}
}

func appendUniqueStrings(dst []string, items ...string) []string {
	seen := make(map[string]bool, len(dst)+len(items))
	for _, existing := range dst {
		seen[existing] = true
	}
	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		dst = append(dst, trimmed)
	}
	return dst
}

func (s *systemService) InspectProjectDirectory(_ context.Context, dirPath string) (domain.ProjectDirectoryInspection, error) {
	trimmed := strings.TrimSpace(dirPath)
	if trimmed == "" {
		return domain.ProjectDirectoryInspection{}, fmt.Errorf("%w: directory path is required", domain.ErrInvalidState)
	}

	expanded, err := expandHostVolumePath(trimmed)
	if err != nil {
		return domain.ProjectDirectoryInspection{}, err
	}
	if !dirExists(expanded) {
		return domain.ProjectDirectoryInspection{}, fmt.Errorf("%w: directory %q does not exist", domain.ErrInvalidState, expanded)
	}

	folderName := filepath.Base(expanded)
	slug := slugifyProjectName(folderName)
	hasGit, branch := detectGitInfo(expanded)
	out := domain.ProjectDirectoryInspection{
		Path:         expanded,
		FolderName:   folderName,
		Name:         folderName,
		Code:         deriveProjectCode(folderName),
		Domain:       slug + ".test",
		UseHTTPS:     false,
		HasGit:       hasGit,
		Branch:       branch,
		Runtime:      detectProjectRuntime(expanded),
		Languages:    detectProjectLanguages(expanded),
		DatabaseRefs: []string{},
		ServiceRefs:  []string{},
	}

	for _, candidate := range []string{"devtool.yml", "devtool.yaml"} {
		cfgPath := filepath.Join(expanded, candidate)
		if !fileExists(cfgPath) {
			continue
		}

		f, openErr := os.Open(cfgPath)
		if openErr != nil {
			return out, fmt.Errorf("open %s: %w", cfgPath, openErr)
		}
		data, readErr := io.ReadAll(io.LimitReader(f, maxDevToolYMLBytes+1))
		_ = f.Close()
		if readErr != nil {
			return out, fmt.Errorf("read %s: %w", cfgPath, readErr)
		}
		if len(data) > maxDevToolYMLBytes {
			return out, fmt.Errorf("%w: %s exceeds 256KB limit", domain.ErrInvalidState, candidate)
		}

		var cfg domain.DevToolProjectConfig
		if yErr := yaml.Unmarshal(data, &cfg); yErr != nil {
			return out, fmt.Errorf("%w: parse %s: %v", domain.ErrInvalidState, candidate, yErr)
		}

		out.HasConfigFile = true
		out.ConfigFilePath = cfgPath
		if v := strings.TrimSpace(cfg.Name); v != "" {
			out.Name = v
		}
		if v := strings.TrimSpace(cfg.Code); v != "" {
			out.Code = strings.ToUpper(v)
			if len(out.Code) > 3 {
				out.Code = out.Code[:3]
			}
		} else if strings.TrimSpace(cfg.Name) != "" {
			out.Code = deriveProjectCode(out.Name)
		}

		if cfg.HTTPS {
			out.UseHTTPS = true
		}
		if v := strings.TrimSpace(cfg.Domain); v != "" {
			lower := strings.ToLower(v)
			switch {
			case strings.HasPrefix(lower, "https://"):
				out.UseHTTPS = true
				out.Domain = v[len("https://"):]
			case strings.HasPrefix(lower, "http://"):
				out.Domain = v[len("http://"):]
			default:
				out.Domain = v
			}
		} else if strings.TrimSpace(cfg.Name) != "" {
			out.Domain = slugifyProjectName(out.Name) + ".test"
		}

		if v := strings.TrimSpace(cfg.Branch); v != "" {
			out.Branch = v
		}
		if v := strings.TrimSpace(cfg.Runtime); v != "" {
			out.Runtime = v
		}

		out.DatabaseRefs = appendUniqueStrings(out.DatabaseRefs, cfg.Database)
		out.DatabaseRefs = appendUniqueStrings(out.DatabaseRefs, cfg.Databases...)
		out.ServiceRefs = appendUniqueStrings(out.ServiceRefs, cfg.Services...)
		break
	}

	return out, nil
}

// CreateProjectDirectory creates dirPath (expanding leading ~/ safely) if it does not already exist.
func (s *systemService) CreateProjectDirectory(_ context.Context, dirPath string) (string, error) {
	trimmed := strings.TrimSpace(dirPath)
	if trimmed == "" {
		return "", fmt.Errorf("%w: directory path is required", domain.ErrInvalidState)
	}

	expanded, err := expandHostVolumePath(trimmed)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(expanded) {
		return "", fmt.Errorf("%w: project directory %q must be an absolute path or start with ~/", domain.ErrInvalidState, trimmed)
	}
	if expanded == filepath.Dir(expanded) {
		return "", fmt.Errorf("%w: cannot use filesystem root %q as project directory", domain.ErrInvalidState, expanded)
	}
	if home, hErr := os.UserHomeDir(); hErr == nil && expanded == filepath.Clean(home) {
		return "", fmt.Errorf("%w: cannot use home directory %q directly as project directory", domain.ErrInvalidState, expanded)
	}

	if info, statErr := os.Stat(expanded); statErr == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("%w: path %q exists and is not a directory", domain.ErrInvalidState, expanded)
		}
		return expanded, nil
	} else if !os.IsNotExist(statErr) {
		return "", fmt.Errorf("stat project directory %q: %w", expanded, statErr)
	}

	if mkErr := os.MkdirAll(expanded, 0o755); mkErr != nil {
		return "", fmt.Errorf("create project directory %q: %w", expanded, mkErr)
	}
	return expanded, nil
}
