package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"devtool/internal/service"
	"devtool/internal/telemetry"
	"devtool/internal/testutil"
	mocks "devtool/mocks/service"
)

func TestSettingsService_DatabaseIntegration(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)
	svc := service.NewSettingsService(repo)

	// 1. Initial get should return empty string for unset key
	val, err := svc.GetSetting(ctx, "font_size")
	assert.NoError(t, err)
	assert.Empty(t, val)

	// 2. Set setting
	err = svc.SetSetting(ctx, "font_size", "15px")
	assert.NoError(t, err)

	val, err = svc.GetSetting(ctx, "font_size")
	assert.NoError(t, err)
	assert.Equal(t, "15px", val)

	// 3. Upsert update setting
	err = svc.SetSetting(ctx, "font_size", "16px")
	assert.NoError(t, err)

	val, err = svc.GetSetting(ctx, "font_size")
	assert.NoError(t, err)
	assert.Equal(t, "16px", val)

	// 4. GetAllSettings
	err = svc.SetSetting(ctx, "theme", "dracula")
	assert.NoError(t, err)
	err = svc.SetSetting(ctx, "container_engine", "auto")
	assert.NoError(t, err)

	all, err := svc.GetAllSettings(ctx)
	assert.NoError(t, err)
	assert.Len(t, all, 3)
	assert.Equal(t, "dracula", all["theme"])
	assert.Equal(t, "16px", all["font_size"])
	assert.Equal(t, "auto", all["container_engine"])
}

func TestSettingsService_GetContainerEngineInfo(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)
	svc := service.NewSettingsService(repo)

	// Default engine selection is "auto"
	info, err := svc.GetContainerEngineInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "auto", info.SelectedEngine)
	assert.NotEmpty(t, info.ActiveEngine)

	// Switch to "docker"
	err = svc.SetSetting(ctx, "container_engine", "docker")
	assert.NoError(t, err)

	infoDocker, err := svc.GetContainerEngineInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "docker", infoDocker.SelectedEngine)
	if infoDocker.DockerFound {
		assert.Equal(t, "docker", infoDocker.ActiveEngine)
	}

	// Switch to "podman"
	err = svc.SetSetting(ctx, "container_engine", "podman")
	assert.NoError(t, err)

	infoPodman, err := svc.GetContainerEngineInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "podman", infoPodman.SelectedEngine)
	if !infoPodman.PodmanFound {
		assert.Equal(t, "none", infoPodman.ActiveEngine)
	}
}

func TestSettingsService_GetTelemetryInfo(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)
	svc := service.NewSettingsService(repo)

	info, err := svc.GetTelemetryInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, telemetry.IsProductionBuild, info.IsProductionBuild)

	if !info.IsProductionBuild {
		// In dev mode, verify override toggles
		err = svc.SetSetting(ctx, "telemetry_master", "true")
		assert.NoError(t, err)
		err = svc.SetSetting(ctx, "telemetry_tracing", "true")
		assert.NoError(t, err)

		infoUpdated, err := svc.GetTelemetryInfo(ctx)
		assert.NoError(t, err)
		assert.True(t, infoUpdated.MasterEnabled)
		assert.True(t, infoUpdated.TracingEnabled)
	}
}

func TestSettingsService_WithMock(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewMockSettingsRepository(t)
	svc := service.NewSettingsService(mockRepo)

	mockRepo.EXPECT().GetSetting(ctx, "theme").Return("dracula", nil).Once()
	val, err := svc.GetSetting(ctx, "theme")
	assert.NoError(t, err)
	assert.Equal(t, "dracula", val)

	mockRepo.EXPECT().SetSetting(ctx, "theme", "dracula-darker").Return(nil).Once()
	err = svc.SetSetting(ctx, "theme", "dracula-darker")
	assert.NoError(t, err)
}

func TestSettingsService_GetSystemFonts(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)
	svc := service.NewSettingsService(repo)

	fonts, err := svc.GetSystemFonts(ctx)
	assert.NoError(t, err)
	assert.NotEmpty(t, fonts)
	// Should contain curated baseline fonts like "Inter" or "Fira Code"
	assert.Contains(t, fonts, "Inter")
	assert.Contains(t, fonts, "Fira Code")

	// Calling a second time should hit memory cache and return identical list
	fontsCached, err := svc.GetSystemFonts(ctx)
	assert.NoError(t, err)
	assert.Equal(t, len(fonts), len(fontsCached))
}

func TestSettingsService_GeneralSettings(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)
	svc := service.NewSettingsService(repo)

	// 1. Initial defaults
	gen, err := svc.GetGeneralSettings(ctx)
	assert.NoError(t, err)
	assert.True(t, gen.RunInBackground, "expected RunInBackground to be true by default")
	assert.False(t, gen.AutostartEnabled, "expected AutostartEnabled to be false by default")
	assert.False(t, gen.StartMinimized, "expected StartMinimized to be false by default")

	// 2. Set Autostart
	err = svc.SetAutostart(ctx, true)
	assert.NoError(t, err)

	// 3. Set Run in background
	err = svc.SetRunInBackground(ctx, false)
	assert.NoError(t, err)

	// 4. Set Start Minimized
	err = svc.SetStartMinimized(ctx, true)
	assert.NoError(t, err)

	updated, err := svc.GetGeneralSettings(ctx)
	assert.NoError(t, err)
	assert.False(t, updated.RunInBackground)
	assert.True(t, updated.StartMinimized)

	// 5. Verify calling SetRunInBackground does NOT overwrite StartMinimized (regression test)
	err = svc.SetRunInBackground(ctx, true)
	assert.NoError(t, err)

	updatedAfterRunBg, err := svc.GetGeneralSettings(ctx)
	assert.NoError(t, err)
	assert.True(t, updatedAfterRunBg.RunInBackground)
	assert.True(t, updatedAfterRunBg.StartMinimized, "StartMinimized should remain true after changing RunInBackground")
}
