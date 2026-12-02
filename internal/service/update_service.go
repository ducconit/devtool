package service

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"devtool/internal/domain"
	"devtool/internal/util"
)

const (
	defaultGitHubAPIBaseURL  = "https://api.github.com"
	maxGitHubReleasePayload  = 2 * 1024 * 1024
	maxChecksumPayloadBytes  = 1 * 1024 * 1024
	maxUpdateArchiveBytes    = 200 << 20
	maxExtractedBinaryBytes  = 250 << 20
	defaultUpdateStartupWait = 15 * time.Second
	defaultUpdatePollPeriod  = 15 * time.Minute
)

var allowedUpdateHosts = map[string]bool{
	"api.github.com":                   true,
	"github.com":                       true,
	"objects.githubusercontent.com":      true,
	"release-assets.githubusercontent.com": true,
	"github-releases.githubusercontent.com": true,
}

// UpdateServiceOptions configures UpdateService behavior and allows injecting deterministic test doubles.
type UpdateServiceOptions struct {
	Settings              SettingsRepository
	Notif                 NotificationService
	Broadcaster           UpdateEventBroadcaster
	CurrentVersion        string
	Repo                  string
	APIBaseURL            string
	AllowInsecureTestURLs bool
	HTTPClient            *http.Client
	GOOS                  string
	GOARCH                string
	ExecPathFn            func() (string, error)
	NowFn                 func() time.Time
	StartupDelay          time.Duration
	PollInterval          time.Duration
}

type githubReleaseAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubReleasePayload struct {
	TagName     string               `json:"tag_name"`
	Name        string               `json:"name"`
	Body        string               `json:"body"`
	HTMLURL     string               `json:"html_url"`
	Draft       bool                 `json:"draft"`
	Prerelease  bool                 `json:"prerelease"`
	PublishedAt string               `json:"published_at"`
	Assets      []githubReleaseAsset `json:"assets"`
}

type updateService struct {
	settings              SettingsRepository
	notif                 NotificationService
	broadcaster           UpdateEventBroadcaster
	currentVersion        string
	repo                  string
	apiBaseURL            string
	allowInsecureTestURLs bool
	httpClient            *http.Client
	goos                  string
	goarch                string
	execPathFn            func() (string, error)
	nowFn                 func() time.Time
	startupDelay          time.Duration
	pollInterval          time.Duration

	mu        sync.RWMutex
	status    domain.UpdateStatus
	lastCheck *domain.UpdateCheckResult

	applyMu sync.Mutex

	bgMu     sync.Mutex
	bgCancel context.CancelFunc
	bgDone   chan struct{}
}

// NewUpdateService creates the production UpdateService backed by GitHub Releases.
func NewUpdateService(
	settings SettingsRepository,
	notif NotificationService,
	broadcaster UpdateEventBroadcaster,
) UpdateService {
	return NewUpdateServiceWithOptions(UpdateServiceOptions{
		Settings:    settings,
		Notif:       notif,
		Broadcaster: broadcaster,
	})
}

// NewUpdateServiceWithOptions creates an UpdateService with configurable options for testing.
func NewUpdateServiceWithOptions(opts UpdateServiceOptions) UpdateService {
	curVer := strings.TrimSpace(opts.CurrentVersion)
	if curVer == "" {
		curVer = strings.TrimSpace(domain.AppVersion)
	}
	if curVer == "" {
		curVer = "0.1.0"
	}
	curVer = strings.TrimPrefix(curVer, "v")

	repo := strings.TrimSpace(opts.Repo)
	if repo == "" {
		repo = domain.DefaultUpdateRepo
	}

	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBaseURL), "/")
	if apiBase == "" {
		apiBase = defaultGitHubAPIBaseURL
	}

	goos := opts.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := opts.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}

	execPathFn := opts.ExecPathFn
	if execPathFn == nil {
		execPathFn = defaultResolveExecutablePath
	}

	nowFn := opts.NowFn
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	startupDelay := opts.StartupDelay
	if startupDelay == 0 {
		startupDelay = defaultUpdateStartupWait
	}
	pollInterval := opts.PollInterval
	if pollInterval == 0 {
		pollInterval = defaultUpdatePollPeriod
	}

	svc := &updateService{
		settings:              opts.Settings,
		notif:                 opts.Notif,
		broadcaster:           opts.Broadcaster,
		currentVersion:        curVer,
		repo:                  repo,
		apiBaseURL:            apiBase,
		allowInsecureTestURLs: opts.AllowInsecureTestURLs,
		goos:                  goos,
		goarch:                goarch,
		execPathFn:            execPathFn,
		nowFn:                 nowFn,
		startupDelay:          startupDelay,
		pollInterval:          pollInterval,
		status: domain.UpdateStatus{
			State:          domain.UpdateStateIdle,
			CurrentVersion: curVer,
			Message:        "Sẵn sàng kiểm tra cập nhật",
		},
	}

	if opts.HTTPClient != nil {
		svc.httpClient = opts.HTTPClient
	} else {
		svc.httpClient = &http.Client{
			Timeout: 2 * time.Minute,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("too many redirects")
				}
				return svc.validateUpdateURL(req.URL.String())
			},
		}
	}

	if svc.settings != nil {
		if lastChecked, err := svc.settings.GetSetting(context.Background(), string(domain.SettingKeyUpdateLastCheckedAt)); err == nil {
			svc.status.LastCheckedAt = strings.TrimSpace(lastChecked)
		}
	}

	return svc
}

func defaultResolveExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err == nil && resolved != "" {
		return resolved, nil
	}
	return exe, nil
}

func normalizeCheckIntervalHours(hours int) int {
	switch {
	case hours <= 1:
		if hours <= 0 {
			return domain.DefaultUpdateCheckIntervalHours
		}
		return 1
	case hours <= 6:
		return 6
	case hours <= 12:
		return 12
	default:
		return 24
	}
}

func formatDisplayVersion(ver string) string {
	trimmed := strings.TrimSpace(ver)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "v") {
		return "v" + strings.TrimPrefix(strings.TrimPrefix(trimmed, "v"), "V")
	}
	return "v" + trimmed
}

func (s *updateService) validateUpdateURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed == nil || parsed.Host == "" {
		return fmt.Errorf("%w: invalid update URL %q", domain.ErrInvalidState, rawURL)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if s.allowInsecureTestURLs {
		if scheme != "http" && scheme != "https" {
			return fmt.Errorf("%w: unsupported test URL scheme %q", domain.ErrInvalidState, parsed.Scheme)
		}
		return nil
	}
	if scheme != "https" {
		return fmt.Errorf("%w: update URL must use https: %q", domain.ErrInvalidState, rawURL)
	}
	host := strings.ToLower(parsed.Hostname())
	if !allowedUpdateHosts[host] {
		return fmt.Errorf("%w: untrusted update host %q", domain.ErrInvalidState, host)
	}
	return nil
}

type parsedSemVer struct {
	major int
	minor int
	patch int
	pre   string
}

func parseSemVer(raw string) parsedSemVer {
	clean := strings.TrimSpace(raw)
	clean = strings.TrimPrefix(strings.TrimPrefix(clean, "v"), "V")
	if idx := strings.IndexByte(clean, '+'); idx >= 0 {
		clean = clean[:idx]
	}
	var pre string
	if idx := strings.IndexByte(clean, '-'); idx >= 0 {
		pre = clean[idx+1:]
		clean = clean[:idx]
	}
	parts := strings.Split(clean, ".")
	var nums [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil && n >= 0 {
			nums[i] = n
		}
	}
	return parsedSemVer{
		major: nums[0],
		minor: nums[1],
		patch: nums[2],
		pre:   pre,
	}
}

func comparePrerelease(a, b string) int {
	if a == b {
		return 0
	}
	if a == "" {
		return 1
	}
	if b == "" {
		return -1
	}
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		if i >= len(pa) {
			return -1
		}
		if i >= len(pb) {
			return 1
		}
		ia, errA := strconv.Atoi(pa[i])
		ib, errB := strconv.Atoi(pb[i])
		switch {
		case errA == nil && errB == nil:
			if ia != ib {
				if ia < ib {
					return -1
				}
				return 1
			}
		case errA == nil:
			return -1
		case errB == nil:
			return 1
		default:
			if pa[i] != pb[i] {
				if pa[i] < pb[i] {
					return -1
				}
				return 1
			}
		}
	}
	return 0
}

// CompareSemVer compares two semantic version strings (-1 if a < b, 0 if equal, 1 if a > b).
func CompareSemVer(a, b string) int {
	va := parseSemVer(a)
	vb := parseSemVer(b)
	if va.major != vb.major {
		if va.major < vb.major {
			return -1
		}
		return 1
	}
	if va.minor != vb.minor {
		if va.minor < vb.minor {
			return -1
		}
		return 1
	}
	if va.patch != vb.patch {
		if va.patch < vb.patch {
			return -1
		}
		return 1
	}
	return comparePrerelease(va.pre, vb.pre)
}

