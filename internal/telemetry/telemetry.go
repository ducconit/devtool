package telemetry

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/grafana/pyroscope-go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"

	"devtool/internal/util"
)

// Config defines the configuration for telemetry, profiling, and tracing.
type Config struct {
	ServiceName     string
	ServiceVersion  string
	Environment     string
	OTLPEndpoint    string
	PyroscopeServer string
	EnablePprof     bool
	PprofAddr       string
	EnableTracing   bool
	EnableProfiling bool
}

func getEnvOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getBoolEnv(key string, fallback bool) bool {
	return util.ParseBool(os.Getenv(key), fallback)
}

var dotEnvOnce sync.Once

func loadDotEnv(filenames ...string) {
	dotEnvOnce.Do(func() {
		for _, filename := range filenames {
			data, err := os.ReadFile(filename)
			if err != nil {
				continue
			}
			lines := strings.Split(string(data), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				parts := strings.SplitN(line, "=", 2)
				if len(parts) == 2 {
					k := strings.TrimSpace(parts[0])
					v := strings.TrimSpace(parts[1])
					v = strings.Trim(v, `"'`)
					if _, exists := os.LookupEnv(k); !exists {
						_ = os.Setenv(k, v)
					}
				}
			}
			return
		}
	})
}

// DefaultConfig provides telemetry configuration.
// Telemetry is strictly an internal developer-only tool for performance benchmarking,
// profiling, and latency optimization.
//
// In end-user production releases:
// Telemetry is ALWAYS disabled by default and will NOT start unless explicitly overridden
// by a developer with DEVTOOL_DEV_OVERRIDE_TELEMETRY=true.
//
// In local development builds:
// Telemetry is disabled by default (Privacy by default) and can be enabled by developers via:
// - DEVTOOL_TELEMETRY_ENABLED=true (master switch)
// - DEVTOOL_ENABLE_TRACING=true
// - DEVTOOL_ENABLE_PROFILING=true
// - DEVTOOL_ENABLE_PPROF=true
func DefaultConfig() Config {
	loadDotEnv(".env", "../.env", "../../.env")

	if IsProductionBuild && !getBoolEnv("DEVTOOL_DEV_OVERRIDE_TELEMETRY", false) {
		return Config{
			ServiceName:     "devtool",
			ServiceVersion:  "1.0.0",
			Environment:     "production",
			OTLPEndpoint:    "",
			PyroscopeServer: "",
			EnablePprof:     false,
			PprofAddr:       "",
			EnableTracing:   false,
			EnableProfiling: false,
		}
	}

	masterEnabled := getBoolEnv("DEVTOOL_TELEMETRY_ENABLED", false) || getBoolEnv("DEVTOOL_ENABLE_TELEMETRY", false)

	otlpEndpoint := getEnvOrDefault("DEVTOOL_OTLP_ENDPOINT",
		getEnvOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "127.0.0.1:4317"))
	pyroscopeServer := getEnvOrDefault("DEVTOOL_PYROSCOPE_SERVER", "http://127.0.0.1:4040")
	pprofAddr := getEnvOrDefault("DEVTOOL_PPROF_ADDR", "127.0.0.1:6060")

	enableTracing := getBoolEnv("DEVTOOL_ENABLE_TRACING", masterEnabled)
	enableProfiling := getBoolEnv("DEVTOOL_ENABLE_PROFILING", masterEnabled)
	enablePprof := getBoolEnv("DEVTOOL_ENABLE_PPROF", masterEnabled)

	return Config{
		ServiceName:     getEnvOrDefault("DEVTOOL_SERVICE_NAME", "devtool"),
		ServiceVersion:  "1.0.0",
		Environment:     getEnvOrDefault("DEVTOOL_ENV", "development"),
		OTLPEndpoint:    otlpEndpoint,
		PyroscopeServer: pyroscopeServer,
		EnablePprof:     enablePprof,
		PprofAddr:       pprofAddr,
		EnableTracing:   enableTracing,
		EnableProfiling: enableProfiling,
	}
}

// Telemetry manages the lifecycle of tracing, continuous profiling, and pprof.
type Telemetry struct {
	config            Config
	tracerProvider    *sdktrace.TracerProvider
	pyroscopeProfiler *pyroscope.Profiler
	pprofServer       *http.Server
}

