package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxProxyHTMLInjectBytes = 2 * 1024 * 1024

type serviceUIProxyOptions struct {
	DefaultPath     string
	RustFSAccessKey string
	RustFSSecretKey string
	GrafanaUsername string
	GrafanaPassword string
}

func (o serviceUIProxyOptions) hasHTMLInjection() bool {
	return (o.RustFSAccessKey != "" && o.RustFSSecretKey != "") ||
		(o.GrafanaUsername != "" && o.GrafanaPassword != "")
}

type serviceUIProxyEntry struct {
	serviceID  string
	server     *http.Server
	listener   net.Listener
	proxyURL   string
	mu         sync.RWMutex
	targetPort int
	opts       serviceUIProxyOptions
}

func (e *serviceUIProxyEntry) snapshot() (int, serviceUIProxyOptions) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.targetPort, e.opts
}

func (e *serviceUIProxyEntry) update(targetPort int, opts serviceUIProxyOptions) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.targetPort = targetPort
	e.opts = opts
}

// serviceUIProxyManager runs a lazy per-service loopback HTTP reverse proxy on 127.0.0.1:0.
// Using dedicated loopback ports preserves root-relative SPA asset paths (e.g. /assets/*.js)
// while stripping X-Frame-Options and CSP frame-ancestors so UIs embed cleanly inside DevTool.
type serviceUIProxyManager struct {
	mu      sync.RWMutex
	proxies map[string]*serviceUIProxyEntry
}

func newServiceUIProxyManager() *serviceUIProxyManager {
	return &serviceUIProxyManager{
		proxies: make(map[string]*serviceUIProxyEntry),
	}
}

// EnsureProxy allocates or updates the loopback reverse proxy pointing at 127.0.0.1:<targetPort>.
func (m *serviceUIProxyManager) EnsureProxy(serviceID string, targetPort int, opts serviceUIProxyOptions) (string, error) {
	if targetPort < 1 || targetPort > 65535 {
		return "", fmt.Errorf("invalid proxy target port %d", targetPort)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if entry, exists := m.proxies[serviceID]; exists {
		entry.update(targetPort, opts)
		return entry.proxyURL + opts.DefaultPath, nil
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("listen loopback ui proxy for %s: %w", serviceID, err)
	}

	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		_ = listener.Close()
		return "", fmt.Errorf("unexpected listener addr type %T", listener.Addr())
	}

	entry := &serviceUIProxyEntry{
		serviceID:  serviceID,
		listener:   listener,
		proxyURL:   fmt.Sprintf("http://127.0.0.1:%d", tcpAddr.Port),
		targetPort: targetPort,
		opts:       opts,
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			port, curOpts := entry.snapshot()
			targetURL := &url.URL{
				Scheme: "http",
				Host:   fmt.Sprintf("127.0.0.1:%d", port),
			}
			pr.SetURL(targetURL)
			pr.SetXForwarded()
			if pr.Out.Header.Get("Origin") == entry.proxyURL {
				pr.Out.Header.Set("Origin", targetURL.String())
			}
			// Request uncompressed HTML only when injecting auto-login helper script.
			if curOpts.hasHTMLInjection() {
				pr.Out.Header.Del("Accept-Encoding")
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del("X-Frame-Options")
			stripCSPFrameAncestors(resp.Header)

			_, curOpts := entry.snapshot()
			if resp.StatusCode == http.StatusOK &&
				resp.Header.Get("Content-Encoding") == "" &&
				strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
				if curOpts.RustFSAccessKey != "" && curOpts.RustFSSecretKey != "" {
					return injectHTMLScript(resp, buildRustFSAutoLoginScript(curOpts.RustFSAccessKey, curOpts.RustFSSecretKey))
				}
				if curOpts.GrafanaUsername != "" && curOpts.GrafanaPassword != "" {
					return injectHTMLScript(resp, buildGrafanaAutoLoginScript(curOpts.GrafanaUsername, curOpts.GrafanaPassword))
				}
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, proxyErr error) {
			http.Error(w, fmt.Sprintf("Service UI unreachable (%v)", proxyErr), http.StatusBadGateway)
		},
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, curOpts := entry.snapshot()
		if curOpts.DefaultPath != "" && curOpts.DefaultPath != "/" && r.URL.Path == "/" {
			http.Redirect(w, r, curOpts.DefaultPath, http.StatusFound)
			return
		}
		proxy.ServeHTTP(w, r)
	})

	entry.server = &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := entry.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("[serviceUIProxy:%s] serve error: %v", serviceID, err)
		}
	}()

	m.proxies[serviceID] = entry
	return entry.proxyURL + opts.DefaultPath, nil
}