func (s *updateService) setAndBroadcastStatus(fn func(*domain.UpdateStatus)) domain.UpdateStatus {
	s.mu.Lock()
	fn(&s.status)
	snapshot := s.status
	if s.status.Latest != nil {
		copied := *s.status.Latest
		snapshot.Latest = &copied
	}
	s.mu.Unlock()

	if s.broadcaster != nil {
		s.broadcaster.BroadcastUpdateStatus(snapshot)
	}
	return snapshot
}

func (s *updateService) GetUpdateSettings(ctx context.Context) (domain.UpdateSettings, error) {
	cfg := domain.UpdateSettings{
		AutoCheck:          domain.DefaultUpdateAutoCheck,
		AutoUpdate:         domain.DefaultUpdateAutoUpdate,
		CheckIntervalHours: domain.DefaultUpdateCheckIntervalHours,
		IncludePrerelease:  domain.DefaultUpdateIncludePrerelease,
	}
	if s.settings == nil {
		return cfg, nil
	}

	if val, err := s.settings.GetSetting(ctx, string(domain.SettingKeyUpdateAutoCheck)); err == nil && val != "" {
		cfg.AutoCheck = util.ParseBool(val, domain.DefaultUpdateAutoCheck)
	}
	if val, err := s.settings.GetSetting(ctx, string(domain.SettingKeyUpdateAutoUpdate)); err == nil && val != "" {
		cfg.AutoUpdate = util.ParseBool(val, domain.DefaultUpdateAutoUpdate)
	}
	if val, err := s.settings.GetSetting(ctx, string(domain.SettingKeyUpdateCheckIntervalHours)); err == nil && val != "" {
		if parsed, convErr := strconv.Atoi(strings.TrimSpace(val)); convErr == nil {
			cfg.CheckIntervalHours = normalizeCheckIntervalHours(parsed)
		}
	}
	if val, err := s.settings.GetSetting(ctx, string(domain.SettingKeyUpdateIncludePrerelease)); err == nil && val != "" {
		cfg.IncludePrerelease = util.ParseBool(val, domain.DefaultUpdateIncludePrerelease)
	}
	if cfg.AutoUpdate {
		cfg.AutoCheck = true
	}
	return cfg, nil
}

func (s *updateService) UpdateUpdateSettings(ctx context.Context, cfg domain.UpdateSettings) (domain.UpdateSettings, error) {
	normalized := domain.UpdateSettings{
		AutoCheck:          cfg.AutoCheck,
		AutoUpdate:         cfg.AutoUpdate,
		CheckIntervalHours: normalizeCheckIntervalHours(cfg.CheckIntervalHours),
		IncludePrerelease:  cfg.IncludePrerelease,
	}
	if normalized.AutoUpdate {
		normalized.AutoCheck = true
	}

	if s.settings == nil {
		return normalized, nil
	}

	pairs := []struct {
		key domain.SettingKey
		val string
	}{
		{domain.SettingKeyUpdateAutoCheck, strconv.FormatBool(normalized.AutoCheck)},
		{domain.SettingKeyUpdateAutoUpdate, strconv.FormatBool(normalized.AutoUpdate)},
		{domain.SettingKeyUpdateCheckIntervalHours, strconv.Itoa(normalized.CheckIntervalHours)},
		{domain.SettingKeyUpdateIncludePrerelease, strconv.FormatBool(normalized.IncludePrerelease)},
	}
	for _, pair := range pairs {
		if err := s.settings.SetSetting(ctx, string(pair.key), pair.val); err != nil {
			return domain.UpdateSettings{}, err
		}
	}
	return normalized, nil
}

func (s *updateService) GetUpdateStatus(_ context.Context) (domain.UpdateStatus, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snapshot := s.status
	if s.status.Latest != nil {
		copied := *s.status.Latest
		snapshot.Latest = &copied
	}
	return snapshot, nil
}

func (s *updateService) expectedAssetName() string {
	if s.goos == "windows" {
		return fmt.Sprintf("devtool-windows-%s.zip", s.goarch)
	}
	return fmt.Sprintf("devtool-%s-%s.tar.gz", s.goos, s.goarch)
}

func (s *updateService) expectedBinaryName() string {
	if s.goos == "windows" {
		return "devtool.exe"
	}
	return "devtool"
}

