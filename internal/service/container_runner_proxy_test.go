package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"devtool/internal/domain"
)

func TestServiceUIProxyManager_StripsFramingHeaders(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; script-src 'self'")
		if strings.HasPrefix(r.URL.Path, "/rustfs/console") {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<html><body><div id='app'>rustfs</div></body></html>")
			return
		}
		_, _ = io.WriteString(w, "ok:"+r.URL.RequestURI())
	}))
	defer upstream.Close()

	parsedURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("parse upstream url: %v", err)
	}
	port, err := strconv.Atoi(parsedURL.Port())
	if err != nil {
		t.Fatalf("parse upstream port: %v", err)
	}

	mgr := newServiceUIProxyManager()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = mgr.Shutdown(ctx)
	}()

	proxyURL, err := mgr.EnsureProxy("global-rustfs", port, serviceUIProxyOptions{
		DefaultPath:     "/rustfs/console/",
		RustFSAccessKey: "rustfsadmin",
		RustFSSecretKey: "rustfssecret",
	})
	if err != nil {
		t.Fatalf("EnsureProxy failed: %v", err)
	}
	if !strings.HasSuffix(proxyURL, "/rustfs/console/") {
		t.Fatalf("expected proxyURL to end with /rustfs/console/, got %q", proxyURL)
	}

	// 1. Root path redirects to DefaultPath
	baseURL := strings.TrimSuffix(proxyURL, "/rustfs/console/")
	noRedirectClient := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	redirResp, err := noRedirectClient.Get(baseURL + "/")
	if err != nil {
		t.Fatalf("GET / via proxy failed: %v", err)
	}
	_ = redirResp.Body.Close()
	if redirResp.StatusCode != http.StatusFound || redirResp.Header.Get("Location") != "/rustfs/console/" {
		t.Fatalf("expected 302 redirect to /rustfs/console/, got status=%d loc=%q", redirResp.StatusCode, redirResp.Header.Get("Location"))
	}

	// 2. HTML response gets auto-login script injected & framing headers stripped
	htmlResp, err := http.Get(proxyURL + "auth/login/")
	if err != nil {
		t.Fatalf("GET console login failed: %v", err)
	}
	htmlBody, _ := io.ReadAll(htmlResp.Body)
	_ = htmlResp.Body.Close()
	htmlStr := string(htmlBody)
	if !strings.Contains(htmlStr, `data-devtool-autologin="rustfs"`) || !strings.Contains(htmlStr, `"rustfsadmin"`) {
		t.Fatalf("expected injected autologin script in HTML, got %q", htmlStr)
	}
	if xfo := htmlResp.Header.Get("X-Frame-Options"); xfo != "" {
		t.Fatalf("expected X-Frame-Options stripped, got %q", xfo)
	}
	csp := htmlResp.Header.Get("Content-Security-Policy")
	if strings.Contains(strings.ToLower(csp), "frame-ancestors") {
		t.Fatalf("expected frame-ancestors stripped from CSP, got %q", csp)
	}
	if !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "script-src 'self'") {
		t.Fatalf("expected remaining CSP directives preserved, got %q", csp)
	}

	// 3. Updating credentials dynamically reflects on subsequent HTML responses
	_, err = mgr.EnsureProxy("global-rustfs", port, serviceUIProxyOptions{
		DefaultPath:     "/rustfs/console/",
		RustFSAccessKey: "custom_key",
		RustFSSecretKey: "custom_secret",
	})
	if err != nil {
		t.Fatalf("second EnsureProxy failed: %v", err)
	}
	updatedResp, err := http.Get(proxyURL + "auth/login/")
	if err != nil {
		t.Fatalf("GET after credential update failed: %v", err)
	}
	updatedBody, _ := io.ReadAll(updatedResp.Body)
	_ = updatedResp.Body.Close()
	if !strings.Contains(string(updatedBody), `"custom_key"`) {
		t.Fatalf("expected updated accessKey in HTML, got %q", string(updatedBody))
	}

	// 4. Non-HTML assets pass through without HTML script injection
	assetResp, err := http.Get(baseURL + "/assets/app.js?v=1")
	if err != nil {
		t.Fatalf("GET asset via proxy failed: %v", err)
	}
	defer assetResp.Body.Close()

	assetBody, _ := io.ReadAll(assetResp.Body)
	if string(assetBody) != "ok:/assets/app.js?v=1" {
		t.Fatalf("unexpected proxied body %q", string(assetBody))
	}
}

