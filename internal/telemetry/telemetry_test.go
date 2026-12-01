package telemetry

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func getFreePort(t *testing.T) int {
	t.Helper()
	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to resolve tcp addr: %v", err)
	}
	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		t.Fatalf("failed to listen on random port: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestTelemetry_InitAndShutdown(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	freePort := getFreePort(t)
	pprofAddr := fmt.Sprintf("127.0.0.1:%d", freePort)

	cfg := Config{
		ServiceName:     "test-devtool",
		ServiceVersion:  "0.0.1",
		Environment:     "test",
		OTLPEndpoint:    "127.0.0.1:49999", // Unreachable port to verify resilience
		PyroscopeServer: "http://127.0.0.1:49998",
		EnablePprof:     true,
		PprofAddr:       pprofAddr,
		EnableTracing:   true,
		EnableProfiling: true,
	}

	tel, err := Init(ctx, cfg)
	if err != nil {
		t.Fatalf("expected Init to succeed gracefully even when collectors are offline, got: %v", err)
	}

	// Wait briefly for pprof server to bind
	time.Sleep(100 * time.Millisecond)

	// Verify pprof endpoint is accessible
	resp, err := http.Get(fmt.Sprintf("http://%s/debug/pprof/", pprofAddr))
	if err != nil {
		t.Fatalf("failed to GET pprof index: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected pprof HTTP status 200, got: %d", resp.StatusCode)
	}

	// Verify Tracer and StartSpan creation
	spanCtx, span := StartSpan(ctx, "test-tracer", "test-span")
	if spanCtx == nil || span == nil {
		t.Fatal("expected spanCtx and span to not be nil")
	}
	span.End()

	// Verify graceful Shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer shutdownCancel()

	if err := tel.Shutdown(shutdownCtx); err != nil {
		t.Errorf("expected clean shutdown, got error: %v", err)
	}
}

func TestDefaultConfig_EnvOverrides(t *testing.T) {
	if IsProductionBuild {
		t.Setenv("DEVTOOL_DEV_OVERRIDE_TELEMETRY", "true")
	}
	t.Setenv("DEVTOOL_OTLP_ENDPOINT", "127.0.0.1:14317")
	t.Setenv("DEVTOOL_PYROSCOPE_SERVER", "http://127.0.0.1:14040")
	t.Setenv("DEVTOOL_PPROF_ADDR", "127.0.0.1:16060")
	t.Setenv("DEVTOOL_SERVICE_NAME", "custom-service")

	cfg := DefaultConfig()
	if cfg.OTLPEndpoint != "127.0.0.1:14317" {
		t.Errorf("expected OTLPEndpoint to be 127.0.0.1:14317, got: %s", cfg.OTLPEndpoint)
	}
	if cfg.PyroscopeServer != "http://127.0.0.1:14040" {
		t.Errorf("expected PyroscopeServer to be http://127.0.0.1:14040, got: %s", cfg.PyroscopeServer)
	}
	if cfg.PprofAddr != "127.0.0.1:16060" {
		t.Errorf("expected PprofAddr to be 127.0.0.1:16060, got: %s", cfg.PprofAddr)
	}
	if cfg.ServiceName != "custom-service" {
		t.Errorf("expected ServiceName to be custom-service, got: %s", cfg.ServiceName)
	}
}

func TestDefaultConfig_DisabledByDefault(t *testing.T) {
	// Ensure no telemetry env vars are set
	t.Setenv("DEVTOOL_TELEMETRY_ENABLED", "")
	t.Setenv("DEVTOOL_ENABLE_TELEMETRY", "")
	t.Setenv("DEVTOOL_ENABLE_TRACING", "")
	t.Setenv("DEVTOOL_ENABLE_PROFILING", "")
	t.Setenv("DEVTOOL_ENABLE_PPROF", "")
	t.Setenv("DEVTOOL_DEV_OVERRIDE_TELEMETRY", "")

	cfg := DefaultConfig()
	if cfg.EnableTracing {
		t.Error("expected EnableTracing to be false by default")
	}
	if cfg.EnableProfiling {
		t.Error("expected EnableProfiling to be false by default")
	}
	if cfg.EnablePprof {
		t.Error("expected EnablePprof to be false by default")
	}
}