func (s *updateService) fetchLatestRelease(ctx context.Context, includePrerelease bool) (githubReleasePayload, error) {
	var endpoint string
	if includePrerelease {
		endpoint = fmt.Sprintf("%s/repos/%s/releases?per_page=10", s.apiBaseURL, s.repo)
	} else {
		endpoint = fmt.Sprintf("%s/repos/%s/releases/latest", s.apiBaseURL, s.repo)
	}

	if err := s.validateUpdateURL(endpoint); err != nil {
		return githubReleasePayload{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return githubReleasePayload{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "DevTool/"+s.currentVersion)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return githubReleasePayload{}, fmt.Errorf("request GitHub releases: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxGitHubReleasePayload+1))
	if err != nil {
		return githubReleasePayload{}, fmt.Errorf("read GitHub releases response: %w", err)
	}
	if int64(len(body)) > maxGitHubReleasePayload {
		return githubReleasePayload{}, fmt.Errorf("%w: release metadata response exceeds limit", domain.ErrInvalidState)
	}

	if resp.StatusCode == http.StatusNotFound {
		return githubReleasePayload{}, fmt.Errorf("%w: no published GitHub release found for %s", domain.ErrInvalidState, s.repo)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return githubReleasePayload{}, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	if !includePrerelease {
		var rel githubReleasePayload
		if err := json.Unmarshal(body, &rel); err != nil {
			return githubReleasePayload{}, fmt.Errorf("decode GitHub release payload: %w", err)
		}
		if rel.Draft {
			return githubReleasePayload{}, fmt.Errorf("%w: latest release is a draft", domain.ErrInvalidState)
		}
		return rel, nil
	}

	var list []githubReleasePayload
	if err := json.Unmarshal(body, &list); err != nil {
		return githubReleasePayload{}, fmt.Errorf("decode GitHub releases list: %w", err)
	}
	for _, item := range list {
		if !item.Draft {
			return item, nil
		}
	}
	return githubReleasePayload{}, fmt.Errorf("%w: no non-draft releases found for %s", domain.ErrInvalidState, s.repo)
}

func matchReleaseAssets(rel githubReleasePayload, expectedAsset string) (asset *githubReleaseAsset, checksumURL string) {
	lowerExpected := strings.ToLower(expectedAsset)
	lowerExpectedSha := lowerExpected + ".sha256"

	for i := range rel.Assets {
		a := &rel.Assets[i]
		lowerName := strings.ToLower(strings.TrimSpace(a.Name))
		if lowerName == lowerExpected {
			asset = a
		}
		if lowerName == "checksums.txt" || lowerName == "sha256sums" || lowerName == "sha256sums.txt" || lowerName == lowerExpectedSha {
			checksumURL = a.BrowserDownloadURL
		}
	}
	return asset, checksumURL
}

func (s *updateService) CheckForUpdates(ctx context.Context, notifyOnAvailable bool) (domain.UpdateCheckResult, error) {
	s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
		st.State = domain.UpdateStateChecking
		st.ProgressPercent = 0
		st.LastError = ""
		st.Message = "Đang kiểm tra phiên bản mới..."
	})

	cfg, _ := s.GetUpdateSettings(ctx)
	rel, err := s.fetchLatestRelease(ctx, cfg.IncludePrerelease)
	if err != nil {
		s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
			st.State = domain.UpdateStateError
			st.ProgressPercent = 0
			st.LastError = err.Error()
			st.Message = "Không thể kiểm tra cập nhật"
		})
		return domain.UpdateCheckResult{}, err
	}

	checkedAt := s.nowFn().UTC().Format(time.RFC3339)
	if s.settings != nil {
		_ = s.settings.SetSetting(ctx, string(domain.SettingKeyUpdateLastCheckedAt), checkedAt)
	}

	latestVersion := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v"), "V")
	if latestVersion == "" {
		latestVersion = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(rel.Name), "v"), "V")
	}

	expectedAsset := s.expectedAssetName()
	matchedAsset, checksumURL := matchReleaseAssets(rel, expectedAsset)

	updateAvailable := latestVersion != "" && CompareSemVer(latestVersion, s.currentVersion) > 0
	res := domain.UpdateCheckResult{
		CurrentVersion:  s.currentVersion,
		LatestVersion:   latestVersion,
		UpdateAvailable: updateAvailable,
		ReleaseName:     rel.Name,
		ReleaseNotes:    rel.Body,
		ReleaseURL:      rel.HTMLURL,
		PublishedAt:     rel.PublishedAt,
		AssetName:       expectedAsset,
		ChecksumURL:     checksumURL,
		CheckedAt:       checkedAt,
	}
	if matchedAsset != nil {
		res.AssetName = matchedAsset.Name
		res.AssetURL = matchedAsset.BrowserDownloadURL
		res.AssetSize = matchedAsset.Size
	}

	s.mu.Lock()
	copied := res
	s.lastCheck = &copied
	s.mu.Unlock()

	if updateAvailable {
		s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
			st.State = domain.UpdateStateAvailable
			st.ProgressPercent = 0
			st.LastError = ""
			st.LastCheckedAt = checkedAt
			copiedLatest := res
			st.Latest = &copiedLatest
			st.Message = fmt.Sprintf("Có bản cập nhật mới: %s", formatDisplayVersion(latestVersion))
		})
	} else {
		s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
			st.State = domain.UpdateStateUpToDate
			st.ProgressPercent = 0
			st.LastError = ""
			st.LastCheckedAt = checkedAt
			copiedLatest := res
			st.Latest = &copiedLatest
			st.Message = fmt.Sprintf("Bạn đang dùng phiên bản mới nhất (%s)", formatDisplayVersion(s.currentVersion))
		})
	}

	if notifyOnAvailable && res.UpdateAvailable && s.notif != nil {
		lastNotified := ""
		if s.settings != nil {
			lastNotified, _ = s.settings.GetSetting(ctx, string(domain.SettingKeyUpdateLastNotifiedVer))
		}
		if strings.TrimSpace(lastNotified) != res.LatestVersion {
			if s.settings != nil {
				_ = s.settings.SetSetting(ctx, string(domain.SettingKeyUpdateLastNotifiedVer), res.LatestVersion)
			}
			_, _ = s.notif.Notify(ctx, domain.Notification{
				Title:    fmt.Sprintf("Có bản cập nhật mới: DevTool %s", formatDisplayVersion(res.LatestVersion)),
				Message:  fmt.Sprintf("Phiên bản mới %s đã sẵn sàng (hiện tại %s). Mở Cài Đặt → Cập Nhật Ứng Dụng để nâng cấp.", formatDisplayVersion(res.LatestVersion), formatDisplayVersion(s.currentVersion)),
				Level:    domain.NotificationLevelInfo,
				Category: domain.NotificationCategorySystem,
			})
		}
	}

	return res, nil
}