func TestContainerRunnerHelpers(t *testing.T) {
	parsed := parseContainerLogLine("2026-12-01T13:05:10.123456Z ERROR failed to bind port 5432")
	if parsed.Level != "ERROR" || !strings.Contains(parsed.Message, "failed to bind port") {
		t.Fatalf("unexpected parsed log line: %+v", parsed)
	}

	expanded, err := expandHostVolumePath("~/.devtool/volumes/postgres")
	if err != nil || !strings.Contains(expanded, ".devtool") {
		t.Fatalf("expandHostVolumePath failed: %q err=%v", expanded, err)
	}
	if _, err := expandHostVolumePath("~/../../etc/passwd"); err == nil {
		t.Fatal("expected traversal error")
	}

	if !isNamedVolume("devtool-rustfs-data") {
		t.Fatal("expected named volume detection")
	}
	if isNamedVolume("~/.devtool/volumes/rustfs") || isNamedVolume("./volumes/rustfs") {
		t.Fatal("did not expect host path to be classified as named volume")
	}

	if got := formatVolumeMountSpec("podman", "/home/user/.devtool/volumes/rustfs", "/data", false); got != "/home/user/.devtool/volumes/rustfs:/data:U" {
		t.Fatalf("expected podman :U suffix, got %q", got)
	}
	if got := formatVolumeMountSpec("docker", "/home/user/.devtool/volumes/rustfs", "/data", false); got != "/home/user/.devtool/volumes/rustfs:/data" {
		t.Fatalf("unexpected docker bind mount spec: %q", got)
	}
	if got := formatVolumeMountSpec("podman", "devtool-rustfs-data", "/data", true); got != "devtool-rustfs-data:/data" {
		t.Fatalf("unexpected podman named volume spec: %q", got)
	}

	imageCases := []struct {
		engine string
		in     string
		want   string
	}{
		{engine: "podman", in: "postgres:17.2-alpine", want: "docker.io/library/postgres:17.2-alpine"},
		{engine: "podman", in: "postgres@sha256:abcdef", want: "docker.io/library/postgres@sha256:abcdef"},
		{engine: "podman", in: "getmeili/meilisearch:latest", want: "docker.io/getmeili/meilisearch:latest"},
		{engine: "podman", in: "docker.io/getmeili/meilisearch:v1.12", want: "docker.io/getmeili/meilisearch:v1.12"},
		{engine: "podman", in: "ghcr.io/org/app:1.0", want: "ghcr.io/org/app:1.0"},
		{engine: "podman", in: "localhost:5000/myimg:dev", want: "localhost:5000/myimg:dev"},
		{engine: "docker", in: "getmeili/meilisearch:latest", want: "getmeili/meilisearch:latest"},
	}
	for _, tc := range imageCases {
		if got := qualifyImageName(tc.engine, tc.in); got != tc.want {
			t.Fatalf("qualifyImageName(%q, %q) = %q, want %q", tc.engine, tc.in, got, tc.want)
		}
	}
}

func TestServiceUIProxyManager_RootDefaultPathDoesNotRedirectLoop(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "deny")
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		if r.URL.Path == "/login" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<html><body><main>Grafana Login</main></body></html>")
			return
		}
		http.NotFound(w, r)
	}))
	defer upstream.Close()

	parsedURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("parse upstream url: %v", err)
	}
	port, err := strconv.Atoi(parsedURL.Port())
	if err != nil {
		t.Fatalf("parse upstream port: %v", err)
	}

	mgr := newServiceUIProxyManager()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = mgr.Shutdown(ctx)
	}()

	proxyURL, err := mgr.EnsureProxy("global-grafana", port, serviceUIProxyOptions{DefaultPath: "/"})
	if err != nil {
		t.Fatalf("EnsureProxy failed: %v", err)
	}
	if !strings.HasSuffix(proxyURL, "/") {
		t.Fatalf("expected proxyURL to end with /, got %q", proxyURL)
	}

	noRedirectClient := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	redirResp, err := noRedirectClient.Get(proxyURL)
	if err != nil {
		t.Fatalf("GET / via proxy failed: %v", err)
	}
	_ = redirResp.Body.Close()
	if redirResp.StatusCode != http.StatusFound || redirResp.Header.Get("Location") != "/login" {
		t.Fatalf("expected upstream 302 redirect to /login, got status=%d loc=%q", redirResp.StatusCode, redirResp.Header.Get("Location"))
	}
	if xfo := redirResp.Header.Get("X-Frame-Options"); xfo != "" {
		t.Fatalf("expected X-Frame-Options stripped on redirect, got %q", xfo)
	}

	loginResp, err := http.Get(proxyURL)
	if err != nil {
		t.Fatalf("GET / following redirect failed: %v", err)
	}
	body, _ := io.ReadAll(loginResp.Body)
	_ = loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Grafana Login") {
		t.Fatalf("expected 200 OK Grafana login page, got status=%d body=%q", loginResp.StatusCode, string(body))
	}
	if xfo := loginResp.Header.Get("X-Frame-Options"); xfo != "" {
		t.Fatalf("expected X-Frame-Options stripped on login HTML, got %q", xfo)
	}
}