// Init initializes OpenTelemetry tracing, Pyroscope continuous profiling, and net/http/pprof.
// It is designed to be fully resilient: if Jaeger or Pyroscope collectors are offline,
// the application continues operating smoothly without blocking or panicking.
func Init(ctx context.Context, cfg Config) (*Telemetry, error) {
	t := &Telemetry{config: cfg}

	// 1. Initialize OpenTelemetry Tracing
	if cfg.EnableTracing {
		tp, err := initTracer(ctx, cfg)
		if err != nil {
			log.Printf("[telemetry] warning: failed to initialize OTLP tracer exporter: %v", err)
		} else {
			t.tracerProvider = tp
			otel.SetTracerProvider(tp)
		}
	}

	// 2. Initialize Pyroscope Continuous Profiler
	if cfg.EnableProfiling && cfg.PyroscopeServer != "" {
		profiler, err := pyroscope.Start(pyroscope.Config{
			ApplicationName: cfg.ServiceName,
			ServerAddress:   cfg.PyroscopeServer,
			Logger:          nil, // Silent fallback if pyroscope is offline
			ProfileTypes: []pyroscope.ProfileType{
				pyroscope.ProfileCPU,
				pyroscope.ProfileAllocObjects,
				pyroscope.ProfileAllocSpace,
				pyroscope.ProfileInuseObjects,
				pyroscope.ProfileInuseSpace,
				pyroscope.ProfileGoroutines,
			},
		})
		if err != nil {
			log.Printf("[telemetry] warning: failed to start pyroscope profiler: %v", err)
		} else {
			t.pyroscopeProfiler = profiler
		}
	}

	// 3. Initialize net/http/pprof Endpoint
	if cfg.EnablePprof && cfg.PprofAddr != "" {
		mux := http.NewServeMux()
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

		server := &http.Server{
			Addr:              cfg.PprofAddr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		}
		t.pprofServer = server

		// Run pprof server on a background goroutine bound to localhost
		go func() {
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Printf("[telemetry] pprof server exited: %v", err)
			}
		}()
	}

	return t, nil
}

// Tracer returns an OpenTelemetry Tracer with the given instrumentation name.
func Tracer(name string) trace.Tracer {
	return otel.Tracer(name)
}

// StartSpan creates a new active span with standard error & status handling.
func StartSpan(ctx context.Context, tracerName, spanName string) (context.Context, trace.Span) {
	return otel.Tracer(tracerName).Start(ctx, spanName)
}

// Shutdown cleanly stops all telemetry resources (pprof, tracer provider, profiler).
func (t *Telemetry) Shutdown(ctx context.Context) error {
	var errs []error

	// 1. Shutdown pprof server
	if t.pprofServer != nil {
		if err := t.pprofServer.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("pprof shutdown: %w", err))
		}
	}

	// 2. Stop Pyroscope profiler
	if t.pyroscopeProfiler != nil {
		if err := t.pyroscopeProfiler.Stop(); err != nil {
			errs = append(errs, fmt.Errorf("pyroscope stop: %w", err))
		}
	}

	// 3. Flush & shutdown OTel TracerProvider
	if t.tracerProvider != nil {
		flushCtx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
		defer cancel()
		if err := t.tracerProvider.Shutdown(flushCtx); err != nil {
			// In local dev mode, an offline Jaeger collector may cause a flush deadline exceeded.
			// We log it as debug info rather than failing shutdown.
			if !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
				errs = append(errs, fmt.Errorf("tracer provider shutdown: %w", err))
			}
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func initTracer(ctx context.Context, cfg Config) (*sdktrace.TracerProvider, error) {
	// Create OTLP gRPC exporter with 2-second timeout to avoid app startup lag if Jaeger is offline
	ctxInit, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	exporter, err := otlptracegrpc.New(ctxInit,
		otlptracegrpc.WithInsecure(),
		otlptracegrpc.WithEndpoint(cfg.OTLPEndpoint),
		otlptracegrpc.WithDialOption(),
	)
	if err != nil {
		return nil, fmt.Errorf("creating otlp grpc exporter: %w", err)
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.ServiceName),
			semconv.ServiceVersionKey.String(cfg.ServiceVersion),
			semconv.DeploymentEnvironmentKey.String(cfg.Environment),
		),
	)
	if err != nil {
		res = resource.Default()
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(
			exporter,
			sdktrace.WithExportTimeout(500*time.Millisecond),
			sdktrace.WithBatchTimeout(1*time.Second),
		),
		sdktrace.WithResource(res),
	)

	return tp, nil
}

// IsPprofListening checks if the pprof server is reachable at the configured address.
func (t *Telemetry) IsPprofListening() bool {
	if t.pprofServer == nil {
		return false
	}
	conn, err := net.DialTimeout("tcp", t.config.PprofAddr, 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