func (s *updateService) ApplyUpdate(ctx context.Context) (domain.UpdateApplyResult, error) {
	if !s.applyMu.TryLock() {
		return domain.UpdateApplyResult{}, fmt.Errorf("%w: update already in progress", domain.ErrInvalidState)
	}
	defer s.applyMu.Unlock()

	failUpdate := func(err error) (domain.UpdateApplyResult, error) {
		s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
			st.State = domain.UpdateStateError
			st.LastError = err.Error()
			st.Message = "Cập nhật thất bại: " + err.Error()
		})
		return domain.UpdateApplyResult{}, err
	}

	s.mu.RLock()
	var check *domain.UpdateCheckResult
	if s.lastCheck != nil {
		c := *s.lastCheck
		check = &c
	}
	s.mu.RUnlock()

	if check == nil || !check.UpdateAvailable {
		fresh, err := s.CheckForUpdates(ctx, false)
		if err != nil {
			return failUpdate(err)
		}
		check = &fresh
	}

	if !check.UpdateAvailable {
		return failUpdate(fmt.Errorf("%w: DevTool is already up to date (%s)", domain.ErrInvalidState, formatDisplayVersion(s.currentVersion)))
	}
	if strings.TrimSpace(check.AssetURL) == "" {
		return failUpdate(fmt.Errorf("%w: no release archive %q available for %s/%s", domain.ErrInvalidState, s.expectedAssetName(), s.goos, s.goarch))
	}
	if err := s.validateUpdateURL(check.AssetURL); err != nil {
		return failUpdate(err)
	}

	exePath, err := s.execPathFn()
	if err != nil || strings.TrimSpace(exePath) == "" {
		return failUpdate(fmt.Errorf("resolve executable path: %w", err))
	}
	exePath = filepath.Clean(exePath)
	if strings.Contains(exePath, "go-build") {
		return failUpdate(fmt.Errorf("%w: auto-update is disabled while running from a temporary go-run build", domain.ErrInvalidState))
	}

	tmpDir, err := os.MkdirTemp("", "devtool-update-*")
	if err != nil {
		return failUpdate(fmt.Errorf("create update workspace: %w", err))
	}
	defer os.RemoveAll(tmpDir)

	archivePath := filepath.Join(tmpDir, filepath.Base(check.AssetName))
	s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
		st.State = domain.UpdateStateDownloading
		st.ProgressPercent = 10
		st.LastError = ""
		st.Message = fmt.Sprintf("Đang tải %s...", check.AssetName)
	})

	archiveSHA256, err := s.downloadToFile(ctx, check.AssetURL, archivePath, check.AssetSize)
	if err != nil {
		return failUpdate(err)
	}

	if strings.TrimSpace(check.ChecksumURL) != "" {
		if err := s.validateUpdateURL(check.ChecksumURL); err != nil {
			return failUpdate(err)
		}
		expectedHex, err := s.fetchExpectedSHA256(ctx, check.ChecksumURL, check.AssetName)
		if err != nil {
			return failUpdate(err)
		}
		if !strings.EqualFold(expectedHex, archiveSHA256) {
			return failUpdate(fmt.Errorf("%w: SHA-256 mismatch for %s (expected %s, got %s)", domain.ErrInvalidState, check.AssetName, expectedHex, archiveSHA256))
		}
	}

	s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
		st.State = domain.UpdateStateApplying
		st.ProgressPercent = 85
		st.LastError = ""
		st.Message = fmt.Sprintf("Đang cài đặt DevTool %s...", formatDisplayVersion(check.LatestVersion))
	})

	stagedFile, err := os.CreateTemp(filepath.Dir(exePath), ".devtool-update-*")
	if err != nil {
		return failUpdate(fmt.Errorf("create staged binary in %s: %w", filepath.Dir(exePath), err))
	}
	stagedPath := stagedFile.Name()
	cleanupStaged := true
	defer func() {
		if cleanupStaged {
			_ = os.Remove(stagedPath)
		}
	}()

	if err := extractBinaryFromArchive(archivePath, check.AssetName, s.expectedBinaryName(), stagedFile); err != nil {
		_ = stagedFile.Close()
		return failUpdate(err)
	}
	if err := stagedFile.Sync(); err != nil {
		_ = stagedFile.Close()
		return failUpdate(fmt.Errorf("sync staged binary: %w", err))
	}
	if err := stagedFile.Close(); err != nil {
		return failUpdate(fmt.Errorf("close staged binary: %w", err))
	}
	if err := os.Chmod(stagedPath, 0o755); err != nil {
		return failUpdate(fmt.Errorf("chmod staged binary: %w", err))
	}

	if err := swapExecutableAtomically(exePath, stagedPath, s.goos); err != nil {
		return failUpdate(err)
	}
	cleanupStaged = false

	msg := fmt.Sprintf("Đã cập nhật lên DevTool %s. Khởi động lại ứng dụng để sử dụng.", formatDisplayVersion(check.LatestVersion))
	s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
		st.State = domain.UpdateStateApplied
		st.ProgressPercent = 100
		st.LastError = ""
		st.Message = msg
	})

	if s.notif != nil {
		_, _ = s.notif.Notify(ctx, domain.Notification{
			Title:    fmt.Sprintf("Đã cập nhật DevTool %s", formatDisplayVersion(check.LatestVersion)),
			Message:  "Khởi động lại DevTool để sử dụng phiên bản mới.",
			Level:    domain.NotificationLevelSuccess,
			Category: domain.NotificationCategorySystem,
		})
	}

	return domain.UpdateApplyResult{
		Success:         true,
		PreviousVersion: s.currentVersion,
		NewVersion:      check.LatestVersion,
		BinaryPath:      exePath,
		RestartRequired: true,
		Message:         msg,
	}, nil
}

