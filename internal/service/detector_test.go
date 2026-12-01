package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"devtool/internal/domain"
	"devtool/internal/service"
	"devtool/internal/testutil"
)

type mockEngineDetector struct {
	dockerFound bool
	dockerVer   string
	podmanFound bool
	podmanVer   string
}

func (m *mockEngineDetector) Detect(ctx context.Context) (bool, string, bool, string) {
	return m.dockerFound, m.dockerVer, m.podmanFound, m.podmanVer
}

type mockFontDetector struct {
	fonts []string
}

func (m *mockFontDetector) DetectFonts(ctx context.Context) []string {
	return m.fonts
}

func TestSettingsService_WithCustomDetectors(t *testing.T) {
	ctx := context.Background()
	_, repo, _ := testutil.SetupTestDB(t)

	// Test case 1: Podman is found, Docker is found -> Auto chooses Podman
	mockED := &mockEngineDetector{
		dockerFound: true,
		dockerVer:   "Docker 25.0",
		podmanFound: true,
		podmanVer:   "Podman 4.9",
	}
	mockFD := &mockFontDetector{
		fonts: []string{"JetBrains Mono", "Fira Code", "Roboto"},
	}

	svc := service.NewSettingsServiceWithDetectors(repo, mockFD, mockED)

	info, err := svc.GetContainerEngineInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, string(domain.ContainerEngineAuto), info.SelectedEngine)
	assert.Equal(t, string(domain.ContainerEnginePodman), info.ActiveEngine)
	assert.True(t, info.DockerFound)
	assert.True(t, info.PodmanFound)

	// Test case 2: Only Docker is found -> Auto falls back to Docker
	mockED.podmanFound = false
	info2, err := svc.GetContainerEngineInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, string(domain.ContainerEngineDocker), info2.ActiveEngine)

	// Test case 3: Neither is found -> Auto resolves to None
	mockED.dockerFound = false
	info3, err := svc.GetContainerEngineInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, string(domain.ContainerEngineNone), info3.ActiveEngine)

	// Test case 4: Selected is podman but not found -> resolves to None
	err = svc.SetSetting(ctx, string(domain.SettingKeyContainerEngine), string(domain.ContainerEnginePodman))
	assert.NoError(t, err)
	info4, err := svc.GetContainerEngineInfo(ctx)
	assert.NoError(t, err)
	assert.Equal(t, string(domain.ContainerEngineNone), info4.ActiveEngine)

	// Test case 5: Custom font detector
	fonts, err := svc.GetSystemFonts(ctx)
	assert.NoError(t, err)
	assert.Equal(t, []string{"JetBrains Mono", "Fira Code", "Roboto"}, fonts)
}

func TestSystemFontDetector_RealScan(t *testing.T) {
	ctx := context.Background()
	detector := service.NewSystemFontDetector()
	fonts := detector.DetectFonts(ctx)
	assert.NotEmpty(t, fonts)

	// Should contain baselines
	foundJB := false
	for _, f := range fonts {
		if f == "JetBrains Mono" {
			foundJB = true
			break
		}
	}
	assert.True(t, foundJB, "expected JetBrains Mono in baseline fonts")

	// Call again should hit cache
	fonts2 := detector.DetectFonts(ctx)
	assert.Equal(t, len(fonts), len(fonts2))
}