// Shutdown stops all active loopback UI reverse proxies cleanly.
func (m *serviceUIProxyManager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	entries := make([]*serviceUIProxyEntry, 0, len(m.proxies))
	for _, entry := range m.proxies {
		entries = append(entries, entry)
	}
	m.proxies = make(map[string]*serviceUIProxyEntry)
	m.mu.Unlock()

	var firstErr error
	for _, entry := range entries {
		if entry.server != nil {
			if err := entry.server.Shutdown(ctx); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func injectHTMLScript(resp *http.Response, scriptTag string) error {
	limited := io.LimitReader(resp.Body, maxProxyHTMLInjectBytes+1)
	bodyBytes, err := io.ReadAll(limited)
	if err != nil {
		return err
	}
	if len(bodyBytes) > maxProxyHTMLInjectBytes {
		// Pass through untouched when HTML exceeds buffer cap.
		resp.Body = struct {
			io.Reader
			io.Closer
		}{
			Reader: io.MultiReader(bytes.NewReader(bodyBytes), resp.Body),
			Closer: resp.Body,
		}
		return nil
	}
	_ = resp.Body.Close()

	html := string(bodyBytes)
	lower := strings.ToLower(html)
	var rewritten string
	if idx := strings.LastIndex(lower, "</body>"); idx != -1 {
		rewritten = html[:idx] + scriptTag + html[idx:]
	} else {
		rewritten = html + scriptTag
	}

	outBytes := []byte(rewritten)
	resp.Body = io.NopCloser(bytes.NewReader(outBytes))
	resp.ContentLength = int64(len(outBytes))
	resp.Header.Del("Transfer-Encoding")
	resp.Header.Set("Content-Length", strconv.Itoa(len(outBytes)))
	return nil
}

func buildRustFSAutoLoginScript(accessKey, secretKey string) string {
	sum := sha256.Sum256([]byte(accessKey + ":" + secretKey))
	attemptKey := "devtool:rustfs:autologin:" + hex.EncodeToString(sum[:6])

	payload, _ := json.Marshal(struct {
		AccessKey  string `json:"accessKey"`
		SecretKey  string `json:"secretKey"`
		AttemptKey string `json:"attemptKey"`
	}{
		AccessKey:  accessKey,
		SecretKey:  secretKey,
		AttemptKey: attemptKey,
	})
	safeJSON := strings.ReplaceAll(string(payload), "<", `\u003c`)

	return `<script data-devtool-autologin="rustfs">(function(){try{var cfg=` + safeJSON + `;var filled=new WeakSet();var submitted=false;function setVal(el,val){if(!el||filled.has(el))return false;filled.add(el);var d=Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,"value");if(d&&d.set){d.set.call(el,val)}else{el.value=val}el.dispatchEvent(new Event("input",{bubbles:true}));el.dispatchEvent(new Event("change",{bubbles:true}));return true}function tryFill(){if(location.pathname.indexOf("/auth/login")===-1)return;var ak=document.getElementById("accessKey");var sk=document.getElementById("secretKey");if(!ak||!sk)return;var didFill=false;if(!ak.value)didFill=setVal(ak,cfg.accessKey)||didFill;if(!sk.value)didFill=setVal(sk,cfg.secretKey)||didFill;if(submitted)return;var prev="";try{prev=sessionStorage.getItem(cfg.attemptKey)||""}catch(e){}var unauthorized=location.search.indexOf("unauthorized=true")!==-1;if(!prev&&!unauthorized&&(didFill||(ak.value===cfg.accessKey&&sk.value===cfg.secretKey))){var form=ak.closest("form");var btn=form?form.querySelector('button[type="submit"]'):null;if(btn&&!btn.disabled){submitted=true;try{sessionStorage.setItem(cfg.attemptKey,"1")}catch(e){}setTimeout(function(){if(location.pathname.indexOf("/auth/login")!==-1&&!btn.disabled)btn.click()},180)}}}var obs=new MutationObserver(tryFill);if(document.documentElement){obs.observe(document.documentElement,{childList:true,subtree:true})}window.addEventListener("DOMContentLoaded",tryFill);setInterval(tryFill,400);tryFill()}catch(e){}})()</script>`
}

func buildGrafanaAutoLoginScript(username, password string) string {
	sum := sha256.Sum256([]byte(username + ":" + password))
	hexDigest := hex.EncodeToString(sum[:6])

	payload, _ := json.Marshal(struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		AttemptKey string `json:"attemptKey"`
		SkipKey    string `json:"skipKey"`
	}{
		Username:   username,
		Password:   password,
		AttemptKey: "devtool:grafana:autologin:" + hexDigest,
		SkipKey:    "devtool:grafana:skip:" + hexDigest,
	})
	safeJSON := strings.ReplaceAll(string(payload), "<", `\u003c`)

	return `<script data-devtool-autologin="grafana">(function(){try{var cfg=` + safeJSON + `;var filled=new WeakSet();var submitted=false;var skipped=false;var obs=null;var timer=null;function onLoginPath(){var p=location.pathname||"";return p==="/login"||p.slice(-6)==="/login"}function stop(){if(obs){try{obs.disconnect()}catch(e){}obs=null}if(timer){clearInterval(timer);timer=null}}function setVal(el,val){if(!el||filled.has(el))return false;filled.add(el);var d=Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,"value");if(d&&d.set){d.set.call(el,val)}else{el.value=val}el.dispatchEvent(new Event("input",{bubbles:true}));el.dispatchEvent(new Event("change",{bubbles:true}));return true}function findSkipBtn(){var byAttr=document.querySelector('button[data-testid*="Skip"],button[aria-label*="Skip"]');if(byAttr)return byAttr;var btns=document.querySelectorAll("button");for(var i=0;i<btns.length;i++){if(((btns[i].textContent||"").trim())==="Skip")return btns[i]}return null}function step(){if(!onLoginPath()){stop();return}var attempted="";try{attempted=sessionStorage.getItem(cfg.attemptKey)||""}catch(e){}var skipBtn=findSkipBtn();if(skipBtn&&!skipBtn.disabled&&!skipped&&attempted){var prevSkip="";try{prevSkip=sessionStorage.getItem(cfg.skipKey)||""}catch(e){}if(!prevSkip){skipped=true;try{sessionStorage.setItem(cfg.skipKey,"1")}catch(e){}setTimeout(function(){if(onLoginPath()&&!skipBtn.disabled)skipBtn.click()},120);return}}var u=document.querySelector('input[name="user"]');var pw=document.querySelector('input[name="password"]');if(!u||!pw)return;var didFill=false;if(!u.value)didFill=setVal(u,cfg.username)||didFill;if(!pw.value)didFill=setVal(pw,cfg.password)||didFill;if(submitted||attempted)return;if(didFill||(u.value===cfg.username&&pw.value===cfg.password)){var form=u.closest("form");var btn=form?form.querySelector('button[type="submit"]'):null;if(btn&&!btn.disabled){submitted=true;try{sessionStorage.setItem(cfg.attemptKey,"1")}catch(e){}setTimeout(function(){if(onLoginPath()&&!btn.disabled)btn.click()},200)}}}obs=new MutationObserver(step);if(document.documentElement){obs.observe(document.documentElement,{childList:true,subtree:true})}window.addEventListener("DOMContentLoaded",step);timer=setInterval(step,400);step()}catch(e){}})()</script>`
}

func stripCSPFrameAncestors(headers http.Header) {
	values := headers.Values("Content-Security-Policy")
	if len(values) == 0 {
		return
	}

	updated := make([]string, 0, len(values))
	for _, rawCSP := range values {
		parts := strings.Split(rawCSP, ";")
		kept := make([]string, 0, len(parts))
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed == "" {
				continue
			}
			lower := strings.ToLower(trimmed)
			if lower == "frame-ancestors" || strings.HasPrefix(lower, "frame-ancestors ") || strings.HasPrefix(lower, "frame-ancestors\t") {
				continue
			}
			kept = append(kept, trimmed)
		}
		if len(kept) > 0 {
			updated = append(updated, strings.Join(kept, "; "))
		}
	}

	headers.Del("Content-Security-Policy")
	for _, csp := range updated {
		headers.Add("Content-Security-Policy", csp)
	}
}