func (s *updateService) downloadToFile(ctx context.Context, assetURL, destPath string, expectedSize int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "DevTool/"+s.currentVersion)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download update archive: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("download archive returned status %d", resp.StatusCode)
	}

	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("create temp archive file: %w", err)
	}
	defer f.Close()

	totalSize := expectedSize
	if totalSize <= 0 && resp.ContentLength > 0 {
		totalSize = resp.ContentLength
	}

	hasher := sha256.New()
	limited := io.LimitReader(resp.Body, maxUpdateArchiveBytes+1)
	buf := make([]byte, 32*1024)
	var written int64
	lastPct := 10

	for {
		n, readErr := limited.Read(buf)
		if n > 0 {
			written += int64(n)
			if written > maxUpdateArchiveBytes {
				return "", fmt.Errorf("%w: update archive exceeds %d MB limit", domain.ErrInvalidState, maxUpdateArchiveBytes>>20)
			}
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				return "", fmt.Errorf("write temp archive: %w", wErr)
			}
			_, _ = hasher.Write(buf[:n])

			if totalSize > 0 {
				pct := 10 + int((written*60)/totalSize)
				if pct > 70 {
					pct = 70
				}
				if pct >= lastPct+10 {
					lastPct = pct
					s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
						st.ProgressPercent = pct
					})
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", fmt.Errorf("read update archive stream: %w", readErr)
		}
	}

	s.setAndBroadcastStatus(func(st *domain.UpdateStatus) {
		st.ProgressPercent = 70
	})
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func (s *updateService) fetchExpectedSHA256(ctx context.Context, checksumURL, assetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "DevTool/"+s.currentVersion)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download checksum file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("download checksum returned status %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumPayloadBytes))
	if err != nil {
		return "", fmt.Errorf("read checksum file: %w", err)
	}

	digest, ok := parseSHA256ForAsset(string(raw), assetName)
	if !ok {
		return "", fmt.Errorf("%w: checksum entry not found for %s", domain.ErrInvalidState, assetName)
	}
	return digest, nil
}

