package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"devtool/internal/domain"
)

// Wails v3 Method IDs as generated in frontend bindings
const (
	MethodApplyUpdate                uint32 = 1755795371
	MethodCheckForUpdates            uint32 = 2399158705
	MethodClearAllNotifications      uint32 = 2032426986
	MethodCloseSSHTerminalSession    uint32 = 3406594960
	MethodCreateAgent                uint32 = 28843867
	MethodCreateDSN                  uint32 = 4013933755
	MethodCreateDomain               uint32 = 341630226
	MethodCreateProjectDirectory     uint32 = 37667558
	MethodCreateServer               uint32 = 521071081
	MethodCreateService              uint32 = 2995843045
	MethodCreateSockudoApp           uint32 = 3980136811
	MethodDeleteAgent                uint32 = 1535327110
	MethodDeleteDSN                  uint32 = 2724264138
	MethodDeleteDatabaseConnection   uint32 = 2567252592
	MethodDeleteDomain               uint32 = 867893329
	MethodDeleteNotification         uint32 = 2905792422
	MethodDeleteServer               uint32 = 298616626
	MethodDeleteService              uint32 = 749978948
	MethodDeleteSockudoApp           uint32 = 1700972392
	MethodDeleteTableRow             uint32 = 1816313421
	MethodExecManagedServiceCommand  uint32 = 2704796100
	MethodExecuteQuery               uint32 = 4292989999
	MethodExportDatabase             uint32 = 1990554757
	MethodExportServers              uint32 = 55048560
	MethodFetchTableRecords          uint32 = 952767212
	MethodGetAllSettings             uint32 = 1723319160
	MethodGetContainerEngineInfo     uint32 = 3183772655
	MethodGetGeneralSettings         uint32 = 2841700203
	MethodGetManagedServiceLogs      uint32 = 3162614205
	MethodGetNotificationSettings    uint32 = 1731335392
	MethodGetSetting                 uint32 = 2558214722
	MethodGetSockudoSnapshot         uint32 = 3027723244
	MethodGetSystemFonts             uint32 = 2052497975
	MethodGetSystemStats             uint32 = 3867802874
	MethodGetTableSchema             uint32 = 3535749525
	MethodGetTelemetryInfo           uint32 = 1565620029
	MethodGetUnreadNotificationCount uint32 = 1073380197
	MethodGetUpdateSettings          uint32 = 255026354
	MethodGetUpdateStatus            uint32 = 1245191753
	MethodImportDatabase             uint32 = 472789810
	MethodImportServers              uint32 = 587751677
	MethodInsertTableRow             uint32 = 3434654539
	MethodInspectProjectDirectory    uint32 = 1868042070
	MethodListAgents                 uint32 = 1012265264
	MethodListDSN                    uint32 = 260475811
	MethodListDatabaseConnections    uint32 = 276908968
	MethodListDatabases              uint32 = 1560286776
	MethodListDomains                uint32 = 848711499
	MethodListManagedServices        uint32 = 3504107039
	MethodListNotifications          uint32 = 749241674
	MethodListSSHTerminalSessions    uint32 = 3410701609
	MethodListServers                uint32 = 1543698918
	MethodListServices               uint32 = 3521638938
	MethodListSockudoApps            uint32 = 1031327024
	MethodListTables                 uint32 = 2850161179
	MethodMarkAllNotificationsAsRead uint32 = 3926394830
	MethodMarkNotificationAsRead     uint32 = 3357808448
	MethodOpenSSHTerminalSession     uint32 = 3772072540
	MethodPickProjectDirectory       uint32 = 2999458843
	MethodPingServer                 uint32 = 39678949
	MethodPollSSHTerminalOutput      uint32 = 807729298
	MethodPreviewImportServers       uint32 = 3448106609
	MethodResetManagedService        uint32 = 3228329653
	MethodResizeSSHTerminalSession   uint32 = 624112808
	MethodRestartManagedService      uint32 = 2808305317
	MethodRevealServerPassword       uint32 = 2157562805
	MethodSaveDatabaseConnection     uint32 = 2245683478
	MethodSendTestNotification       uint32 = 1494842467
	MethodSetAutostart               uint32 = 4218088367
	MethodSetRunInBackground         uint32 = 917296668
	MethodSetSetting                 uint32 = 3363738518
	MethodSetStartMinimized          uint32 = 519068802
	MethodStartAgent                 uint32 = 1774243991
	MethodStartManagedService        uint32 = 1189940434
	MethodStopAgent                  uint32 = 9885207
	MethodStopManagedService         uint32 = 70534482
	MethodTerminateSockudoUser       uint32 = 3341726766
	MethodTestDatabaseConnection     uint32 = 3945000447
	MethodTestDatabaseSSHTunnel      uint32 = 2499116897
	MethodToggleService              uint32 = 1817275897
	MethodTriggerSockudoEvent        uint32 = 3855286428
	MethodTrustSSHHostKey            uint32 = 2177744659
	MethodUpdateManagedServiceConfig uint32 = 2229628273
	MethodUpdateNotificationSettings uint32 = 352277105
	MethodUpdateSockudoApp           uint32 = 2164450466
	MethodUpdateTableRow                 uint32 = 428660299
	MethodUpdateUpdateSettings           uint32 = 3356418679
	MethodWriteSSHTerminalSession        uint32 = 3036977399
	MethodGetVietQRServerStatus          uint32 = 3872494112
	MethodStartVietQRServer              uint32 = 222097162
	MethodStopVietQRServer               uint32 = 2928563082
	MethodUpdateVietQRServerConfig       uint32 = 2994806077
	MethodListVietQRProjects             uint32 = 1349198067
	MethodCreateVietQRProject            uint32 = 3257711850
	MethodUpdateVietQRProject            uint32 = 1744173793
	MethodDeleteVietQRProject            uint32 = 2025066599
	MethodRotateVietQRProjectCredentials uint32 = 1902718635
	MethodListVietQRTransactions         uint32 = 903987964
	MethodCreateVietQRManualTransaction  uint32 = 4208179857
	MethodMarkVietQRTransactionPaid      uint32 = 1891928362
	MethodRetryVietQRTransactionCallback uint32 = 1029598950
	MethodCancelVietQRTransaction        uint32 = 35220837
	MethodDeleteVietQRTransaction        uint32 = 2829116242
	MethodListSupportedVietQRBanks       uint32 = 3498544218
)

