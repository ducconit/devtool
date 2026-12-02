package service_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
)

type spyUpdateBroadcaster struct {
	mu       sync.Mutex
	statuses []domain.UpdateStatus
}

func (s *spyUpdateBroadcaster) BroadcastUpdateStatus(st domain.UpdateStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statuses = append(s.statuses, st)
}

func buildTestTarGzArchive(t *testing.T, entryName string, content []byte, isSymlink bool) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	hdr := &tar.Header{
		Name: entryName,
		Mode: 0o755,
		Size: int64(len(content)),
	}
	if isSymlink {
		hdr.Typeflag = tar.TypeSymlink
		hdr.Linkname = "/etc/passwd"
		hdr.Size = 0
	} else {
		hdr.Typeflag = tar.TypeReg
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatalf("write tar header: %v", err)
	}
	if !isSymlink {
		if _, err := tw.Write(content); err != nil {
			t.Fatalf("write tar content: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar writer: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("close gzip writer: %v", err)
	}

	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:])
}

func buildTestZipArchive(t *testing.T, entryName string, content []byte) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(entryName)
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := w.Write(content); err != nil {
		t.Fatalf("write zip content: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}
	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:])
}

func TestCompareSemVer(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.2.0", "0.1.0", 1},
		{"v0.1.0", "0.1.0", 0},
		{"0.1.0", "0.1.1", -1},
		{"0.2.0", "0.2.0-beta.1", 1},
		{"0.2.0-beta.2", "0.2.0-beta.1", 1},
		{"1.0.0", "0.99.99", 1},
	}
	for _, tc := range cases {
		if got := service.CompareSemVer(tc.a, tc.b); got != tc.want {
			t.Fatalf("CompareSemVer(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestUpdateService_SettingsPersistence(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()

	svc := service.NewUpdateService(repo, nil, nil)
	defaults, err := svc.GetUpdateSettings(ctx)
	if err != nil {
		t.Fatalf("GetUpdateSettings failed: %v", err)
	}
	if !defaults.AutoCheck || defaults.AutoUpdate || defaults.CheckIntervalHours != 6 || defaults.IncludePrerelease {
		t.Fatalf("unexpected default update settings: %+v", defaults)
	}

	// Setting AutoUpdate=true enforces AutoCheck=true and clamps invalid interval
	saved, err := svc.UpdateUpdateSettings(ctx, domain.UpdateSettings{
		AutoCheck:          false,
		AutoUpdate:         true,
		CheckIntervalHours: 11,
		IncludePrerelease:  true,
	})
	if err != nil {
		t.Fatalf("UpdateUpdateSettings failed: %v", err)
	}
	if !saved.AutoCheck || !saved.AutoUpdate || saved.CheckIntervalHours != 12 || !saved.IncludePrerelease {
		t.Fatalf("unexpected normalized saved settings: %+v", saved)
	}

	loaded, err := svc.GetUpdateSettings(ctx)
	if err != nil || loaded != saved {
		t.Fatalf("loaded = %+v (err=%v), want %+v", loaded, err, saved)
	}
}

func TestUpdateService_CheckAndNotifyDeduplication(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()

	mockNotifier := service.NewMockDesktopNotifier()
	notifSvc := service.NewNotificationService(repo, repo, mockNotifier, nil)
	broadcaster := &spyUpdateBroadcaster{}

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/ducconit/devtool/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"name":         "DevTool v0.2.0",
				"body":         "### Added\n- Auto update feature",
				"html_url":     srvURL + "/releases/tag/v0.2.0",
				"published_at": "2026-12-02T12:00:00Z",
				"assets": []map[string]any{
					{
						"name":                 "devtool-linux-amd64.tar.gz",
						"size":                 1024,
						"browser_download_url": srvURL + "/download/devtool-linux-amd64.tar.gz",
					},
				},
			})
		case "/repos/ducconit/devtool/releases":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"tag_name":     "v0.3.0-beta.1",
					"name":         "DevTool v0.3.0-beta.1",
					"body":         "Beta build",
					"prerelease":   true,
					"published_at": "2026-12-03T12:00:00Z",
					"assets":       []map[string]any{},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	svc := service.NewUpdateServiceWithOptions(service.UpdateServiceOptions{
		Settings:              repo,
		Notif:                 notifSvc,
		Broadcaster:           broadcaster,
		CurrentVersion:        "0.1.0",
		APIBaseURL:            srvURL,
		AllowInsecureTestURLs: true,
		GOOS:                  "linux",
		GOARCH:                "amd64",
		NowFn:                 func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) },
	})

	// 1. First check triggers notification
	res, err := svc.CheckForUpdates(ctx, true)
	if err != nil {
		t.Fatalf("CheckForUpdates failed: %v", err)
	}
	if !res.UpdateAvailable || res.LatestVersion != "0.2.0" || res.AssetName != "devtool-linux-amd64.tar.gz" {
		t.Fatalf("unexpected CheckForUpdates result: %+v", res)
	}
	notifs, _ := notifSvc.ListNotifications(ctx, 10, false)
	if len(notifs) != 1 {
		t.Fatalf("expected 1 update notification, got %d", len(notifs))
	}

	// 2. Repeating check for same version does NOT duplicate notification
	if _, err := svc.CheckForUpdates(ctx, true); err != nil {
		t.Fatalf("second CheckForUpdates failed: %v", err)
	}
	notifsAfter, _ := notifSvc.ListNotifications(ctx, 10, false)
	if len(notifsAfter) != 1 {
		t.Fatalf("expected deduplicated 1 notification, got %d", len(notifsAfter))
	}

	// 3. Enabling prerelease switches endpoint to /releases list
	_, _ = svc.UpdateUpdateSettings(ctx, domain.UpdateSettings{
		AutoCheck:          true,
		CheckIntervalHours: 6,
		IncludePrerelease:  true,
	})
	preRes, err := svc.CheckForUpdates(ctx, true)
	if err != nil {
		t.Fatalf("prerelease CheckForUpdates failed: %v", err)
	}
	if !preRes.UpdateAvailable || preRes.LatestVersion != "0.3.0-beta.1" {
		t.Fatalf("expected 0.3.0-beta.1 prerelease update, got %+v", preRes)
	}
	notifsPre, _ := notifSvc.ListNotifications(ctx, 10, false)
	if len(notifsPre) != 2 {
		t.Fatalf("expected 2 notifications after new prerelease version, got %d", len(notifsPre))
	}
}