func parseSHA256ForAsset(content, assetName string) (string, bool) {
	target := strings.ToLower(strings.TrimSpace(assetName))
	lines := strings.Split(content, "\n")
	var singleDigest string
	nonEmptyCount := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		nonEmptyCount++
		fields := strings.Fields(trimmed)
		if len(fields) == 0 {
			continue
		}
		candidateHex := strings.ToLower(fields[0])
		if !isHexSHA256(candidateHex) {
			continue
		}
		if len(fields) == 1 {
			singleDigest = candidateHex
			continue
		}
		fileField := strings.TrimPrefix(fields[len(fields)-1], "*")
		fileBase := strings.ToLower(path.Base(filepath.ToSlash(fileField)))
		if fileBase == target {
			return candidateHex, true
		}
	}
	if nonEmptyCount == 1 && singleDigest != "" {
		return singleDigest, true
	}
	return "", false
}

func isHexSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

func validateArchiveEntryPath(rawName string) (string, error) {
	slashed := filepath.ToSlash(strings.TrimSpace(rawName))
	if slashed == "" || strings.HasPrefix(slashed, "/") {
		return "", fmt.Errorf("%w: unsafe archive entry path %q", domain.ErrInvalidState, rawName)
	}
	for _, seg := range strings.Split(slashed, "/") {
		if seg == ".." {
			return "", fmt.Errorf("%w: archive path traversal rejected (%q)", domain.ErrInvalidState, rawName)
		}
	}
	cleaned := path.Clean(slashed)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("%w: unsafe cleaned archive path %q", domain.ErrInvalidState, rawName)
	}
	return cleaned, nil
}

func extractBinaryFromArchive(archivePath, assetName, expectedBinaryName string, dst io.Writer) error {
	lowerName := strings.ToLower(assetName)
	if strings.HasSuffix(lowerName, ".zip") {
		return extractBinaryFromZip(archivePath, expectedBinaryName, dst)
	}
	return extractBinaryFromTarGz(archivePath, expectedBinaryName, dst)
}

func extractBinaryFromTarGz(archivePath, expectedBinaryName string, dst io.Writer) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("open gzip stream: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, nextErr := tr.Next()
		if nextErr == io.EOF {
			break
		}
		if nextErr != nil {
			return fmt.Errorf("read tar entry: %w", nextErr)
		}
		cleaned, vErr := validateArchiveEntryPath(hdr.Name)
		if vErr != nil {
			return vErr
		}
		if hdr.Typeflag == tar.TypeSymlink || hdr.Typeflag == tar.TypeLink {
			if path.Base(cleaned) == expectedBinaryName {
				return fmt.Errorf("%w: symlink rejected for binary %q", domain.ErrInvalidState, hdr.Name)
			}
			continue
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if path.Base(cleaned) != expectedBinaryName {
			continue
		}
		if hdr.Size > maxExtractedBinaryBytes {
			return fmt.Errorf("%w: extracted binary exceeds size limit", domain.ErrInvalidState)
		}
		written, copyErr := io.Copy(dst, io.LimitReader(tr, maxExtractedBinaryBytes+1))
		if copyErr != nil {
			return fmt.Errorf("extract binary from tar.gz: %w", copyErr)
		}
		if written > maxExtractedBinaryBytes {
			return fmt.Errorf("%w: extracted binary exceeds size limit", domain.ErrInvalidState)
		}
		return nil
	}

	return fmt.Errorf("%w: binary %q not found in archive", domain.ErrInvalidState, expectedBinaryName)
}