// DevBridgeServer exposes an HTTP bridge on localhost for web browsers to access real Go data
// when developing outside of the native desktop window.
type DevBridgeServer struct {
	bridge   *DevToolService
	server   *http.Server
	listener net.Listener
	mu       sync.Mutex
	running  bool
}

// NewDevBridgeServer creates a new DevBridgeServer wrapping DevToolService.
func NewDevBridgeServer(b *DevToolService) *DevBridgeServer {
	return &DevBridgeServer{bridge: b}
}

// Start begins listening on addr (e.g. "127.0.0.1:9246") in a background goroutine.
func (s *DevBridgeServer) Start(addr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("dev bridge failed to listen on %s: %w", addr, err)
	}

	s.listener = listener
	s.server = &http.Server{
		Handler:      s,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 150 * time.Second,
	}
	s.running = true

	go func() {
		if err := s.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("[DevBridgeServer] error: %v", err)
		}
	}()

	log.Printf("[DevBridgeServer] listening on http://%s (browser proxy endpoint)", addr)
	return nil
}

// Shutdown stops the HTTP server gracefully.
func (s *DevBridgeServer) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.server == nil {
		return nil
	}

	s.running = false
	return s.server.Shutdown(ctx)
}

type wailsRPCRequest struct {
	Object int `json:"object"`
	Method int `json:"method"`
	Args   struct {
		CallID   string          `json:"call-id"`
		MethodID uint32          `json:"methodID"`
		Args     json.RawMessage `json:"args"`
	} `json:"args"`
}

var allowedOrigins = map[string]bool{
	"http://localhost:9245": true,
	"http://127.0.0.1:9245": true,
	"http://localhost:5173": true,
	"http://127.0.0.1:5173": true,
	"http://localhost:4173": true,
	"http://127.0.0.1:4173": true,
	"http://localhost:9246": true,
	"http://127.0.0.1:9246": true,
}

func isAllowedHost(host string) bool {
	h := host
	if strings.Contains(host, ":") {
		var err error
		h, _, err = net.SplitHostPort(host)
		if err != nil {
			return false
		}
	}
	return h == "localhost" || h == "127.0.0.1" || h == ""
}