func TestUpdateService_ApplyUpdate_AtomicSwapAndVerification(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()
	notifSvc := service.NewNotificationService(repo, repo, service.NewMockDesktopNotifier(), nil)

	tmpDir := t.TempDir()
	targetBin := filepath.Join(tmpDir, "devtool")
	oldBytes := []byte("old-devtool-v0.1.0")
	if err := os.WriteFile(targetBin, oldBytes, 0o755); err != nil {
		t.Fatal(err)
	}

	newBytes := []byte("new-devtool-v0.2.0-binary-content")
	archiveBytes, archiveSHA := buildTestTarGzArchive(t, "devtool", newBytes, false)

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/ducconit/devtool/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name": "v0.2.0",
				"name":     "DevTool v0.2.0",
				"assets": []map[string]any{
					{
						"name":                 "devtool-linux-amd64.tar.gz",
						"size":                 len(archiveBytes),
						"browser_download_url": srvURL + "/download/devtool-linux-amd64.tar.gz",
					},
					{
						"name":                 "checksums.txt",
						"size":                 128,
						"browser_download_url": srvURL + "/download/checksums.txt",
					},
				},
			})
		case "/download/devtool-linux-amd64.tar.gz":
			_, _ = w.Write(archiveBytes)
		case "/download/checksums.txt":
			_, _ = w.Write([]byte(archiveSHA + "  devtool-linux-amd64.tar.gz\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	svc := service.NewUpdateServiceWithOptions(service.UpdateServiceOptions{
		Settings:              repo,
		Notif:                 notifSvc,
		CurrentVersion:        "0.1.0",
		APIBaseURL:            srvURL,
		AllowInsecureTestURLs: true,
		GOOS:                  "linux",
		GOARCH:                "amd64",
		ExecPathFn:            func() (string, error) { return targetBin, nil },
	})

	applyRes, err := svc.ApplyUpdate(ctx)
	if err != nil {
		t.Fatalf("ApplyUpdate failed: %v", err)
	}
	if !applyRes.Success || applyRes.NewVersion != "0.2.0" || !applyRes.RestartRequired || applyRes.BinaryPath != targetBin {
		t.Fatalf("unexpected ApplyUpdate result: %+v", applyRes)
	}

	gotBytes, err := os.ReadFile(targetBin)
	if err != nil {
		t.Fatalf("read replaced binary: %v", err)
	}
	if !bytes.Equal(gotBytes, newBytes) {
		t.Fatalf("replaced binary content = %q, want %q", string(gotBytes), string(newBytes))
	}
	if _, statErr := os.Stat(targetBin + ".bak"); !os.IsNotExist(statErr) {
		t.Fatalf("expected backup file to be removed on Linux")
	}

	st, _ := svc.GetUpdateStatus(ctx)
	if st.State != domain.UpdateStateApplied || st.ProgressPercent != 100 {
		t.Fatalf("expected UpdateStateApplied at 100%%, got %+v", st)
	}
}