func extractBinaryFromZip(archivePath, expectedBinaryName string, dst io.Writer) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open zip archive: %w", err)
	}
	defer zr.Close()

	for _, entry := range zr.File {
		cleaned, vErr := validateArchiveEntryPath(entry.Name)
		if vErr != nil {
			return vErr
		}
		mode := entry.Mode()
		if mode&os.ModeSymlink != 0 {
			if path.Base(cleaned) == expectedBinaryName {
				return fmt.Errorf("%w: symlink rejected for binary %q", domain.ErrInvalidState, entry.Name)
			}
			continue
		}
		if entry.FileInfo().IsDir() || path.Base(cleaned) != expectedBinaryName {
			continue
		}
		if entry.UncompressedSize64 > maxExtractedBinaryBytes {
			return fmt.Errorf("%w: extracted binary exceeds size limit", domain.ErrInvalidState)
		}
		rc, openErr := entry.Open()
		if openErr != nil {
			return fmt.Errorf("open zip entry %q: %w", entry.Name, openErr)
		}
		written, copyErr := io.Copy(dst, io.LimitReader(rc, maxExtractedBinaryBytes+1))
		_ = rc.Close()
		if copyErr != nil {
			return fmt.Errorf("extract binary from zip: %w", copyErr)
		}
		if written > maxExtractedBinaryBytes {
			return fmt.Errorf("%w: extracted binary exceeds size limit", domain.ErrInvalidState)
		}
		return nil
	}

	return fmt.Errorf("%w: binary %q not found in zip archive", domain.ErrInvalidState, expectedBinaryName)
}

func swapExecutableAtomically(exePath, stagedPath, goos string) error {
	backupPath := exePath + ".bak"
	_ = os.Remove(backupPath)

	if err := os.Rename(exePath, backupPath); err != nil {
		return fmt.Errorf("backup current binary %q: %w", exePath, err)
	}
	if err := os.Rename(stagedPath, exePath); err != nil {
		_ = os.Rename(backupPath, exePath)
		return fmt.Errorf("install updated binary to %q: %w", exePath, err)
	}
	if goos != "windows" {
		_ = os.Remove(backupPath)
	}
	return nil
}

func (s *updateService) cleanupStaleBackup() {
	exePath, err := s.execPathFn()
	if err != nil || strings.TrimSpace(exePath) == "" {
		return
	}
	_ = os.Remove(filepath.Clean(exePath) + ".bak")
}

func (s *updateService) shouldCheckNow(ctx context.Context, cfg domain.UpdateSettings) bool {
	if !cfg.AutoCheck {
		return false
	}
	if s.settings == nil {
		return true
	}
	raw, err := s.settings.GetSetting(ctx, string(domain.SettingKeyUpdateLastCheckedAt))
	if err != nil || strings.TrimSpace(raw) == "" {
		return true
	}
	last, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(raw))
	if parseErr != nil {
		return true
	}
	return s.nowFn().Sub(last) >= time.Duration(cfg.CheckIntervalHours)*time.Hour
}

func (s *updateService) runAutoCheckCycle(ctx context.Context) {
	cfg, err := s.GetUpdateSettings(ctx)
	if err != nil || !s.shouldCheckNow(ctx, cfg) {
		return
	}

	res, err := s.CheckForUpdates(ctx, true)
	if err != nil || !res.UpdateAvailable || !cfg.AutoUpdate {
		return
	}

	if _, applyErr := s.ApplyUpdate(ctx); applyErr != nil && s.notif != nil {
		_, _ = s.notif.Notify(ctx, domain.Notification{
			Title:    "Tự động cập nhật DevTool không thành công",
			Message:  applyErr.Error(),
			Level:    domain.NotificationLevelWarning,
			Category: domain.NotificationCategorySystem,
		})
	}
}

func (s *updateService) StartBackgroundChecker(ctx context.Context) {
	s.bgMu.Lock()
	if s.bgCancel != nil {
		s.bgMu.Unlock()
		return
	}
	bgCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	s.bgCancel = cancel
	s.bgDone = done
	s.bgMu.Unlock()

	s.cleanupStaleBackup()

	go func() {
		defer close(done)

		startupTimer := time.NewTimer(s.startupDelay)
		select {
		case <-bgCtx.Done():
			startupTimer.Stop()
			return
		case <-startupTimer.C:
		}

		s.runAutoCheckCycle(bgCtx)

		ticker := time.NewTicker(s.pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-bgCtx.Done():
				return
			case <-ticker.C:
				s.runAutoCheckCycle(bgCtx)
			}
		}
	}()
}

func (s *updateService) StopBackgroundChecker() {
	s.bgMu.Lock()
	cancel := s.bgCancel
	done := s.bgDone
	s.bgCancel = nil
	s.bgDone = nil
	s.bgMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}
