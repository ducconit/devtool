package main

import (
	"context"
	"embed"
	"log"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"devtool/internal/bridge"
	"devtool/internal/database"
	"devtool/internal/db"
	"devtool/internal/domain"
	"devtool/internal/repository"
	"devtool/internal/service"
	"devtool/internal/telemetry"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
//
//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func init() {
	// Register system events if needed
	application.RegisterEvent[string]("status_update")
}

type wailsNotificationBroadcaster struct {
	mu  sync.Mutex
	app *application.App
}

func (w *wailsNotificationBroadcaster) SetApp(app *application.App) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.app = app
}

func (w *wailsNotificationBroadcaster) BroadcastNotification(n domain.Notification) {
	w.mu.Lock()
	app := w.app
	w.mu.Unlock()
	if app != nil {
		app.Event.Emit("notification:new", n)
	}
}

func (w *wailsNotificationBroadcaster) BroadcastUpdateStatus(status domain.UpdateStatus) {
	w.mu.Lock()
	app := w.app
	w.mu.Unlock()
	if app != nil {
		app.Event.Emit("update:status", status)
	}
}

func (w *wailsNotificationBroadcaster) BroadcastSSHOutput(chunk domain.SSHTerminalOutputChunk) {
	w.mu.Lock()
	app := w.app
	w.mu.Unlock()
	if app != nil {
		app.Event.Emit("ssh:output", chunk)
	}
}

func main() {
	// 1. Initialize Telemetry (OpenTelemetry tracing, Pyroscope profiling, net/http/pprof)
	// By default, ALL telemetry is DISABLED (Privacy by default).
	// To enable: DEVTOOL_TELEMETRY_ENABLED=true or DEVTOOL_ENABLE_TRACING=true, etc.
	telemetryCtx := context.Background()
	telCfg := telemetry.DefaultConfig()
	tel, err := telemetry.Init(telemetryCtx, telCfg)
	if err != nil {
		log.Printf("[telemetry] warning: failed to initialize telemetry: %v", err)
	} else {
		if telCfg.EnableTracing || telCfg.EnableProfiling || telCfg.EnablePprof {
			log.Printf("[telemetry] enabled: tracing=%v profiling=%v pprof=%v",
				telCfg.EnableTracing, telCfg.EnableProfiling, telCfg.EnablePprof)
		}
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = tel.Shutdown(shutdownCtx)
		}()
	}

	// 2. Initialize local SQLite database and embedded migrations
	sqlDB, err := database.InitDB("")
	if err != nil {
		log.Fatalf("failed to initialize sqlite database: %v", err)
	}
	defer sqlDB.Close()

	// Dependency Injection adhering to strict DIP (Clean Architecture)
	querier := db.New(sqlDB)
	repo := repository.NewSQLiteRepository(querier)

	agentSvc := service.NewAgentService(repo)
	devopsSvc := service.NewDevOpsService(repo)
	domainSvc := service.NewDomainService(repo)
	dsnSvc := service.NewDSNService(repo)
	serverSvc := service.NewServerService(repo)
	systemSvc := service.NewSystemService()
	settingsSvc := service.NewSettingsService(repo)
	managedSvc := service.NewManagedServiceService(repo, settingsSvc)
	dbClientSvc := service.NewDatabaseClientService(repo)

	iconPath := service.EnsureAppIcon(appIcon)
	broadcaster := &wailsNotificationBroadcaster{}
	desktopNotifier := service.NewOSDesktopNotifier(iconPath)
	notifSvc := service.NewNotificationService(repo, repo, desktopNotifier, broadcaster)
	updateSvc := service.NewUpdateService(repo, notifSvc, broadcaster)
	sshTermSvc := service.NewSSHTerminalService(repo, broadcaster)

	devToolBridge := bridge.NewDevToolService(
		agentSvc,
		devopsSvc,
		domainSvc,
		dsnSvc,
		serverSvc,
		systemSvc,
		settingsSvc,
		notifSvc,
		managedSvc,
		dbClientSvc,
		updateSvc,
		sshTermSvc,
	)

	// Start Dev Bridge Server on 127.0.0.1:9246 so that browsers opening http://localhost:9245
	// during `make dev` communicate with the real Go backend via Vite reverse proxy with real data.
	// Only enabled in local development builds or when explicitly forced by environment variable.
	var devBridge *bridge.DevBridgeServer
	if !telemetry.IsProductionBuild || os.Getenv("DEVTOOL_DEV_BRIDGE") == "true" {
		devBridge = bridge.NewDevBridgeServer(devToolBridge)
		if err := devBridge.Start("127.0.0.1:9246"); err != nil {
			log.Printf("[bridge] info: dev bridge server not started on :9246: %v", err)
		}
	}

	// Query initial general settings
	initialGenSettings, _ := settingsSvc.GetGeneralSettings(context.Background())

	// Create a new Wails v3 application
	app := application.New(application.Options{
		Name:        "DevTool",
		Description: "Cross-platform CLI & Desktop workstation control center for developers",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(devToolBridge),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Server: application.ServerOptions{
			Host: "127.0.0.1",
			Port: 9246,
			WebSocketOriginPatterns: []string{
				"http://localhost:9245",
				"http://127.0.0.1:9245",
				"http://localhost:5173",
				"http://127.0.0.1:5173",
			},
		},
		OnShutdown: func() {
			updateSvc.StopBackgroundChecker()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = managedSvc.ShutdownProxies(shutdownCtx)
			_ = dbClientSvc.CloseAll(shutdownCtx)
			_ = sshTermSvc.CloseAll(shutdownCtx)
			if devBridge != nil {
				_ = devBridge.Shutdown(shutdownCtx)
			}
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})
	broadcaster.SetApp(app)
	updateSvc.StartBackgroundChecker(context.Background())

	// Create main window (frameless desktop window with custom tabs & sidebars)
	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "DevTool — Developer Workstation Control Center",
		Width:     1360,
		Height:    860,
		Frameless: true,
		Hidden:    initialGenSettings.StartMinimized,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 0,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(9, 14, 26),
		URL:              "/",
	})

	// Register window closing hook: if run in background is enabled, hide window instead of exiting
	mainWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		gen, err := settingsSvc.GetGeneralSettings(context.Background())
		if err == nil && gen.RunInBackground {
			e.Cancel()
			mainWindow.Hide()
		}
	})

	// Initialize System Tray Icon and Context Menu
	tray := app.SystemTray.New()
	tray.SetIcon(appIcon)
	tray.SetTooltip("DevTool — Developer Workstation Control Center")

	trayMenu := app.NewMenu()
	trayMenu.Add("Mở DevTool").OnClick(func(_ *application.Context) {
		mainWindow.Show()
		mainWindow.Focus()
	})
	trayMenu.Add("Ẩn cửa sổ").OnClick(func(_ *application.Context) {
		mainWindow.Hide()
	})
	trayMenu.AddSeparator()
	trayMenu.Add("Thoát DevTool").OnClick(func(_ *application.Context) {
		app.Quit()
	})

	tray.SetMenu(trayMenu)
	tray.OnClick(func() {
		if mainWindow.IsVisible() {
			mainWindow.Hide()
		} else {
			mainWindow.Show()
			mainWindow.Focus()
		}
	})

	// Run application
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
