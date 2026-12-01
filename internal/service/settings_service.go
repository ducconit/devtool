package service

import (
	"context"
	"fmt"

	"devtool/internal/domain"
	"devtool/internal/telemetry"
	"devtool/internal/util"
)

type settingsService struct {
	repo              SettingsRepository
	fontDetector      FontDetector
	engineDetector    ContainerEngineDetector
	autostartProvider AutostartProvider
}

// NewSettingsService creates a new SettingsService using default OS detectors and autostart provider.
func NewSettingsService(repo SettingsRepository) SettingsService {
	return NewSettingsServiceWithDetectors(
		repo,
		NewSystemFontDetector(),
		NewOSContainerEngineDetector(),
	)
}

// NewSettingsServiceWithDetectors allows injecting custom Font and ContainerEngine detectors (Strategy Pattern).
func NewSettingsServiceWithDetectors(
	repo SettingsRepository,
	fontDetector FontDetector,
	engineDetector ContainerEngineDetector,
) SettingsService {
	return &settingsService{
		repo:              repo,
		fontDetector:      fontDetector,
		engineDetector:    engineDetector,
		autostartProvider: NewWailsAutostartProvider(),
	}
}

// NewSettingsServiceWithAllProviders allows injecting custom Font, Engine, and Autostart providers.
func NewSettingsServiceWithAllProviders(
	repo SettingsRepository,
	fontDetector FontDetector,
	engineDetector ContainerEngineDetector,
	autostartProvider AutostartProvider,
) SettingsService {
	return &settingsService{
		repo:              repo,
		fontDetector:      fontDetector,
		engineDetector:    engineDetector,
		autostartProvider: autostartProvider,
	}
}

func (s *settingsService) GetAllSettings(ctx context.Context) (map[string]string, error) {
	return s.repo.GetAllSettings(ctx)
}

func (s *settingsService) GetSetting(ctx context.Context, key string) (string, error) {
	return s.repo.GetSetting(ctx, key)
}

func (s *settingsService) SetSetting(ctx context.Context, key string, value string) error {
	return s.repo.SetSetting(ctx, key, value)
}

func (s *settingsService) GetContainerEngineInfo(ctx context.Context) (domain.ContainerEngineInfo, error) {
	selected, _ := s.repo.GetSetting(ctx, string(domain.SettingKeyContainerEngine))
	if selected == "" {
		selected = string(domain.ContainerEngineAuto)
	}

	info := domain.ContainerEngineInfo{
		SelectedEngine: selected,
	}

	// Use Strategy pattern to detect container tools on host
	dockerFound, dockerVer, podmanFound, podmanVer := s.engineDetector.Detect(ctx)
	info.DockerFound = dockerFound
	info.DockerVersion = dockerVer
	info.PodmanFound = podmanFound
	info.PodmanVersion = podmanVer

	// Resolve Active Engine based on Selected Engine (Auto prioritizes Podman over Docker)
	switch selected {
	case string(domain.ContainerEnginePodman):
		if info.PodmanFound {
			info.ActiveEngine = string(domain.ContainerEnginePodman)
		} else {
			info.ActiveEngine = string(domain.ContainerEngineNone)
		}
	case string(domain.ContainerEngineDocker):
		if info.DockerFound {
			info.ActiveEngine = string(domain.ContainerEngineDocker)
		} else {
			info.ActiveEngine = string(domain.ContainerEngineNone)
		}
	case string(domain.ContainerEngineAuto):
		fallthrough
	default:
		// Auto mode prioritizes Podman over Docker
		if info.PodmanFound {
			info.ActiveEngine = string(domain.ContainerEnginePodman)
		} else if info.DockerFound {
			info.ActiveEngine = string(domain.ContainerEngineDocker)
		} else {
			info.ActiveEngine = string(domain.ContainerEngineNone)
		}
	}

	return info, nil
}

