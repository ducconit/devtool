package domain

// AppVersion is the current application semantic version.
// It can be overridden at build time via -ldflags "-X devtool/internal/domain.AppVersion=...".
var AppVersion = "0.2.0"

// Update defaults and settings keys persisted in the SQLite settings table.
const (
	DefaultUpdateRepo               = "ducconit/devtool"
	DefaultUpdateAutoCheck          = true
	DefaultUpdateAutoUpdate         = false
	DefaultUpdateCheckIntervalHours = 6
	DefaultUpdateIncludePrerelease  = false

	SettingKeyUpdateAutoCheck          SettingKey = "update.auto_check"
	SettingKeyUpdateAutoUpdate         SettingKey = "update.auto_update"
	SettingKeyUpdateCheckIntervalHours SettingKey = "update.check_interval_hours"
	SettingKeyUpdateIncludePrerelease  SettingKey = "update.include_prerelease"
	SettingKeyUpdateLastCheckedAt      SettingKey = "update.last_checked_at"
	SettingKeyUpdateLastNotifiedVer    SettingKey = "update.last_notified_version"
)

// UpdateState values reported by UpdateStatus.State.
const (
	UpdateStateIdle        = "idle"
	UpdateStateChecking    = "checking"
	UpdateStateAvailable   = "available"
	UpdateStateUpToDate    = "up_to_date"
	UpdateStateDownloading = "downloading"
	UpdateStateApplying    = "applying"
	UpdateStateApplied     = "applied"
	UpdateStateError       = "error"
)

// UpdateSettings stores user preferences for automatic update checking and self-updating.
type UpdateSettings struct {
	AutoCheck          bool `json:"auto_check"`
	AutoUpdate         bool `json:"auto_update"`
	CheckIntervalHours int  `json:"check_interval_hours"`
	IncludePrerelease  bool `json:"include_prerelease"`
}

// UpdateCheckResult captures the latest release metadata compared against CurrentVersion.
type UpdateCheckResult struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version"`
	UpdateAvailable bool   `json:"update_available"`
	ReleaseName     string `json:"release_name"`
	ReleaseNotes    string `json:"release_notes"`
	ReleaseURL      string `json:"release_url"`
	PublishedAt     string `json:"published_at"`
	AssetName       string `json:"asset_name"`
	AssetURL        string `json:"asset_url"`
	AssetSize       int64  `json:"asset_size"`
	ChecksumURL     string `json:"checksum_url,omitempty"`
	CheckedAt       string `json:"checked_at"`
}

// UpdateApplyResult reports the outcome of downloading and installing an update binary.
type UpdateApplyResult struct {
	Success         bool   `json:"success"`
	PreviousVersion string `json:"previous_version"`
	NewVersion      string `json:"new_version"`
	BinaryPath      string `json:"binary_path"`
	RestartRequired bool   `json:"restart_required"`
	Message         string `json:"message"`
}

// UpdateStatus represents live updater progress and the most recent check metadata.
type UpdateStatus struct {
	State           string             `json:"state"`
	CurrentVersion  string             `json:"current_version"`
	ProgressPercent int                `json:"progress_percent"`
	Message         string             `json:"message"`
	LastError       string             `json:"last_error,omitempty"`
	LastCheckedAt   string             `json:"last_checked_at,omitempty"`
	Latest          *UpdateCheckResult `json:"latest,omitempty"`
}