func TestServiceUIProxyManager_GrafanaAutoLoginAndOriginRewrite(t *testing.T) {
	var seenOrigin string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenOrigin = r.Header.Get("Origin")
		w.Header().Set("X-Frame-Options", "deny")
		switch r.URL.Path {
		case "/login":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<html><body><main>Grafana</main></body></html>")
		case "/api/health":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"database":"ok"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	parsedURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("parse upstream url: %v", err)
	}
	port, err := strconv.Atoi(parsedURL.Port())
	if err != nil {
		t.Fatalf("parse upstream port: %v", err)
	}

	mgr := newServiceUIProxyManager()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = mgr.Shutdown(ctx)
	}()

	proxyURL, err := mgr.EnsureProxy("global-grafana", port, serviceUIProxyOptions{
		DefaultPath:     "/",
		GrafanaUsername: "admin",
		GrafanaPassword: "secret",
	})
	if err != nil {
		t.Fatalf("EnsureProxy failed: %v", err)
	}
	baseURL := strings.TrimSuffix(proxyURL, "/")

	// 1. Login HTML gets Grafana autologin script injected & X-Frame-Options stripped
	resp, err := http.Get(baseURL + "/login")
	if err != nil {
		t.Fatalf("GET /login failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	html := string(body)
	if !strings.Contains(html, `data-devtool-autologin="grafana"`) || !strings.Contains(html, `"admin"`) || !strings.Contains(html, `"secret"`) {
		t.Fatalf("expected Grafana autologin script with credentials, got %q", html)
	}
	if xfo := resp.Header.Get("X-Frame-Options"); xfo != "" {
		t.Fatalf("expected X-Frame-Options stripped, got %q", xfo)
	}

	// 2. JSON API response is never rewritten, and Origin header matching proxyURL is rewritten to target URL
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/health", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("new request failed: %v", err)
	}
	req.Header.Set("Origin", baseURL)
	apiResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/health failed: %v", err)
	}
	apiBody, _ := io.ReadAll(apiResp.Body)
	_ = apiResp.Body.Close()
	if strings.Contains(string(apiBody), "<script") {
		t.Fatalf("expected JSON response untouched, got %q", string(apiBody))
	}
	wantTargetOrigin := "http://127.0.0.1:" + parsedURL.Port()
	if seenOrigin != wantTargetOrigin {
		t.Fatalf("expected upstream Origin %q, got %q", wantTargetOrigin, seenOrigin)
	}

	// 3. Updating Grafana credentials dynamically reflects on subsequent HTML responses
	if _, err := mgr.EnsureProxy("global-grafana", port, serviceUIProxyOptions{
		DefaultPath:     "/",
		GrafanaUsername: "ops_admin",
		GrafanaPassword: "new_password",
	}); err != nil {
		t.Fatalf("second EnsureProxy failed: %v", err)
	}
	resp2, err := http.Get(baseURL + "/login")
	if err != nil {
		t.Fatalf("second GET /login failed: %v", err)
	}
	body2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if !strings.Contains(string(body2), `"ops_admin"`) || !strings.Contains(string(body2), `"new_password"`) {
		t.Fatalf("expected updated Grafana credentials in script, got %q", string(body2))
	}
}

func TestResolveResettableHostVolumePath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("resolve home dir: %v", err)
	}

	for _, valid := range []struct {
		raw  string
		want string
	}{
		{raw: "~/.devtool/volumes/grafana", want: filepath.Join(home, ".devtool", "volumes", "grafana")},
		{raw: "~/.devtool/volumes/sockudo/config", want: filepath.Join(home, ".devtool", "volumes", "sockudo", "config")},
	} {
		got, err := ResolveResettableHostVolumePath(valid.raw)
		if err != nil || got != valid.want {
			t.Fatalf("ResolveResettableHostVolumePath(%q) = (%q, %v), want (%q, nil)", valid.raw, got, err, valid.want)
		}
	}

	for _, bad := range []string{
		"",
		"   ",
		"../outside",
		"/tmp/foo",
		"~/Documents",
		"~/.devtool",
		"~/.devtool/volumes",
		"~/.devtool/volumes/../ssh",
	} {
		if got, err := ResolveResettableHostVolumePath(bad); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("ResolveResettableHostVolumePath(%q) = (%q, %v), want ErrInvalidState", bad, got, err)
		}
	}

	// Verify symlink containment using an isolated temp root without touching ~/.devtool/volumes
	tmpRoot := filepath.Join(t.TempDir(), "volumes")
	outsideDir := filepath.Join(t.TempDir(), "outside")
	if err := os.MkdirAll(tmpRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkVol := filepath.Join(tmpRoot, "linked-grafana")
	if err := os.Symlink(outsideDir, symlinkVol); err != nil {
		t.Fatalf("create symlink fixture: %v", err)
	}
	if _, err := resolveResettableHostVolumePathWithRoot(symlinkVol, tmpRoot); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for symlinked volume, got %v", err)
	}
}