func (s *settingsService) GetTelemetryInfo(ctx context.Context) (domain.TelemetryInfo, error) {
	cfg := telemetry.DefaultConfig()

	// In end-user production releases, telemetry is permanently disabled
	if telemetry.IsProductionBuild {
		return domain.TelemetryInfo{
			IsProductionBuild: true,
			MasterEnabled:     false,
			TracingEnabled:    false,
			ProfilingEnabled:  false,
			PprofEnabled:      false,
			OtlpEndpoint:      "",
			PyroscopeServer:   "",
			PprofAddr:         "",
		}, nil
	}

	// In dev builds, read current stored or runtime overrides
	masterSetting, _ := s.repo.GetSetting(ctx, "telemetry_master")
	masterEnabled := util.ParseBool(masterSetting, cfg.EnableTracing || cfg.EnableProfiling || cfg.EnablePprof)

	tracingSetting, _ := s.repo.GetSetting(ctx, "telemetry_tracing")
	tracingEnabled := util.ParseBool(tracingSetting, cfg.EnableTracing)

	profilingSetting, _ := s.repo.GetSetting(ctx, "telemetry_profiling")
	profilingEnabled := util.ParseBool(profilingSetting, cfg.EnableProfiling)

	pprofSetting, _ := s.repo.GetSetting(ctx, "telemetry_pprof")
	pprofEnabled := util.ParseBool(pprofSetting, cfg.EnablePprof)

	otlpEndpoint, _ := s.repo.GetSetting(ctx, "telemetry_otlp_endpoint")
	if otlpEndpoint == "" {
		otlpEndpoint = cfg.OTLPEndpoint
	}

	pyroscopeServer, _ := s.repo.GetSetting(ctx, "telemetry_pyroscope_server")
	if pyroscopeServer == "" {
		pyroscopeServer = cfg.PyroscopeServer
	}

	pprofAddr, _ := s.repo.GetSetting(ctx, "telemetry_pprof_addr")
	if pprofAddr == "" {
		pprofAddr = cfg.PprofAddr
	}

	return domain.TelemetryInfo{
		IsProductionBuild: false,
		MasterEnabled:     masterEnabled,
		TracingEnabled:    tracingEnabled,
		ProfilingEnabled:  profilingEnabled,
		PprofEnabled:      pprofEnabled,
		OtlpEndpoint:      otlpEndpoint,
		PyroscopeServer:   pyroscopeServer,
		PprofAddr:         pprofAddr,
	}, nil
}

func (s *settingsService) GetSystemFonts(ctx context.Context) ([]string, error) {
	fonts := s.fontDetector.DetectFonts(ctx)
	return fonts, nil
}

func (s *settingsService) GetGeneralSettings(ctx context.Context) (domain.GeneralSettings, error) {
	// 1. Run in background (default: true)
	runBgStr, _ := s.repo.GetSetting(ctx, string(domain.SettingKeyRunInBackground))
	runBg := util.ParseBool(runBgStr, domain.DefaultRunInBackground)

	// 2. Start Minimized (default: false)
	minStr, _ := s.repo.GetSetting(ctx, string(domain.SettingKeyStartMinimized))
	startMin := util.ParseBool(minStr, domain.DefaultStartMinimized)

	// 3. Autostart enabled (query provider, fallback to repo)
	autostart := domain.DefaultAutostart
	if s.autostartProvider != nil {
		if enabled, err := s.autostartProvider.IsEnabled(ctx); err == nil {
			autostart = enabled
		}
	} else {
		autoStr, _ := s.repo.GetSetting(ctx, string(domain.SettingKeyAutostart))
		autostart = util.ParseBool(autoStr, domain.DefaultAutostart)
	}

	return domain.GeneralSettings{
		AutostartEnabled: autostart,
		RunInBackground:  runBg,
		StartMinimized:   startMin,
	}, nil
}

func (s *settingsService) SetAutostart(ctx context.Context, enabled bool) error {
	valStr := "false"
	if enabled {
		valStr = "true"
	}
	if err := s.repo.SetSetting(ctx, string(domain.SettingKeyAutostart), valStr); err != nil {
		return err
	}
	if s.autostartProvider != nil {
		if err := s.autostartProvider.SetEnabled(ctx, enabled); err != nil {
			return fmt.Errorf("failed to configure host autostart: %w", err)
		}
	}
	return nil
}

func (s *settingsService) SetRunInBackground(ctx context.Context, enabled bool) error {
	valStr := "false"
	if enabled {
		valStr = "true"
	}
	return s.repo.SetSetting(ctx, string(domain.SettingKeyRunInBackground), valStr)
}

func (s *settingsService) SetStartMinimized(ctx context.Context, enabled bool) error {
	valStr := "false"
	if enabled {
		valStr = "true"
	}
	return s.repo.SetSetting(ctx, string(domain.SettingKeyStartMinimized), valStr)
}
