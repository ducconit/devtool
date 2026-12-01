package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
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
