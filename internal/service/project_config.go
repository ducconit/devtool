package service

import (
	"context"
	"encoding/json"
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

const (
	maxDevToolYMLBytes        = 256 * 1024
	maxFrameworkManifestBytes = 256 * 1024
)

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

var frameworkPriority = map[string]int{
	"Laravel":      10,
	"Next.js":      11,
	"Nuxt.js":      12,
	"NestJS":       13,
	"Medusa.js":    14,
	"Vue.js":       15,
	"React":        16,
	"Express":      17,
	"Fastify":      18,
	"Hono":         19,
	"SvelteKit":    20,
	"Remix":        21,
	"Astro":        22,
	"Angular":      23,
	"Django":       24,
	"FastAPI":      25,
	"Flask":        26,
	"Spring Boot":  27,
	"Ruby on Rails": 28,
	"Symfony":      29,
	"Wails":        30,
	"Echo":         31,
	"Gin":          32,
	"Fiber":        33,
	"Chi":          34,
	"Flutter":      35,
	"Electron":     36,
	"Tauri":        37,
	"Svelte":       38,
	"SolidStart":   39,
	"SolidJS":      40,
	"Preact":       41,
	"Gatsby":       42,
	"Koa":          43,
	"AdonisJS":     44,
	"Elysia":       45,
	"Strapi":       46,
	"Payload CMS":  47,
	"Expo":         48,
	"React Native": 49,
	"Filament":     50,
	"Livewire":     51,
	"Inertia.js":   52,
	"CodeIgniter":  53,
	"CakePHP":      54,
	"Yii":          55,
	"WordPress":    56,
	"Frappe":       57,
	"aiohttp":      58,
	"Axum":         59,
	"Actix Web":    60,
	"Rocket":       61,
	"Sinatra":      62,
	"Quarkus":      63,
	"Micronaut":    64,
	"gRPC":         65,
	"Vite":         90,
}

var packageJSONRules = []struct {
	pkg       string
	framework string
}{
	{"next", "Next.js"},
	{"nuxt", "Nuxt.js"},
	{"nuxt3", "Nuxt.js"},
	{"@medusajs/medusa", "Medusa.js"},
	{"@medusajs/framework", "Medusa.js"},
	{"@medusajs/core-flows", "Medusa.js"},
	{"@nestjs/core", "NestJS"},
	{"@sveltejs/kit", "SvelteKit"},
	{"@remix-run/react", "Remix"},
	{"@remix-run/node", "Remix"},
	{"astro", "Astro"},
	{"@angular/core", "Angular"},
	{"gatsby", "Gatsby"},
	{"@solidjs/start", "SolidStart"},
	{"solid-start", "SolidStart"},
	{"vue", "Vue.js"},
	{"react", "React"},
	{"react-dom", "React"},
	{"svelte", "Svelte"},
	{"solid-js", "SolidJS"},
	{"preact", "Preact"},
	{"express", "Express"},
	{"fastify", "Fastify"},
	{"hono", "Hono"},
	{"koa", "Koa"},
	{"@adonisjs/core", "AdonisJS"},
	{"elysia", "Elysia"},
	{"@strapi/strapi", "Strapi"},
	{"strapi", "Strapi"},
	{"payload", "Payload CMS"},
	{"electron", "Electron"},
	{"@tauri-apps/api", "Tauri"},
	{"@tauri-apps/cli", "Tauri"},
	{"expo", "Expo"},
	{"react-native", "React Native"},
}

var jsConfigFrameworkMarkers = map[string]string{
	"next.config.js":     "Next.js",
	"next.config.mjs":    "Next.js",
	"next.config.ts":     "Next.js",
	"next.config.cjs":    "Next.js",
	"nuxt.config.ts":     "Nuxt.js",
	"nuxt.config.js":     "Nuxt.js",
	"nuxt.config.mjs":    "Nuxt.js",
	"medusa-config.ts":   "Medusa.js",
	"medusa-config.js":   "Medusa.js",
	"medusa-config.mjs":  "Medusa.js",
	"medusa-config.cjs":  "Medusa.js",
	"nest-cli.json":      "NestJS",
	"angular.json":       "Angular",
	"astro.config.mjs":   "Astro",
	"astro.config.ts":    "Astro",
	"astro.config.js":    "Astro",
}

var composerRules = []struct {
	pkg       string
	framework string
}{
	{"laravel/framework", "Laravel"},
	{"laravel/lumen-framework", "Laravel"},
	{"symfony/framework-bundle", "Symfony"},
	{"filament/filament", "Filament"},
	{"livewire/livewire", "Livewire"},
	{"inertiajs/inertia-laravel", "Inertia.js"},
	{"codeigniter4/framework", "CodeIgniter"},
	{"cakephp/cakephp", "CakePHP"},
	{"yiisoft/yii2", "Yii"},
	{"yiisoft/yii3", "Yii"},
}

var goModRules = []struct {
	needle    string
	framework string
}{
	{"github.com/wailsapp/wails", "Wails"},
	{"github.com/labstack/echo", "Echo"},
	{"github.com/gin-gonic/gin", "Gin"},
	{"github.com/gofiber/fiber", "Fiber"},
	{"github.com/go-chi/chi", "Chi"},
	{"google.golang.org/grpc", "gRPC"},
}

func readBoundedFile(path string, limit int64) ([]byte, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return nil, false
	}
	return data, true
}

func isTokenBoundaryChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_' || b == '-'
}