func TestUpdateService_ApplyUpdate_ZipAndSecurityGuards(t *testing.T) {
	_, repo, _ := testutil.SetupTestDB(t)
	ctx := context.Background()

	t.Run("checksum_mismatch_preserves_original_binary", func(t *testing.T) {
		tmpDir := t.TempDir()
		targetBin := filepath.Join(tmpDir, "devtool")
		orig := []byte("original-binary")
		_ = os.WriteFile(targetBin, orig, 0o755)

		archiveBytes, _ := buildTestTarGzArchive(t, "devtool", []byte("tampered"), false)
		var srvURL string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/ducconit/devtool/releases/latest":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"tag_name": "v0.2.0",
					"assets": []map[string]any{
						{"name": "devtool-linux-amd64.tar.gz", "browser_download_url": srvURL + "/a.tar.gz"},
						{"name": "checksums.txt", "browser_download_url": srvURL + "/c.txt"},
					},
				})
			case "/a.tar.gz":
				_, _ = w.Write(archiveBytes)
			case "/c.txt":
				_, _ = w.Write([]byte("0000000000000000000000000000000000000000000000000000000000000000  devtool-linux-amd64.tar.gz\n"))
			}
		}))
		defer srv.Close()
		srvURL = srv.URL

		svc := service.NewUpdateServiceWithOptions(service.UpdateServiceOptions{
			Settings:              repo,
			CurrentVersion:        "0.1.0",
			APIBaseURL:            srvURL,
			AllowInsecureTestURLs: true,
			GOOS:                  "linux",
			GOARCH:                "amd64",
			ExecPathFn:            func() (string, error) { return targetBin, nil },
		})

		if _, err := svc.ApplyUpdate(ctx); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("expected ErrInvalidState on checksum mismatch, got %v", err)
		}
		got, _ := os.ReadFile(targetBin)
		if !bytes.Equal(got, orig) {
			t.Fatalf("original binary modified after checksum failure")
		}
	})

	t.Run("tar_path_traversal_rejected", func(t *testing.T) {
		tmpDir := t.TempDir()
		targetBin := filepath.Join(tmpDir, "devtool")
		_ = os.WriteFile(targetBin, []byte("orig"), 0o755)

		archiveBytes, _ := buildTestTarGzArchive(t, "../../evil/devtool", []byte("evil"), false)
		var srvURL string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/ducconit/devtool/releases/latest":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"tag_name": "v0.2.0",
					"assets": []map[string]any{
						{"name": "devtool-linux-amd64.tar.gz", "browser_download_url": srvURL + "/a.tar.gz"},
					},
				})
			case "/a.tar.gz":
				_, _ = w.Write(archiveBytes)
			}
		}))
		defer srv.Close()
		srvURL = srv.URL

		svc := service.NewUpdateServiceWithOptions(service.UpdateServiceOptions{
			Settings:              repo,
			CurrentVersion:        "0.1.0",
			APIBaseURL:            srvURL,
			AllowInsecureTestURLs: true,
			GOOS:                  "linux",
			GOARCH:                "amd64",
			ExecPathFn:            func() (string, error) { return targetBin, nil },
		})

		if _, err := svc.ApplyUpdate(ctx); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("expected ErrInvalidState for path traversal tar entry, got %v", err)
		}
	})

	t.Run("windows_zip_extraction_and_go_run_guard", func(t *testing.T) {
		zipBytes, zipSHA := buildTestZipArchive(t, "bin/devtool.exe", []byte("windows-v0.2.0"))
		var srvURL string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/ducconit/devtool/releases/latest":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"tag_name": "v0.2.0",
					"assets": []map[string]any{
						{"name": "devtool-windows-amd64.zip", "browser_download_url": srvURL + "/w.zip"},
						{"name": "devtool-windows-amd64.zip.sha256", "browser_download_url": srvURL + "/w.zip.sha256"},
					},
				})
			case "/w.zip":
				_, _ = w.Write(zipBytes)
			case "/w.zip.sha256":
				_, _ = w.Write([]byte(zipSHA + "\n"))
			}
		}))
		defer srv.Close()
		srvURL = srv.URL

		// go-run temp path must be rejected before download
		svcGoRun := service.NewUpdateServiceWithOptions(service.UpdateServiceOptions{
			Settings:              repo,
			CurrentVersion:        "0.1.0",
			APIBaseURL:            srvURL,
			AllowInsecureTestURLs: true,
			GOOS:                  "windows",
			GOARCH:                "amd64",
			ExecPathFn:            func() (string, error) { return "/tmp/go-build1234/b001/exe/main", nil },
		})
		if _, err := svcGoRun.ApplyUpdate(ctx); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("expected ErrInvalidState for go-build path, got %v", err)
		}

		tmpDir := t.TempDir()
		winBin := filepath.Join(tmpDir, "devtool.exe")
		_ = os.WriteFile(winBin, []byte("old-win"), 0o755)
		svcWin := service.NewUpdateServiceWithOptions(service.UpdateServiceOptions{
			Settings:              repo,
			CurrentVersion:        "0.1.0",
			APIBaseURL:            srvURL,
			AllowInsecureTestURLs: true,
			GOOS:                  "windows",
			GOARCH:                "amd64",
			ExecPathFn:            func() (string, error) { return winBin, nil },
		})
		res, err := svcWin.ApplyUpdate(ctx)
		if err != nil || !res.Success {
			t.Fatalf("expected windows zip update to succeed, got res=%+v err=%v", res, err)
		}
		got, _ := os.ReadFile(winBin)
		if string(got) != "windows-v0.2.0" {
			t.Fatalf("got %q, want windows-v0.2.0", string(got))
		}
	})
}