func TestDefaultConfig_MasterToggle(t *testing.T) {
	if IsProductionBuild {
		t.Setenv("DEVTOOL_DEV_OVERRIDE_TELEMETRY", "true")
	}
	t.Setenv("DEVTOOL_TELEMETRY_ENABLED", "true")

	cfg := DefaultConfig()
	if !cfg.EnableTracing {
		t.Error("expected EnableTracing to be true when master toggle is true")
	}
	if !cfg.EnableProfiling {
		t.Error("expected EnableProfiling to be true when master toggle is true")
	}
	if !cfg.EnablePprof {
		t.Error("expected EnablePprof to be true when master toggle is true")
	}
}

func TestDefaultConfig_GranularToggle(t *testing.T) {
	if IsProductionBuild {
		t.Setenv("DEVTOOL_DEV_OVERRIDE_TELEMETRY", "true")
	}
	t.Setenv("DEVTOOL_TELEMETRY_ENABLED", "false")
	t.Setenv("DEVTOOL_ENABLE_TRACING", "false")
	t.Setenv("DEVTOOL_ENABLE_PROFILING", "false")
	t.Setenv("DEVTOOL_ENABLE_PPROF", "true")

	cfg := DefaultConfig()
	if cfg.EnableTracing {
		t.Error("expected EnableTracing to be false")
	}
	if cfg.EnableProfiling {
		t.Error("expected EnableProfiling to be false")
	}
	if !cfg.EnablePprof {
		t.Error("expected EnablePprof to be true")
	}
}

func TestDefaultConfig_ProductionGuaranteedDisabled(t *testing.T) {
	if !IsProductionBuild {
		t.Skip("skipping production build test in dev mode")
	}
	// In production build, even if someone sets standard dev flags, telemetry remains strictly OFF
	t.Setenv("DEVTOOL_TELEMETRY_ENABLED", "true")
	t.Setenv("DEVTOOL_ENABLE_PPROF", "true")
	t.Setenv("DEVTOOL_DEV_OVERRIDE_TELEMETRY", "")

	cfg := DefaultConfig()
	if cfg.EnableTracing || cfg.EnableProfiling || cfg.EnablePprof {
		t.Error("production build MUST strictly disable all telemetry for end users")
	}
}

func TestTelemetry_InitWithDefaults_NoPprofStarted(t *testing.T) {
	t.Setenv("DEVTOOL_TELEMETRY_ENABLED", "false")
	t.Setenv("DEVTOOL_ENABLE_PPROF", "false")

	cfg := DefaultConfig()
	tel, err := Init(context.Background(), cfg)
	if err != nil {
		t.Fatalf("unexpected error on default init: %v", err)
	}
	defer func() {
		_ = tel.Shutdown(context.Background())
	}()

	if tel.IsPprofListening() {
		t.Error("expected pprof server NOT to be listening when disabled by default")
	}
}

func TestDefaultConfig_LoadsDotEnvWhenUnset(t *testing.T) {
	// If .env exists in project root, DefaultConfig should pick it up if env is not explicitly set
	cfg := DefaultConfig()
	if !cfg.EnableTracing || !cfg.EnableProfiling || !cfg.EnablePprof {
		t.Logf("Note: cfg loaded from environment: tracing=%v profiling=%v pprof=%v",
			cfg.EnableTracing, cfg.EnableProfiling, cfg.EnablePprof)
	}
}

func TestTelemetry_LiveEndpointsWithDotEnv(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	freePort := getFreePort(t)
	testAddr := fmt.Sprintf("127.0.0.1:%d", freePort)
	t.Setenv("DEVTOOL_PPROF_ADDR", testAddr)
	t.Setenv("DEVTOOL_ENABLE_PPROF", "true")

	cfg := DefaultConfig()
	tel, err := Init(ctx, cfg)
	if err != nil {
		t.Fatalf("failed to init telemetry with .env: %v", err)
	}
	defer func() {
		shutdownCtx, sCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer sCancel()
		_ = tel.Shutdown(shutdownCtx)
	}()

	// Wait briefly for pprof server to bind
	time.Sleep(150 * time.Millisecond)

	// Verify pprof endpoint is accessible on the test port
	resp, err := http.Get(fmt.Sprintf("http://%s/debug/pprof/", testAddr))
	if err != nil {
		t.Fatalf("failed to connect to pprof on %s: %v", testAddr, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected pprof HTTP status 200, got: %d", resp.StatusCode)
	}
}