func containsPackageToken(lowerContent, pkg string) bool {
	start := 0
	for {
		idx := strings.Index(lowerContent[start:], pkg)
		if idx < 0 {
			return false
		}
		abs := start + idx
		beforeOK := abs == 0 || !isTokenBoundaryChar(lowerContent[abs-1])
		afterPos := abs + len(pkg)
		afterOK := afterPos >= len(lowerContent) || !isTokenBoundaryChar(lowerContent[afterPos])
		if beforeOK && afterOK {
			return true
		}
		start = abs + len(pkg)
	}
}

func inspectPackageJSONFrameworks(data []byte, found map[string]bool) {
	var parsed struct {
		Dependencies     map[string]string `json:"dependencies"`
		DevDependencies  map[string]string `json:"devDependencies"`
		PeerDependencies map[string]string `json:"peerDependencies"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return
	}
	deps := make(map[string]bool, len(parsed.Dependencies)+len(parsed.DevDependencies)+len(parsed.PeerDependencies))
	for k := range parsed.Dependencies {
		deps[strings.ToLower(strings.TrimSpace(k))] = true
	}
	for k := range parsed.DevDependencies {
		deps[strings.ToLower(strings.TrimSpace(k))] = true
	}
	for k := range parsed.PeerDependencies {
		deps[strings.ToLower(strings.TrimSpace(k))] = true
	}

	for _, rule := range packageJSONRules {
		if deps[rule.pkg] {
			found[rule.framework] = true
		}
	}
	shadowedVite := deps["nuxt"] || deps["nuxt3"] || deps["astro"] || deps["@sveltejs/kit"]
	if deps["vite"] && !shadowedVite {
		found["Vite"] = true
	}
}

func inspectComposerJSONFrameworks(data []byte, found map[string]bool) {
	var parsed struct {
		Require    map[string]string `json:"require"`
		RequireDev map[string]string `json:"require-dev"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return
	}
	deps := make(map[string]bool, len(parsed.Require)+len(parsed.RequireDev))
	for k := range parsed.Require {
		deps[strings.ToLower(strings.TrimSpace(k))] = true
	}
	for k := range parsed.RequireDev {
		deps[strings.ToLower(strings.TrimSpace(k))] = true
	}

	for _, rule := range composerRules {
		if deps[rule.pkg] {
			found[rule.framework] = true
		}
	}
}

func detectProjectFrameworks(dir string) []string {
	found := make(map[string]bool)
	visited := 0
	const maxEntries = 500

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
		if fw, ok := jsConfigFrameworkMarkers[lowerName]; ok {
			found[fw] = true
			return nil
		}

		switch lowerName {
		case "package.json":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				inspectPackageJSONFrameworks(data, found)
			}
		case "composer.json":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				inspectComposerJSONFrameworks(data, found)
			}
		case "artisan":
			if fileExists(filepath.Join(filepath.Dir(p), "composer.json")) {
				found["Laravel"] = true
			}
		case "wp-config.php", "wp-config-sample.php":
			found["WordPress"] = true
		case "go.mod":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				lowerContent := strings.ToLower(string(data))
				for _, rule := range goModRules {
					if strings.Contains(lowerContent, rule.needle) {
						found[rule.framework] = true
					}
				}
			}
		case "pyproject.toml", "requirements.txt", "pipfile":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				lowerContent := strings.ToLower(string(data))
				for _, rule := range []struct {
					pkg string
					fw  string
				}{
					{"django", "Django"},
					{"fastapi", "FastAPI"},
					{"flask", "Flask"},
					{"frappe", "Frappe"},
					{"aiohttp", "aiohttp"},
				} {
					if containsPackageToken(lowerContent, rule.pkg) {
						found[rule.fw] = true
					}
				}
			}
		case "manage.py":
			found["Django"] = true
		case "cargo.toml":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				lowerContent := strings.ToLower(string(data))
				for _, rule := range []struct {
					pkg string
					fw  string
				}{
					{"axum", "Axum"},
					{"actix-web", "Actix Web"},
					{"rocket", "Rocket"},
					{"tauri", "Tauri"},
				} {
					if containsPackageToken(lowerContent, rule.pkg) {
						found[rule.fw] = true
					}
				}
			}
		case "gemfile":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				lowerContent := strings.ToLower(string(data))
				if containsPackageToken(lowerContent, "rails") {
					found["Ruby on Rails"] = true
				}
				if containsPackageToken(lowerContent, "sinatra") {
					found["Sinatra"] = true
				}
			}
		case "pom.xml", "build.gradle", "build.gradle.kts":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				lowerContent := strings.ToLower(string(data))
				if strings.Contains(lowerContent, "spring-boot") {
					found["Spring Boot"] = true
				}
				if strings.Contains(lowerContent, "quarkus") {
					found["Quarkus"] = true
				}
				if strings.Contains(lowerContent, "micronaut") {
					found["Micronaut"] = true
				}
			}
		case "pubspec.yaml":
			if data, ok := readBoundedFile(p, maxFrameworkManifestBytes); ok {
				lowerContent := strings.ToLower(string(data))
				if strings.Contains(lowerContent, "sdk: flutter") || strings.Contains(lowerContent, "sdk:flutter") {
					found["Flutter"] = true
				}
			}
		}
		return nil
	})

	frameworks := make([]string, 0, len(found))
	for fw := range found {
		frameworks = append(frameworks, fw)
	}
	sort.Slice(frameworks, func(i, j int) bool {
		pi, okI := frameworkPriority[frameworks[i]]
		if !okI {
			pi = 100
		}
		pj, okJ := frameworkPriority[frameworks[j]]
		if !okJ {
			pj = 100
		}
		if pi != pj {
			return pi < pj
		}
		return frameworks[i] < frameworks[j]
	})
	return frameworks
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
		Frameworks:   detectProjectFrameworks(expanded),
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
