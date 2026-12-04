package main

import (
	"context"
	"embed"
	"log"
	"os"
	"sync"
	"sync/atomic"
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

func (w *wailsNotificationBroadcaster) BroadcastVietQRTransaction(tx domain.VietQRTransaction) {
	w.mu.Lock()
	app := w.app
	w.mu.Unlock()
	if app != nil {
		app.Event.Emit("vietqr:tx_updated", tx)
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
	vietqrSvc := service.NewVietQRService(repo, repo, broadcaster)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = vietqrSvc.Shutdown(shutdownCtx)
	}()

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
		vietqrSvc,
	)

	// Query initial general settings
	initialGenSettings, _ := settingsSvc.GetGeneralSettings(context.Background())

	var isQuitting atomic.Bool
	var mainWindowMu sync.RWMutex
	var mainWindow *application.WebviewWindow
	var devBridge *bridge.DevBridgeServer

	revealMainWindow := func() {
		mainWindowMu.RLock()
		w := mainWindow
		mainWindowMu.RUnlock()
		if w == nil || isQuitting.Load() {
			return
		}
		w.Show()
		w.UnMinimise()
		w.Focus()
	}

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
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: service.LinuxAppID,
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
				revealMainWindow()
			},
		},
		OnShutdown: func() {
			isQuitting.Store(true)
			cleanupLinuxTrayDBus()
			updateSvc.StopBackgroundChecker()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = managedSvc.ShutdownProxies(shutdownCtx)
			_ = dbClientSvc.CloseAll(shutdownCtx)
			_ = sshTermSvc.CloseAll(shutdownCtx)
			_ = vietqrSvc.Shutdown(shutdownCtx)
			if devBridge != nil {
				_ = devBridge.Shutdown(shutdownCtx)
			}
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Linux: application.LinuxOptions{
			ApplicationID:                 service.LinuxAppID,
			ProgramName:                   service.LinuxAppID,
			DisableQuitOnLastWindowClosed: true,
		},
	})
	broadcaster.SetApp(app)

	// Start Dev Bridge Server on 127.0.0.1:9246 after SingleInstance check so a
	// second instance exits cleanly without colliding on :9246 or background jobs.
	if !telemetry.IsProductionBuild || os.Getenv("DEVTOOL_DEV_BRIDGE") == "true" {
		devBridge = bridge.NewDevBridgeServer(devToolBridge)
		if err := devBridge.Start("127.0.0.1:9246"); err != nil {
			log.Printf("[bridge] info: dev bridge server not started on :9246: %v", err)
		}
	}
	updateSvc.StartBackgroundChecker(context.Background())

	// Create main window (frameless desktop window with custom tabs & sidebars)
	createdWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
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
	mainWindowMu.Lock()
	mainWindow = createdWindow
	mainWindowMu.Unlock()

	// Register window closing hook: if run in background is enabled, hide window instead of exiting.
	// When quitting intentionally (e.g. from tray), let close proceed without re-hiding.
	createdWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if isQuitting.Load() {
			return
		}
		gen, err := settingsSvc.GetGeneralSettings(context.Background())
		if err == nil && gen.RunInBackground {
			e.Cancel()
			createdWindow.Hide()
			return
		}
		if isQuitting.CompareAndSwap(false, true) {
			cleanupLinuxTrayDBus()
			go app.Quit()
		}
	})

	// Initialize System Tray Icon and Context Menu
	tray := app.SystemTray.New()
	tray.SetLabel("DevTool")
	tray.SetIcon(appIcon)
	tray.SetTooltip("DevTool — Developer Workstation Control Center")

	trayMenu := app.NewMenu()
	trayMenu.Add("Mở DevTool").OnClick(func(_ *application.Context) {
		revealMainWindow()
	})
	trayMenu.Add("Ẩn cửa sổ").OnClick(func(_ *application.Context) {
		if !isQuitting.Load() {
			createdWindow.Hide()
		}
	})
	trayMenu.AddSeparator()
	trayMenu.Add("Thoát DevTool").OnClick(func(_ *application.Context) {
		if !isQuitting.CompareAndSwap(false, true) {
			return
		}
		// Defer Quit slightly off the synchronous D-Bus click callback so StatusNotifier
		// activation-token/menu acknowledgement completes cleanly before D-Bus/GTK teardown.
		go func() {
			time.Sleep(50 * time.Millisecond)
			cleanupLinuxTrayDBus()
			app.Quit()
		}()
	})

	tray.SetMenu(trayMenu)
	tray.OnClick(func() {
		if isQuitting.Load() {
			return
		}
		if createdWindow.IsVisible() {
			createdWindow.Hide()
		} else {
			revealMainWindow()
		}
	})

	// Run application
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