func (s *DevBridgeServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// DNS Rebinding defense: validate Host header
	if !isAllowedHost(r.Host) {
		http.Error(w, "Forbidden Host", http.StatusForbidden)
		return
	}

	// Strict CORS Validation: Only allow local development origin endpoints
	origin := r.Header.Get("Origin")
	if origin != "" {
		if !allowedOrigins[origin] {
			http.Error(w, "Forbidden Origin", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, x-wails-client-id, x-wails-window-id, x-wails-window-name")
		w.Header().Set("Vary", "Origin")
	}

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := r.URL.Path
	switch path {
	case "/wails/custom.js":
		w.Header().Set("Content-Type", "application/javascript")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("// custom.js dev placeholder\n"))
		return

	case "/wails/runtime":
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		s.handleRuntime(w, r)
		return

	default:
		http.NotFound(w, r)
	}
}

func (s *DevBridgeServer) handleRuntime(w http.ResponseWriter, r *http.Request) {
	// Limit payload body to 1MB to prevent memory exhaustion DoS
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

	var req wailsRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("invalid JSON payload: %v", err), http.StatusBadRequest)
		return
	}

	if req.Object != 0 {
		// Non-method call (e.g. CancelCall=10, Window=6, Events=3) in browser dev mode
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("null"))
		return
	}

	methodID := req.Args.MethodID
	argsRaw := req.Args.Args

	var resp any
	var err error

	switch methodID {
	// 1. Container Engine & Settings
	case MethodGetContainerEngineInfo:
		resp, err = s.bridge.GetContainerEngineInfo()

	case MethodGetGeneralSettings:
		resp, err = s.bridge.GetGeneralSettings()

	case MethodGetTelemetryInfo:
		resp, err = s.bridge.GetTelemetryInfo()

	case MethodGetAllSettings:
		resp, err = s.bridge.GetAllSettings()

	case MethodGetSetting:
		var key string
		if err = parseArgs(argsRaw, &key); err == nil {
			resp, err = s.bridge.GetSetting(key)
		}

	case MethodSetSetting:
		var key, val string
		if err = parseArgs(argsRaw, &key, &val); err == nil {
			err = s.bridge.SetSetting(key, val)
		}

	case MethodGetSystemFonts:
		resp, err = s.bridge.GetSystemFonts()

	case MethodGetSystemStats:
		resp, err = s.bridge.GetSystemStats()

	case MethodInspectProjectDirectory:
		var dirPath string
		if err = parseArgs(argsRaw, &dirPath); err == nil {
			resp, err = s.bridge.InspectProjectDirectory(dirPath)
		}

	case MethodCreateProjectDirectory:
		var dirPath string
		if err = parseArgs(argsRaw, &dirPath); err == nil {
			resp, err = s.bridge.CreateProjectDirectory(dirPath)
		}

	case MethodPickProjectDirectory:
		resp, err = s.bridge.PickProjectDirectory()

	case MethodSetAutostart:
		var enabled bool
		if err = parseArgs(argsRaw, &enabled); err == nil {
			err = s.bridge.SetAutostart(enabled)
		}

	case MethodSetRunInBackground:
		var enabled bool
		if err = parseArgs(argsRaw, &enabled); err == nil {
			err = s.bridge.SetRunInBackground(enabled)
		}

	case MethodSetStartMinimized:
		var enabled bool
		if err = parseArgs(argsRaw, &enabled); err == nil {
			err = s.bridge.SetStartMinimized(enabled)
		}

	// 2. Terminal AI Agents
	case MethodListAgents:
		resp, err = s.bridge.ListAgents()

	case MethodCreateAgent:
		var agent domain.Agent
		if err = parseArgs(argsRaw, &agent); err == nil {
			resp, err = s.bridge.CreateAgent(agent)
		}

	case MethodStartAgent:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.StartAgent(id)
		}

	case MethodStopAgent:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.StopAgent(id)
		}

	case MethodDeleteAgent:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteAgent(id)
		}

	// 3. DevOps Services
	case MethodListServices:
		resp, err = s.bridge.ListServices()

	case MethodCreateService:
		var item domain.ServiceItem
		if err = parseArgs(argsRaw, &item); err == nil {
			resp, err = s.bridge.CreateService(item)
		}

	case MethodToggleService:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.ToggleService(id)
		}

	case MethodDeleteService:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteService(id)
		}

	// 4. Domains
	case MethodListDomains:
		resp, err = s.bridge.ListDomains()

	case MethodCreateDomain:
		var item domain.DomainItem
		if err = parseArgs(argsRaw, &item); err == nil {
			resp, err = s.bridge.CreateDomain(item)
		}

	case MethodDeleteDomain:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteDomain(id)
		}

	// 5. DSN Records
	case MethodListDSN:
		resp, err = s.bridge.ListDSN()

	case MethodCreateDSN:
		var rec domain.DSNRecord
		if err = parseArgs(argsRaw, &rec); err == nil {
			resp, err = s.bridge.CreateDSN(rec)
		}

	case MethodDeleteDSN:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteDSN(id)
		}

	// 6. Servers
	case MethodListServers:
		resp, err = s.bridge.ListServers()

	case MethodCreateServer:
		var srv domain.ServerItem
		if err = parseArgs(argsRaw, &srv); err == nil {
			resp, err = s.bridge.CreateServer(srv)
		}

	case MethodDeleteServer:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteServer(id)
		}

	case MethodPingServer:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			resp, err = s.bridge.PingServer(id)
		}

	// 7. Notifications & Alerts
	case MethodListNotifications:
		var limit float64
		var unreadOnly bool
		if err = parseArgs(argsRaw, &limit, &unreadOnly); err == nil {
			resp, err = s.bridge.ListNotifications(int(limit), unreadOnly)
		}

	case MethodGetUnreadNotificationCount:
		resp, err = s.bridge.GetUnreadNotificationCount()

	case MethodMarkNotificationAsRead:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.MarkNotificationAsRead(id)
		}

	case MethodMarkAllNotificationsAsRead:
		err = s.bridge.MarkAllNotificationsAsRead()

	case MethodDeleteNotification:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteNotification(id)
		}

	case MethodClearAllNotifications:
		err = s.bridge.ClearAllNotifications()

	case MethodSendTestNotification:
		var title, message, level, category string
		if err = parseArgs(argsRaw, &title, &message, &level, &category); err == nil {
			resp, err = s.bridge.SendTestNotification(title, message, level, category)
		}

	case MethodGetNotificationSettings:
		resp, err = s.bridge.GetNotificationSettings()

	case MethodUpdateNotificationSettings:
		var settings domain.NotificationSettings
		if err = parseArgs(argsRaw, &settings); err == nil {
			err = s.bridge.UpdateNotificationSettings(settings)
		}

	// 8. Managed Global Services (Docker / Podman Containers)
	case MethodListManagedServices:
		resp, err = s.bridge.ListManagedServices()

	case MethodStartManagedService:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			resp, err = s.bridge.StartManagedService(id)
		}

	case MethodStopManagedService:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			resp, err = s.bridge.StopManagedService(id)
		}

	case MethodRestartManagedService:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			resp, err = s.bridge.RestartManagedService(id)
		}

	case MethodResetManagedService:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			resp, err = s.bridge.ResetManagedService(id)
		}

	case MethodUpdateManagedServiceConfig:
		var cfg domain.ManagedServiceConfig
		if err = parseArgs(argsRaw, &cfg); err == nil {
			resp, err = s.bridge.UpdateManagedServiceConfig(cfg)
		}

	case MethodGetManagedServiceLogs:
		var id string
		var tail float64
		if err = parseArgs(argsRaw, &id, &tail); err == nil {
			resp, err = s.bridge.GetManagedServiceLogs(id, int(tail))
		}

	case MethodExecManagedServiceCommand:
		var id, command string
		if err = parseArgs(argsRaw, &id, &command); err == nil {
			resp, err = s.bridge.ExecManagedServiceCommand(id, command)
		}

	// 9. Sockudo Realtime Control Deck & Multi-App CRUD
	case MethodListSockudoApps:
		resp, err = s.bridge.ListSockudoApps()

	case MethodCreateSockudoApp:
		var app domain.SockudoApp
		if err = parseArgs(argsRaw, &app); err == nil {
			resp, err = s.bridge.CreateSockudoApp(app)
		}

	case MethodUpdateSockudoApp:
		var app domain.SockudoApp
		if err = parseArgs(argsRaw, &app); err == nil {
			resp, err = s.bridge.UpdateSockudoApp(app)
		}

	case MethodDeleteSockudoApp:
		var appID string
		if err = parseArgs(argsRaw, &appID); err == nil {
			err = s.bridge.DeleteSockudoApp(appID)
		}

	case MethodGetSockudoSnapshot:
		var appID string
		trimmedArgs := bytes.TrimSpace(argsRaw)
		if len(trimmedArgs) > 0 && !bytes.Equal(trimmedArgs, []byte("null")) && !bytes.Equal(trimmedArgs, []byte("[]")) {
			err = parseArgs(argsRaw, &appID)
		}
		if err == nil {
			resp, err = s.bridge.GetSockudoSnapshot(appID)
		}

	case MethodTriggerSockudoEvent:
		var req domain.SockudoTriggerRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.TriggerSockudoEvent(req)
		}

	case MethodTerminateSockudoUser:
		var appID, userID string
		if err = parseArgs(argsRaw, &appID, &userID); err == nil {
			err = s.bridge.TerminateSockudoUser(appID, userID)
		}

	// 10. Multi-Driver Database Client & Schema Studio
	case MethodListDatabaseConnections:
		resp, err = s.bridge.ListDatabaseConnections()

	case MethodSaveDatabaseConnection:
		var conn domain.DatabaseConnection
		if err = parseArgs(argsRaw, &conn); err == nil {
			resp, err = s.bridge.SaveDatabaseConnection(conn)
		}

	case MethodDeleteDatabaseConnection:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteDatabaseConnection(id)
		}

	case MethodTestDatabaseConnection:
		var conn domain.DatabaseConnection
		if err = parseArgs(argsRaw, &conn); err == nil {
			resp, err = s.bridge.TestDatabaseConnection(conn)
		}

	case MethodTestDatabaseSSHTunnel:
		var conn domain.DatabaseConnection
		if err = parseArgs(argsRaw, &conn); err == nil {
			resp, err = s.bridge.TestDatabaseSSHTunnel(conn)
		}

	case MethodTrustSSHHostKey:
		var host, publicKey string
		if err = parseArgs(argsRaw, &host, &publicKey); err == nil {
			err = s.bridge.TrustSSHHostKey(host, publicKey)
		}

	case MethodListDatabases:
		var connID string
		if err = parseArgs(argsRaw, &connID); err == nil {
			resp, err = s.bridge.ListDatabases(connID)
		}

	case MethodListTables:
		var connID, database string
		if err = parseArgs(argsRaw, &connID, &database); err == nil {
			resp, err = s.bridge.ListTables(connID, database)
		}

	case MethodGetTableSchema:
		var connID, database, schema, table string
		if err = parseArgs(argsRaw, &connID, &database, &schema, &table); err == nil {
			resp, err = s.bridge.GetTableSchema(connID, database, schema, table)
		}

	case MethodFetchTableRecords:
		var req domain.DatabaseRecordsRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.FetchTableRecords(req)
		}

	case MethodExecuteQuery:
		var req domain.DatabaseQueryRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.ExecuteQuery(req)
		}

	case MethodInsertTableRow:
		var req domain.DatabaseRowMutationRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.InsertTableRow(req)
		}

	case MethodUpdateTableRow:
		var req domain.DatabaseRowMutationRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.UpdateTableRow(req)
		}

	case MethodDeleteTableRow:
		var req domain.DatabaseRowMutationRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.DeleteTableRow(req)
		}

	case MethodExportDatabase:
		var req domain.DatabaseExportRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.ExportDatabase(req)
		}

	case MethodImportDatabase:
		var req domain.DatabaseImportRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.ImportDatabase(req)
		}

	case MethodGetUpdateSettings:
		resp, err = s.bridge.GetUpdateSettings()

	case MethodUpdateUpdateSettings:
		var cfg domain.UpdateSettings
		if err = parseArgs(argsRaw, &cfg); err == nil {
			resp, err = s.bridge.UpdateUpdateSettings(cfg)
		}

	case MethodGetUpdateStatus:
		resp, err = s.bridge.GetUpdateStatus()

	case MethodCheckForUpdates:
		resp, err = s.bridge.CheckForUpdates()

	case MethodApplyUpdate:
		resp, err = s.bridge.ApplyUpdate()

	case MethodPreviewImportServers:
		var req domain.ServerImportPreviewRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.PreviewImportServers(req)
		}

	case MethodImportServers:
		var req domain.ServerImportRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.ImportServers(req)
		}

	case MethodExportServers:
		var req domain.ServerExportRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.ExportServers(req)
		}

	case MethodRevealServerPassword:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			resp, err = s.bridge.RevealServerPassword(id)
		}

	case MethodOpenSSHTerminalSession:
		var req domain.SSHTerminalOpenRequest
		if err = parseArgs(argsRaw, &req); err == nil {
			resp, err = s.bridge.OpenSSHTerminalSession(req)
		}

	case MethodWriteSSHTerminalSession:
		var sessionID, dataBase64 string
		if err = parseArgs(argsRaw, &sessionID, &dataBase64); err == nil {
			err = s.bridge.WriteSSHTerminalSession(sessionID, dataBase64)
		}

	case MethodResizeSSHTerminalSession:
		var sessionID string
		var cols, rows float64
		if err = parseArgs(argsRaw, &sessionID, &cols, &rows); err == nil {
			err = s.bridge.ResizeSSHTerminalSession(sessionID, int(cols), int(rows))
		}

	case MethodPollSSHTerminalOutput:
		var sessionID string
		var afterSeq float64
		if err = parseArgs(argsRaw, &sessionID, &afterSeq); err == nil {
			resp, err = s.bridge.PollSSHTerminalOutput(sessionID, uint64(afterSeq))
		}

	case MethodCloseSSHTerminalSession:
		var sessionID string
		if err = parseArgs(argsRaw, &sessionID); err == nil {
			err = s.bridge.CloseSSHTerminalSession(sessionID)
		}

	case MethodListSSHTerminalSessions:
		resp, err = s.bridge.ListSSHTerminalSessions()

	case MethodGetVietQRServerStatus:
		resp, err = s.bridge.GetVietQRServerStatus()

	case MethodStartVietQRServer:
		resp, err = s.bridge.StartVietQRServer()

	case MethodStopVietQRServer:
		resp, err = s.bridge.StopVietQRServer()

	case MethodUpdateVietQRServerConfig:
		var cfg domain.VietQRServerConfig
		if err = parseArgs(argsRaw, &cfg); err == nil {
			resp, err = s.bridge.UpdateVietQRServerConfig(cfg)
		}

	case MethodListVietQRProjects:
		resp, err = s.bridge.ListVietQRProjects()

	case MethodCreateVietQRProject:
		var input domain.VietQRProjectInput
		if err = parseArgs(argsRaw, &input); err == nil {
			resp, err = s.bridge.CreateVietQRProject(input)
		}

	case MethodUpdateVietQRProject:
		var input domain.VietQRProjectInput
		if err = parseArgs(argsRaw, &input); err == nil {
			resp, err = s.bridge.UpdateVietQRProject(input)
		}

	case MethodDeleteVietQRProject:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			err = s.bridge.DeleteVietQRProject(id)
		}

	case MethodRotateVietQRProjectCredentials:
		var id string
		if err = parseArgs(argsRaw, &id); err == nil {
			resp, err = s.bridge.RotateVietQRProjectCredentials(id)
		}

	case MethodListVietQRTransactions:
		var filter domain.VietQRTransactionFilter
		if err = parseArgs(argsRaw, &filter); err == nil {
			resp, err = s.bridge.ListVietQRTransactions(filter)
		}

	case MethodCreateVietQRManualTransaction:
		var input domain.VietQRCreateTxInput
		if err = parseArgs(argsRaw, &input); err == nil {
			resp, err = s.bridge.CreateVietQRManualTransaction(input)
		}

	case MethodMarkVietQRTransactionPaid:
		var txID string
		var triggerCallback bool
		if err = parseArgs(argsRaw, &txID, &triggerCallback); err == nil {
			resp, err = s.bridge.MarkVietQRTransactionPaid(txID, triggerCallback)
		}

	case MethodRetryVietQRTransactionCallback:
		var txID string
		if err = parseArgs(argsRaw, &txID); err == nil {
			resp, err = s.bridge.RetryVietQRTransactionCallback(txID)
		}

	case MethodCancelVietQRTransaction:
		var txID string
		if err = parseArgs(argsRaw, &txID); err == nil {
			resp, err = s.bridge.CancelVietQRTransaction(txID)
		}

	case MethodDeleteVietQRTransaction:
		var txID string
		if err = parseArgs(argsRaw, &txID); err == nil {
			err = s.bridge.DeleteVietQRTransaction(txID)
		}

	case MethodListSupportedVietQRBanks:
		resp, err = s.bridge.ListSupportedVietQRBanks()

	default:
		http.Error(w, fmt.Sprintf("unsupported methodID %d", methodID), http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if resp == nil {
		_, _ = w.Write([]byte("null"))
		return
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("[DevBridgeServer] error encoding response: %v", err)
	}
}

func parseArgs(raw json.RawMessage, targets ...any) error {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	var rawItems []json.RawMessage
	if err := json.Unmarshal(raw, &rawItems); err != nil {
		return fmt.Errorf("args is not a JSON array: %w", err)
	}
	if len(rawItems) < len(targets) {
		return fmt.Errorf("expected at least %d args, got %d", len(targets), len(rawItems))
	}
	for i, target := range targets {
		if i < len(rawItems) {
			if err := json.Unmarshal(rawItems[i], target); err != nil {
				return fmt.Errorf("arg[%d] unmarshal error: %w", i, err)
			}
		}
	}
	return nil
}
