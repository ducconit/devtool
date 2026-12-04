import { ref, computed } from "vue";
import {
  DeleteDatabaseConnection,
  ExecManagedServiceCommand,
  GetManagedServiceLogs,
  GetSystemStats,
  GetVietQRServerStatus,
  ListDatabaseConnections,
  ListManagedServices,
  ResetManagedService,
  RestartManagedService,
  SaveDatabaseConnection,
  StartManagedService,
  StartVietQRServer,
  StopManagedService,
  StopVietQRServer,
  UpdateManagedServiceConfig,
} from "../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  DatabaseConnection,
  ManagedServiceConfig,
  ManagedServiceLogLine,
  ManagedServiceState,
  SystemStats,
  VietQRServerStatus,
} from "../../bindings/devtool/internal/domain/models";

export type WorkspaceToolTab = "workspace" | "services" | "dsn" | "vps" | "logs" | "settings" | "service-detail" | "database-studio";
export type ServiceDetailTab = "ui" | "config" | "inspect";
export type WorkspaceFilterMode = "all" | "running" | "pinned";
export type WorkspaceSortMode = "recent" | "name-asc" | "name-desc" | "services";

export type AuditLogCategory = "project" | "service" | "database" | "vps" | "system";
export type AuditLogSeverity = "info" | "success" | "warn" | "error";

export interface AuditLogEntry {
  id: string;
  timestamp: string;
  displayTime: string;
  category: AuditLogCategory;
  severity: AuditLogSeverity;
  action: string;
  target: string;
  summary: string;
  detail?: string;
  projectId?: string;
}

export interface ProjectWorkspace {
  id: string;
  code: string;
  name: string;
  path: string;
  hasGit?: boolean;
  branch: string;
  domain: string;
  useHttps: boolean;
  runtime: string;
  languages: string[];
  frameworks: string[];
  pinned: boolean;
  updatedAt: number;
  linkedDatabaseIds: string[];
  linkedServiceIds: string[];
  configSource?: string;
}

export const SIDEBAR_MIN_WIDTH = 200;
export const SIDEBAR_DEFAULT_WIDTH = 240;
export const SIDEBAR_MAX_WIDTH = 360;

export type GlobalServiceCategory = "database" | "storage" | "search" | "observability" | "realtime" | "payment";

export interface ServicePortMapping {
  id: string;
  label: string;
  hostIp: string;
  hostPort: number;
  containerPort: number;
  protocol: "tcp" | "udp";
}

export interface ServiceEnvVar {
  id: string;
  key: string;
  value: string;
  secret?: boolean;
}

export interface ServiceLogEntry {
  timestamp: string;
  level: "INFO" | "WARN" | "ERROR";
  message: string;
}

export interface ServiceConfigPatch {
  image: string;
  network: string;
  ports: ServicePortMapping[];
  envVars: ServiceEnvVar[];
  volumeHostPath: string;
  volumeContainerPath: string;
  memoryLimitMb: number;
  restartPolicy: "unless-stopped" | "always" | "no";
  autoStart: boolean;
}

export interface GlobalServiceItem {
  id: string;
  name: string;
  category: GlobalServiceCategory;
  version: string;
  endpoint: string;
  description: string;
  enabled: boolean;
  uptime: string;
  containerName: string;
  image: string;
  network: string;
  webUiUrl?: string;
  webUiPath?: string;
  proxyWebUiUrl?: string;
  webUiLabel?: string;
  companionUiLabel?: string;
  dsnTemplate?: string;
  cliCommand?: string;
  engine?: string;
  containerStatus?: string;
  ports: ServicePortMapping[];
  envVars: ServiceEnvVar[];
  volumeHostPath: string;
  volumeContainerPath: string;
  memoryLimitMb: number;
  restartPolicy: "unless-stopped" | "always" | "no";
  autoStart: boolean;
  logs: ServiceLogEntry[];
  shellHistory: string[];
}

export interface AddProjectInput {
  mode?: "quick" | "existing";
  name: string;
  code: string;
  domain: string;
  useHttps?: boolean;
  path: string;
  hasGit?: boolean;
  branch: string;
  runtime: string;
  languages?: string[];
  frameworks?: string[];
  linkedDatabaseIds?: string[];
  linkedServiceIds?: string[];
  configSource?: string;
}

const STORAGE_KEY = "devtool_workspaces_v2";
const SIDEBAR_OPEN_STORAGE_KEY = "devtool_sidebar_open_v1";
const SIDEBAR_WIDTH_STORAGE_KEY = "devtool_sidebar_width_v1";
const GLOBAL_SERVICES_STORAGE_KEY = "devtool_global_services_v1";
const DB_CONNECTIONS_STORAGE_KEY = "devtool_db_connections_v1";
const AUDIT_LOG_STORAGE_KEY = "devtool_audit_logs_v1";
const MAX_AUDIT_LOG_ENTRIES = 500;

function clampSidebarWidth(width: number): number {
  if (!Number.isFinite(width)) return SIDEBAR_DEFAULT_WIDTH;
  return Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, Math.round(width)));
}

function loadStoredSidebarWidth(): number {
  if (typeof window === "undefined") return SIDEBAR_DEFAULT_WIDTH;
  try {
    const raw = window.localStorage.getItem(SIDEBAR_WIDTH_STORAGE_KEY);
    if (raw !== null) {
      return clampSidebarWidth(Number(raw));
    }
  } catch {
    // Fallback to default width on restricted storage
  }
  return SIDEBAR_DEFAULT_WIDTH;
}

function createInitialGlobalServices(): GlobalServiceItem[] {
  return [
    {
      id: "global-postgres",
      name: "PostgreSQL",
      category: "database",
      version: "18",
      endpoint: ":5432",
      description: "Relational SQL database",
      enabled: true,
      uptime: "3h 18m",
      containerName: "devtool-postgres",
      image: "postgres:18-alpine",
      network: "devtool-net",
      companionUiLabel: "Adminer UI",
      dsnTemplate: "postgres://devtool:devtool_local@127.0.0.1:5432/devtool?sslmode=disable",
      cliCommand: "psql postgres://devtool:devtool_local@127.0.0.1:5432/devtool",
      ports: [
        { id: "pg-main", label: "SQL Port", hostIp: "127.0.0.1", hostPort: 5432, containerPort: 5432, protocol: "tcp" },
      ],
      envVars: [
        { id: "pg-e1", key: "POSTGRES_USER", value: "devtool" },
        { id: "pg-e2", key: "POSTGRES_PASSWORD", value: "devtool_local", secret: true },
        { id: "pg-e3", key: "POSTGRES_DB", value: "devtool" },
      ],
      volumeHostPath: "~/.devtool/volumes/postgres",
      volumeContainerPath: "/var/lib/postgresql",
      memoryLimitMb: 512,
      restartPolicy: "unless-stopped",
      autoStart: true,
      logs: [
        { timestamp: "19:40:01", level: "INFO", message: "PostgreSQL 18 starting on x86_64-pc-linux-musl" },
        { timestamp: "19:40:02", level: "INFO", message: "listening on IPv4 address \"0.0.0.0\", port 5432" },
        { timestamp: "19:40:03", level: "INFO", message: "database system is ready to accept connections" },
      ],
      shellHistory: [
        "$ psql --version",
        "psql (PostgreSQL) 18",
      ],
    },
    {
      id: "global-mysql",
      name: "MySQL",
      category: "database",
      version: "8.4",
      endpoint: ":3306",
      description: "Relational SQL database",
      enabled: true,
      uptime: "3h 18m",
      containerName: "devtool-mysql",
      image: "mysql:8.4",
      network: "devtool-net",
      companionUiLabel: "Adminer UI",
      dsnTemplate: "mysql://devtool:devtool_local@127.0.0.1:3306/devtool",
      cliCommand: "mysql -h 127.0.0.1 -P 3306 -u devtool -pdevtool_local devtool",
      ports: [
        { id: "my-main", label: "MySQL Port", hostIp: "127.0.0.1", hostPort: 3306, containerPort: 3306, protocol: "tcp" },
      ],
      envVars: [
        { id: "my-e1", key: "MYSQL_ROOT_PASSWORD", value: "root_local", secret: true },
        { id: "my-e2", key: "MYSQL_DATABASE", value: "devtool" },
        { id: "my-e3", key: "MYSQL_USER", value: "devtool" },
        { id: "my-e4", key: "MYSQL_PASSWORD", value: "devtool_local", secret: true },
      ],
      volumeHostPath: "~/.devtool/volumes/mysql",
      volumeContainerPath: "/var/lib/mysql",
      memoryLimitMb: 768,
      restartPolicy: "unless-stopped",
      autoStart: true,
      logs: [
        { timestamp: "19:40:04", level: "INFO", message: "[System] [MY-010931] mysqld: ready for connections. Port: 3306" },
        { timestamp: "19:40:05", level: "INFO", message: "[Server] X Plugin ready for connections. Bind-address: '::' port: 33060" },
      ],
      shellHistory: [
        "$ mysql --version",
        "mysql  Ver 8.4.3 for Linux on x86_64",
      ],
    },
    {
      id: "global-redis",
      name: "Redis",
      category: "database",
      version: "7.4",
      endpoint: ":6379",
      description: "In-memory cache & queue",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-redis",
      image: "redis:7.4-alpine",
      network: "devtool-net",
      dsnTemplate: "redis://:devtool_cache@127.0.0.1:6379/0",
      cliCommand: "redis-cli -h 127.0.0.1 -p 6379 -a devtool_cache",
      ports: [
        { id: "rd-main", label: "Redis Port", hostIp: "127.0.0.1", hostPort: 6379, containerPort: 6379, protocol: "tcp" },
      ],
      envVars: [
        { id: "rd-e1", key: "REDIS_PASSWORD", value: "devtool_cache", secret: true },
      ],
      volumeHostPath: "~/.devtool/volumes/redis",
      volumeContainerPath: "/data",
      memoryLimitMb: 256,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:15:10", level: "WARN", message: "Container devtool-redis stopped by user" },
      ],
      shellHistory: [
        "$ redis-cli ping",
        "PONG",
      ],
    },
    {
      id: "global-valkey",
      name: "Valkey",
      category: "database",
      version: "9",
      endpoint: ":6380",
      description: "High-performance in-memory key-value store",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-valkey",
      image: "valkey/valkey:9-alpine",
      network: "devtool-net",
      dsnTemplate: "redis://:devtool_valkey@127.0.0.1:6380/0",
      cliCommand: "valkey-cli -h 127.0.0.1 -p 6380 -a devtool_valkey",
      ports: [
        { id: "vk-main", label: "Valkey Port", hostIp: "127.0.0.1", hostPort: 6380, containerPort: 6379, protocol: "tcp" },
      ],
      envVars: [
        { id: "vk-e1", key: "VALKEY_PASSWORD", value: "devtool_valkey", secret: true },
      ],
      volumeHostPath: "~/.devtool/volumes/valkey",
      volumeContainerPath: "/data",
      memoryLimitMb: 256,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:16:00", level: "INFO", message: "Valkey 9 container ready (stopped)" },
      ],
      shellHistory: [
        "$ valkey-cli ping",
        "PONG",
      ],
    },
    {
      id: "global-rustfs",
      name: "RustFS",
      category: "storage",
      version: "1.0",
      endpoint: ":9000",
      description: "Local S3-compatible object storage",
      enabled: true,
      uptime: "42m",
      containerName: "devtool-rustfs",
      image: "rustfs/rustfs:latest",
      network: "devtool-net",
      webUiUrl: "http://127.0.0.1:9001/rustfs/console/",
      webUiPath: "/rustfs/console/",
      webUiLabel: "RustFS S3 Console",
      ports: [
        { id: "rfs-api", label: "S3 API", hostIp: "127.0.0.1", hostPort: 9000, containerPort: 9000, protocol: "tcp" },
        { id: "rfs-ui", label: "Web Console", hostIp: "127.0.0.1", hostPort: 9001, containerPort: 9001, protocol: "tcp" },
      ],
      envVars: [
        { id: "rfs-e1", key: "RUSTFS_ACCESS_KEY", value: "rustfsadmin" },
        { id: "rfs-e2", key: "RUSTFS_SECRET_KEY", value: "rustfssecret", secret: true },
      ],
      volumeHostPath: "~/.devtool/volumes/rustfs",
      volumeContainerPath: "/data",
      memoryLimitMb: 512,
      restartPolicy: "unless-stopped",
      autoStart: true,
      logs: [
        { timestamp: "19:19:04", level: "INFO", message: "rustfs-server: listening on 0.0.0.0:9000 (S3 API)" },
        { timestamp: "19:19:04", level: "INFO", message: "rustfs-console: web UI ready at http://127.0.0.1:9001" },
        { timestamp: "19:58:12", level: "INFO", message: "s3::list_buckets status=200 latency=1.4ms" },
      ],
      shellHistory: [
        "$ rustfs --version",
        "rustfs 1.0.0",
      ],
    },
    {
      id: "global-meilisearch",
      name: "Meilisearch",
      category: "search",
      version: "1.12",
      endpoint: ":7700",
      description: "Full-text local search engine",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-meilisearch",
      image: "getmeili/meilisearch:v1.12",
      network: "devtool-net",
      webUiUrl: "http://127.0.0.1:7700",
      webUiLabel: "Meilisearch Dashboard",
      ports: [
        { id: "meili-http", label: "HTTP / Web UI", hostIp: "127.0.0.1", hostPort: 7700, containerPort: 7700, protocol: "tcp" },
      ],
      envVars: [
        { id: "meili-e1", key: "MEILI_MASTER_KEY", value: "devtool_meili_master_key", secret: true },
        { id: "meili-e2", key: "MEILI_ENV", value: "development" },
      ],
      volumeHostPath: "~/.devtool/volumes/meilisearch",
      volumeContainerPath: "/meili_data",
      memoryLimitMb: 512,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:10:00", level: "INFO", message: "Meilisearch container ready (stopped)" },
      ],
      shellHistory: [
        "$ meilisearch --version",
        "meilisearch 1.12.0",
      ],
    },
    {
      id: "global-otel",
      name: "OTEL",
      category: "observability",
      version: "0.118",
      endpoint: ":4317",
      description: "OpenTelemetry Collector & Jaeger",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-otel",
      image: "jaegertracing/jaeger:latest",
      network: "devtool-net",
      webUiUrl: "http://127.0.0.1:16686",
      webUiLabel: "Jaeger / OTEL UI",
      ports: [
        { id: "otel-grpc", label: "OTLP gRPC", hostIp: "127.0.0.1", hostPort: 4317, containerPort: 4317, protocol: "tcp" },
        { id: "otel-http", label: "OTLP HTTP", hostIp: "127.0.0.1", hostPort: 4318, containerPort: 4318, protocol: "tcp" },
        { id: "otel-ui", label: "Jaeger UI", hostIp: "127.0.0.1", hostPort: 16686, containerPort: 16686, protocol: "tcp" },
      ],
      envVars: [
        { id: "otel-e1", key: "COLLECTOR_OTLP_ENABLED", value: "true" },
      ],
      volumeHostPath: "~/.devtool/volumes/otel",
      volumeContainerPath: "/badger",
      memoryLimitMb: 512,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:12:00", level: "INFO", message: "OTLP gRPC (:4317), HTTP (:4318), Jaeger UI (:16686) configured" },
      ],
      shellHistory: [
        "$ jaeger-all-in-one version",
        "Jaeger 2.3.0 (OTLP collector enabled)",
      ],
    },
    {
      id: "global-sockudo",
      name: "Sockudo",
      category: "realtime",
      version: "latest",
      endpoint: ":6001",
      description: "Pusher-compatible real-time WebSocket server",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-sockudo",
      image: "sockudo/sockudo:latest",
      network: "devtool-net",
      dsnTemplate: "ws://127.0.0.1:6001/app/app-key?protocol=7&client=js&version=8.4.0",
      cliCommand: "curl -i http://127.0.0.1:6001/up",
      ports: [
        { id: "sk-ws", label: "WebSocket / API", hostIp: "127.0.0.1", hostPort: 6001, containerPort: 6001, protocol: "tcp" },
        { id: "sk-metrics", label: "Metrics / Health", hostIp: "127.0.0.1", hostPort: 9601, containerPort: 9601, protocol: "tcp" },
      ],
      envVars: [
        { id: "sk-e1", key: "PORT", value: "6001" },
        { id: "sk-e2", key: "METRICS_PORT", value: "9601" },
        { id: "sk-e3", key: "SOCKUDO_DEFAULT_APP_ID", value: "app-id" },
        { id: "sk-e4", key: "SOCKUDO_DEFAULT_APP_KEY", value: "app-key" },
        { id: "sk-e5", key: "SOCKUDO_DEFAULT_APP_SECRET", value: "app-secret", secret: true },
      ],
      volumeHostPath: "~/.devtool/volumes/sockudo/config",
      volumeContainerPath: "/app/config",
      memoryLimitMb: 256,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:17:00", level: "INFO", message: "Sockudo WebSocket (:6001) & Metrics (:9601) configured" },
      ],
      shellHistory: [
        "$ curl -s http://127.0.0.1:6001/up",
        "OK",
      ],
    },
    {
      id: "global-grafana",
      name: "Grafana",
      category: "observability",
      version: "11.6",
      endpoint: ":3000",
      description: "Metrics, logs & traces dashboards",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-grafana",
      image: "grafana/grafana:latest",
      network: "devtool-net",
      webUiUrl: "http://127.0.0.1:3000",
      webUiLabel: "Grafana UI",
      ports: [
        { id: "grf-ui", label: "Grafana HTTP", hostIp: "127.0.0.1", hostPort: 3000, containerPort: 3000, protocol: "tcp" },
      ],
      envVars: [
        { id: "grf-e1", key: "GF_SECURITY_ADMIN_USER", value: "admin" },
        { id: "grf-e2", key: "GF_SECURITY_ADMIN_PASSWORD", value: "admin", secret: true },
        { id: "grf-e3", key: "GF_USERS_ALLOW_SIGN_UP", value: "false" },
        { id: "grf-e4", key: "GF_SECURITY_ALLOW_EMBEDDING", value: "true" },
        { id: "grf-e5", key: "GF_SECURITY_COOKIE_SAMESITE", value: "disabled" },
        { id: "grf-e6", key: "GF_PATHS_PROVISIONING", value: "/var/lib/grafana/provisioning" },
        { id: "grf-e7", key: "GF_INSTALL_PLUGINS", value: "victoriametrics-logs-datasource" },
      ],
      volumeHostPath: "~/.devtool/volumes/grafana",
      volumeContainerPath: "/var/lib/grafana",
      memoryLimitMb: 512,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:18:00", level: "INFO", message: "Grafana UI (:3000) configured" },
      ],
      shellHistory: [
        "$ curl -s http://127.0.0.1:3000/api/health",
        "{\"database\":\"ok\"}",
      ],
    },
    {
      id: "global-victoriametrics",
      name: "VictoriaMetrics",
      category: "observability",
      version: "1.113",
      endpoint: ":8428",
      description: "Fast time-series database & PromQL engine",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-victoriametrics",
      image: "victoriametrics/victoria-metrics:latest",
      network: "devtool-net",
      webUiUrl: "http://127.0.0.1:8428/vmui",
      webUiLabel: "VictoriaMetrics VMUI",
      ports: [
        { id: "vm-http", label: "HTTP / VMUI", hostIp: "127.0.0.1", hostPort: 8428, containerPort: 8428, protocol: "tcp" },
      ],
      envVars: [],
      volumeHostPath: "~/.devtool/volumes/victoriametrics",
      volumeContainerPath: "/victoria-metrics-data",
      memoryLimitMb: 512,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:18:10", level: "INFO", message: "VictoriaMetrics (:8428/vmui) configured" },
      ],
      shellHistory: [
        "$ curl -s http://127.0.0.1:8428/health",
        "OK",
      ],
    },
    {
      id: "global-victorialogs",
      name: "VictoriaLogs",
      category: "observability",
      version: "1.15",
      endpoint: ":9428",
      description: "High-performance LogsQL log storage & query engine",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-victorialogs",
      image: "victoriametrics/victoria-logs:latest",
      network: "devtool-net",
      webUiUrl: "http://127.0.0.1:9428/select/vmui/",
      webUiLabel: "VictoriaLogs VMUI",
      ports: [
        { id: "vl-http", label: "HTTP / LogsQL", hostIp: "127.0.0.1", hostPort: 9428, containerPort: 9428, protocol: "tcp" },
      ],
      envVars: [],
      volumeHostPath: "~/.devtool/volumes/victorialogs",
      volumeContainerPath: "/victoria-logs-data",
      memoryLimitMb: 512,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:18:20", level: "INFO", message: "VictoriaLogs (:9428/select/vmui/) configured" },
      ],
      shellHistory: [
        "$ curl -s http://127.0.0.1:9428/health",
        "OK",
      ],
    },
    {
      id: "global-vector",
      name: "Vector",
      category: "observability",
      version: "0.45",
      endpoint: ":8686",
      description: "High-speed observability data pipeline & log router",
      cliCommand: "curl -s http://127.0.0.1:8686/health",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-vector",
      image: "timberio/vector:latest-alpine",
      network: "devtool-net",
      ports: [
        { id: "vec-api", label: "Vector API", hostIp: "127.0.0.1", hostPort: 8686, containerPort: 8686, protocol: "tcp" },
      ],
      envVars: [],
      volumeHostPath: "~/.devtool/volumes/vector",
      volumeContainerPath: "/etc/vector",
      memoryLimitMb: 256,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:18:30", level: "INFO", message: "Vector API (:8686) & /etc/vector/vector.yaml configured" },
      ],
      shellHistory: [
        "$ curl -s http://127.0.0.1:8686/health",
        "{\"ok\":true}",
      ],
    },
    {
      id: "global-vmagent",
      name: "vmagent",
      category: "observability",
      version: "1.113",
      endpoint: ":8429",
      description: "Lightweight Prometheus-compatible metrics scraper & forwarder",
      enabled: false,
      uptime: "stopped",
      containerName: "devtool-vmagent",
      image: "victoriametrics/vmagent:latest",
      network: "devtool-net",
      webUiUrl: "http://127.0.0.1:8429/targets",
      webUiLabel: "vmagent Targets",
      ports: [
        { id: "vma-http", label: "HTTP / Targets", hostIp: "127.0.0.1", hostPort: 8429, containerPort: 8429, protocol: "tcp" },
      ],
      envVars: [
        { id: "vma-e1", key: "VMAGENT_REMOTE_WRITE_URL", value: "http://devtool-victoriametrics:8428/api/v1/write" },
      ],
      volumeHostPath: "~/.devtool/volumes/vmagent",
      volumeContainerPath: "/etc/vmagent",
      memoryLimitMb: 256,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "19:18:40", level: "INFO", message: "vmagent (:8429/targets) & /etc/vmagent/prometheus.yml configured" },
      ],
      shellHistory: [
        "$ curl -s http://127.0.0.1:8429/targets",
        "OK",
      ],
    },
    {
      id: "global-vietqr",
      name: "VietQR",
      category: "payment",
      version: "local",
      endpoint: ":18765",
      description: "Local VietQR Callback & QR payment emulator",
      enabled: false,
      uptime: "stopped",
      containerName: "vietqr-local-server",
      image: "native-go-http",
      network: "127.0.0.1",
      webUiUrl: "http://127.0.0.1:18765",
      webUiLabel: "VietQR Emulator",
      ports: [
        { id: "vq-http", label: "VietQR HTTP", hostIp: "127.0.0.1", hostPort: 18765, containerPort: 18765, protocol: "tcp" },
      ],
      envVars: [],
      volumeHostPath: "~/.devtool/devtool.db",
      volumeContainerPath: "sqlite",
      memoryLimitMb: 0,
      restartPolicy: "unless-stopped",
      autoStart: false,
      logs: [
        { timestamp: "08:00:00", level: "INFO", message: "VietQR Local Callback Emulator (:18765) configured" },
      ],
      shellHistory: [],
    },
  ];
}

function loadStoredGlobalServices(): GlobalServiceItem[] {
  const defaults = createInitialGlobalServices();
  if (typeof window === "undefined") return defaults;
  try {
    const raw = window.localStorage.getItem(GLOBAL_SERVICES_STORAGE_KEY);
    if (!raw) return defaults;
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed) && parsed.length > 0) {
      const parsedById = new Map<string, Partial<GlobalServiceItem>>();
      for (const item of parsed) {
        const partial = item as Partial<GlobalServiceItem>;
        if (partial.id) parsedById.set(partial.id, partial);
      }
      return defaults.map((fallback) => {
        const partial = parsedById.get(fallback.id);
        if (!partial) return fallback;
        let normalizedImage = partial.image ?? fallback.image;
        let normalizedVersion = partial.version ?? fallback.version;
        let normalizedVolumeHost = partial.volumeHostPath ?? fallback.volumeHostPath;
        let normalizedVolumeContainer = partial.volumeContainerPath ?? fallback.volumeContainerPath;
        if (partial.id === "global-otel" && partial.image === "jaegertracing/all-in-one:2.3") {
          normalizedImage = fallback.image;
        }
        if (partial.id === "global-postgres" && partial.image === "postgres:17.2-alpine") {
          normalizedImage = fallback.image;
          normalizedVersion = fallback.version;
        }
        if (
          partial.id === "global-postgres" &&
          normalizedImage.includes(":18") &&
          normalizedVolumeContainer === "/var/lib/postgresql/data"
        ) {
          normalizedVolumeContainer = "/var/lib/postgresql";
        }
        if (partial.id === "global-sockudo" && !normalizedVolumeHost && !normalizedVolumeContainer) {
          normalizedVolumeHost = fallback.volumeHostPath;
          normalizedVolumeContainer = fallback.volumeContainerPath;
        }
        return {
          ...fallback,
          ...partial,
          version: normalizedVersion,
          image: normalizedImage,
          volumeHostPath: normalizedVolumeHost,
          volumeContainerPath: normalizedVolumeContainer,
          ports: Array.isArray(partial.ports) && partial.ports.length > 0 ? partial.ports : fallback.ports,
          envVars: Array.isArray(partial.envVars) ? partial.envVars : fallback.envVars,
          logs: Array.isArray(partial.logs) && partial.logs.length > 0 ? partial.logs : fallback.logs,
          shellHistory:
            Array.isArray(partial.shellHistory) && partial.shellHistory.length > 0
              ? partial.shellHistory
              : fallback.shellHistory,
        };
      });
    }
  } catch {
    // Fallback to clean defaults on corrupt storage
  }
  return defaults;
}

function qualifyImageForEngine(image: string, engine: "docker" | "podman"): string {
  const trimmed = image.trim() || "alpine:latest";
  if (engine !== "podman") return trimmed;
  const slashIdx = trimmed.indexOf("/");
  if (slashIdx === -1) return `docker.io/library/${trimmed}`;
  const firstSeg = trimmed.slice(0, slashIdx);
  if (firstSeg === "localhost" || firstSeg.includes(".") || firstSeg.includes(":")) {
    return trimmed;
  }
  return `docker.io/${trimmed}`;
}

export function buildContainerRunCommand(svc: GlobalServiceItem, engine: "docker" | "podman"): string {
  const parts: string[] = [engine, "run", "-d", "--name", svc.containerName];
  if (svc.network.trim()) {
    parts.push("--network", svc.network.trim());
  }
  if (svc.restartPolicy !== "no") {
    parts.push("--restart", svc.restartPolicy);
  }
  if (svc.memoryLimitMb > 0) {
    parts.push("-m", `${svc.memoryLimitMb}m`);
  }
  for (const p of svc.ports) {
    const proto = p.protocol === "udp" ? "/udp" : "";
    const hostIp = p.hostIp.trim() || "127.0.0.1";
    parts.push("-p", `${hostIp}:${p.hostPort}:${p.containerPort}${proto}`);
  }
  for (const env of svc.envVars) {
    if (!env.key.trim()) continue;
    const displayVal = env.secret ? "••••••••" : env.value;
    parts.push("-e", `${env.key.trim()}=${displayVal}`);
  }
  if (svc.volumeHostPath.trim() && svc.volumeContainerPath.trim()) {
    const hostVol = svc.volumeHostPath.trim();
    const namedVol = !hostVol.startsWith("~") && !hostVol.startsWith(".") && !/[\\/]/.test(hostVol);
    const suffix = engine === "podman" && !namedVol ? ":U" : "";
    parts.push("-v", `${hostVol}:${svc.volumeContainerPath.trim()}${suffix}`);
  }
  parts.push(qualifyImageForEngine(svc.image, engine));
  return parts.join(" ");
}

function loadStoredSidebarOpen(): boolean {
  if (typeof window === "undefined") return true;
  try {
    const raw = window.localStorage.getItem(SIDEBAR_OPEN_STORAGE_KEY);
    if (raw === "false") return false;
    if (raw === "true") return true;
  } catch {
    // Fallback to open on restricted storage
  }
  return true;
}

function nowStamp(): string {
  return new Date().toTimeString().slice(0, 8);
}

function loadStoredProjects(): ProjectWorkspace[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed)) {
      const baseNow = Date.now();
      return parsed.map((p, idx) => {
        const rec = p as Partial<ProjectWorkspace>;
        const domain = typeof rec.domain === "string" ? rec.domain : "";
        return {
          id: typeof rec.id === "string" ? rec.id : `proj-${idx}`,
          code: typeof rec.code === "string" ? rec.code : "PR",
          name: typeof rec.name === "string" ? rec.name : "project",
          path: typeof rec.path === "string" ? rec.path : "",
          hasGit: Boolean(rec.hasGit),
          branch: rec.hasGit && typeof rec.branch === "string" ? rec.branch : "",
          domain,
          useHttps: typeof rec.useHttps === "boolean" ? rec.useHttps : /^https:\/\//i.test(domain),
          runtime: typeof rec.runtime === "string" ? rec.runtime : "",
          languages: Array.isArray(rec.languages) ? rec.languages.filter((l): l is string => typeof l === "string") : [],
          frameworks: Array.isArray(rec.frameworks) ? rec.frameworks.filter((f): f is string => typeof f === "string") : [],
          pinned: Boolean(rec.pinned),
          updatedAt: typeof rec.updatedAt === "number" ? rec.updatedAt : baseNow - (idx + 1) * 60_000,
          linkedDatabaseIds: Array.isArray(rec.linkedDatabaseIds) ? rec.linkedDatabaseIds.filter((id): id is string => typeof id === "string") : [],
          linkedServiceIds: Array.isArray(rec.linkedServiceIds) ? rec.linkedServiceIds.filter((id): id is string => typeof id === "string") : [],
          configSource: typeof rec.configSource === "string" ? rec.configSource : undefined,
        };
      });
    }
  } catch {
    // Fallback to clean empty list on corrupt storage
  }
  return [];
}

function loadStoredDatabaseConnections(): DatabaseConnection[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = window.localStorage.getItem(DB_CONNECTIONS_STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed)) return parsed as DatabaseConnection[];
  } catch {
    // ignore corrupt storage
  }
  return [];
}

function loadStoredAuditLogs(): AuditLogEntry[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = window.localStorage.getItem(AUDIT_LOG_STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed)) {
      return parsed
        .filter((item): item is AuditLogEntry => Boolean(item && typeof item === "object" && typeof item.action === "string"))
        .slice(0, MAX_AUDIT_LOG_ENTRIES);
    }
  } catch {
    // ignore corrupt storage
  }
  return [];
}

const projects = ref<ProjectWorkspace[]>(loadStoredProjects());
const activeProjectId = ref<string>(projects.value[0]?.id ?? "");
const activeToolTab = ref<WorkspaceToolTab>("workspace");
const databaseConnections = ref<DatabaseConnection[]>(loadStoredDatabaseConnections());
const activeDatabaseId = ref<string>(databaseConnections.value[0]?.id ?? "");
const backendDatabasesReady = ref(false);
const auditLogs = ref<AuditLogEntry[]>(loadStoredAuditLogs());
const sidebarOpen = ref<boolean>(loadStoredSidebarOpen());
const sidebarWidth = ref<number>(loadStoredSidebarWidth());
const globalServices = ref<GlobalServiceItem[]>(loadStoredGlobalServices());
const activeGlobalServiceId = ref<string>(globalServices.value[0]?.id ?? "global-postgres");
const activeServiceDetailTab = ref<ServiceDetailTab>("ui");
const systemStats = ref<SystemStats | null>(null);
const backendManagedServicesReady = ref<boolean>(false);
const serviceActionLoading = ref<Record<string, boolean>>({});

function extractErrorMessage(err: unknown): string {
  if (err instanceof Error && err.message) return err.message;
  if (typeof err === "string" && err.trim()) return err;
  return "Container operation failed";
}

function setServiceLoading(serviceId: string, loading: boolean) {
  serviceActionLoading.value = {
    ...serviceActionLoading.value,
    [serviceId]: loading,
  };
}

function persistAuditLogs() {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(AUDIT_LOG_STORAGE_KEY, JSON.stringify(auditLogs.value));
  } catch {
    // ignore storage quota errors
  }
}

function formatAuditDisplayTime(date: Date): string {
  return date.toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
  });
}

function recordAuditLog(
  input: Omit<AuditLogEntry, "id" | "timestamp" | "displayTime"> & {
    id?: string;
    timestamp?: string;
    displayTime?: string;
  },
): AuditLogEntry {
  if (input.id && auditLogs.value.some((e) => e.id === input.id)) {
    return auditLogs.value.find((e) => e.id === input.id)!;
  }
  const parsedDate = input.timestamp ? new Date(input.timestamp) : new Date();
  const validDate = Number.isNaN(parsedDate.getTime()) ? new Date() : parsedDate;
  const entry: AuditLogEntry = {
    id: input.id || `audit-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 7)}`,
    timestamp: input.timestamp || validDate.toISOString(),
    displayTime: input.displayTime || formatAuditDisplayTime(validDate),
    category: input.category,
    severity: input.severity,
    action: input.action,
    target: input.target,
    summary: input.summary,
    detail: input.detail,
    projectId: input.projectId,
  };
  auditLogs.value = [entry, ...auditLogs.value].slice(0, MAX_AUDIT_LOG_ENTRIES);
  persistAuditLogs();
  return entry;
}

function clearAuditLogs() {
  auditLogs.value = [];
  persistAuditLogs();
}

function mapCategory(raw: string): GlobalServiceCategory {
  if (raw === "database" || raw === "storage" || raw === "search" || raw === "observability" || raw === "realtime" || raw === "payment") {
    return raw;
  }
  return "database";
}

function mapRestartPolicy(raw: string): "unless-stopped" | "always" | "no" {
  if (raw === "always" || raw === "no") return raw;
  return "unless-stopped";
}

function applyManagedServiceState(state: ManagedServiceState): GlobalServiceItem {
  const cfg = state.config;
  const existing = globalServices.value.find((s) => s.id === cfg.id);
  const mappedPorts: ServicePortMapping[] = (cfg.ports ?? []).map((p) => ({
    id: p.id,
    label: p.label,
    hostIp: p.host_ip || "127.0.0.1",
    hostPort: p.host_port,
    containerPort: p.container_port,
    protocol: p.protocol === "udp" ? "udp" : "tcp",
  }));
  const mappedEnvs: ServiceEnvVar[] = (cfg.env_vars ?? []).map((e) => ({
    id: e.id,
    key: e.key,
    value: e.value,
    secret: Boolean(e.secret),
  }));

  const next: GlobalServiceItem = {
    id: cfg.id,
    name: cfg.name,
    category: mapCategory(cfg.category),
    version: cfg.version,
    endpoint: state.endpoint || (mappedPorts[0] ? `:${mappedPorts[0].hostPort}` : ""),
    description: cfg.description,
    enabled: Boolean(state.running),
    uptime: state.uptime || (state.running ? "running" : "stopped"),
    containerName: cfg.container_name,
    image: cfg.image,
    network: cfg.network,
    webUiUrl: state.web_ui_url || undefined,
    webUiPath: cfg.web_ui_path || undefined,
    proxyWebUiUrl: state.proxy_web_ui_url || undefined,
    webUiLabel: cfg.web_ui_label || undefined,
    companionUiLabel: cfg.companion_ui_label || undefined,
    dsnTemplate: cfg.dsn_template || undefined,
    cliCommand: cfg.cli_command || undefined,
    engine: state.engine || undefined,
    containerStatus: state.status || undefined,
    ports: mappedPorts,
    envVars: mappedEnvs,
    volumeHostPath: cfg.volume_host_path,
    volumeContainerPath: cfg.volume_container_path,
    memoryLimitMb: cfg.memory_limit_mb,
    restartPolicy: mapRestartPolicy(cfg.restart_policy),
    autoStart: Boolean(cfg.auto_start),
    logs: existing?.logs ?? [],
    shellHistory: existing?.shellHistory ?? [],
  };

  if (existing) {
    Object.assign(existing, next);
    persistGlobalServices();
    return existing;
  }

  globalServices.value.push(next);
  persistGlobalServices();
  return next;
}

function toManagedServiceConfigPayload(
  svc: GlobalServiceItem,
  patch?: ServiceConfigPatch,
): ManagedServiceConfig {
  const ports = (patch ? patch.ports : svc.ports).map((p) => ({
    id: p.id,
    label: p.label,
    host_ip: p.hostIp.trim() || "127.0.0.1",
    host_port: Number(p.hostPort),
    container_port: Number(p.containerPort),
    protocol: p.protocol === "udp" ? "udp" : "tcp",
  }));
  const envs = (patch ? patch.envVars : svc.envVars)
    .filter((e) => e.key.trim() !== "")
    .map((e) => ({
      id: e.id,
      key: e.key.trim(),
      value: e.value,
      secret: Boolean(e.secret),
    }));

  return {
    id: svc.id,
    name: svc.name,
    category: svc.category,
    version: svc.version,
    description: svc.description,
    container_name: svc.containerName,
    image: (patch ? patch.image : svc.image).trim() || svc.image,
    network: (patch ? patch.network : svc.network).trim(),
    has_web_ui: Boolean(svc.webUiUrl),
    web_ui_path: svc.webUiPath,
    web_ui_label: svc.webUiLabel,
    companion_ui_label: svc.companionUiLabel,
    dsn_template: svc.dsnTemplate,
    cli_command: svc.cliCommand,
    ports,
    env_vars: envs,
    volume_host_path: (patch ? patch.volumeHostPath : svc.volumeHostPath).trim(),
    volume_container_path: (patch ? patch.volumeContainerPath : svc.volumeContainerPath).trim(),
    memory_limit_mb: Number(patch ? patch.memoryLimitMb : svc.memoryLimitMb) || 0,
    restart_policy: patch ? patch.restartPolicy : svc.restartPolicy,
    auto_start: patch ? patch.autoStart : svc.autoStart,
  };
}

function persistSidebarOpen() {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(SIDEBAR_OPEN_STORAGE_KEY, String(sidebarOpen.value));
  } catch {
    // Ignore storage quota issues
  }
}

function persistSidebarWidth() {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(SIDEBAR_WIDTH_STORAGE_KEY, String(sidebarWidth.value));
  } catch {
    // Ignore storage quota issues
  }
}

function persistGlobalServices() {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(GLOBAL_SERVICES_STORAGE_KEY, JSON.stringify(globalServices.value));
  } catch {
    // Ignore storage quota issues
  }
}

function persistProjects() {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(projects.value));
  } catch {
    // Ignore storage quota issues in restricted environments
  }
}

export function useWorkspaceStore() {
  const activeProject = computed<ProjectWorkspace | null>(() => {
    return projects.value.find((p) => p.id === activeProjectId.value) ?? projects.value[0] ?? null;
  });

  const activeGlobalService = computed<GlobalServiceItem>(() => {
    return globalServices.value.find((s) => s.id === activeGlobalServiceId.value) ?? globalServices.value[0];
  });

  function selectProject(projectId: string) {
    if (projects.value.some((p) => p.id === projectId)) {
      activeProjectId.value = projectId;
      activeToolTab.value = "workspace";
    }
  }

  function setToolTab(tab: WorkspaceToolTab) {
    activeToolTab.value = tab;
  }

  function setSidebarOpen(open: boolean) {
    sidebarOpen.value = open;
    persistSidebarOpen();
  }

  function toggleSidebar() {
    setSidebarOpen(!sidebarOpen.value);
  }

  function setSidebarWidth(width: number) {
    sidebarWidth.value = clampSidebarWidth(width);
    persistSidebarWidth();
  }

  function resetSidebarWidth() {
    setSidebarWidth(SIDEBAR_DEFAULT_WIDTH);
  }

  function openGlobalService(serviceId: string, tab: ServiceDetailTab = "ui") {
    if (globalServices.value.some((s) => s.id === serviceId)) {
      activeGlobalServiceId.value = serviceId;
      activeServiceDetailTab.value = tab;
      activeToolTab.value = "service-detail";
    }
  }

  function setServiceDetailTab(tab: ServiceDetailTab) {
    activeServiceDetailTab.value = tab;
  }

  async function refreshGlobalServiceLogs(serviceId: string, tail = 120): Promise<ServiceLogEntry[] | undefined> {
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return undefined;
    if (!backendManagedServicesReady.value) return svc.logs;

    try {
      const lines = await GetManagedServiceLogs(serviceId, tail);
      if (Array.isArray(lines)) {
        svc.logs = lines.map((l: ManagedServiceLogLine) => ({
          timestamp: l.timestamp,
          level: l.level === "ERROR" || l.level === "WARN" ? l.level : "INFO",
          message: l.message,
        }));
        persistGlobalServices();
      }
      return svc.logs;
    } catch {
      return svc.logs;
    }
  }

  let backendVietQRReady = false;

  function syncVietQRServiceStatus(st: VietQRServerStatus): GlobalServiceItem | undefined {
    backendVietQRReady = true;
    const svc = globalServices.value.find((s) => s.id === "global-vietqr");
    if (!svc) return undefined;
    svc.enabled = Boolean(st.running);
    svc.uptime = st.running ? "running" : "stopped";
    svc.endpoint = `:${st.port || 18765}`;
    svc.webUiUrl = st.base_url || `http://127.0.0.1:${st.port || 18765}`;
    svc.autoStart = Boolean(st.auto_start);
    svc.ports = [
      {
        id: "vq-http",
        label: "VietQR HTTP",
        hostIp: st.bind_host || "127.0.0.1",
        hostPort: st.port || 18765,
        containerPort: st.port || 18765,
        protocol: "tcp",
      },
    ];
    persistGlobalServices();
    return svc;
  }

  async function toggleGlobalService(serviceId: string): Promise<GlobalServiceItem | undefined> {
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return undefined;

    if (serviceId === "global-vietqr" && (backendVietQRReady || backendManagedServicesReady.value)) {
      const targetWasEnabled = svc.enabled;
      setServiceLoading(serviceId, true);
      try {
        const st = targetWasEnabled ? await StopVietQRServer() : await StartVietQRServer();
        if (st) {
          const updated = syncVietQRServiceStatus(st) ?? svc;
          recordAuditLog({
            category: "service",
            severity: updated.enabled ? "success" : "info",
            action: updated.enabled ? "vietqr.server_start" : "vietqr.server_stop",
            target: updated.name,
            summary: `${updated.enabled ? "Started" : "Stopped"} local VietQR server`,
            detail: st.base_url,
          });
          return updated;
        }
        return svc;
      } catch (err) {
        const msg = extractErrorMessage(err);
        throw new Error(msg);
      } finally {
        setServiceLoading(serviceId, false);
      }
    }

    if (backendManagedServicesReady.value) {
      const targetWasEnabled = svc.enabled;
      setServiceLoading(serviceId, true);
      try {
        const state = targetWasEnabled
          ? await StopManagedService(serviceId)
          : await StartManagedService(serviceId);
        if (state) {
          const updated = applyManagedServiceState(state);
          await refreshGlobalServiceLogs(serviceId);
          recordAuditLog({
            category: "service",
            severity: updated.enabled ? "success" : "info",
            action: updated.enabled ? "service.start" : "service.stop",
            target: updated.name,
            summary: `${updated.enabled ? "Started" : "Stopped"} container ${updated.containerName}`,
            detail: `${updated.image} (${updated.endpoint})`,
          });
          return updated;
        }
        return svc;
      } catch (err) {
        const msg = extractErrorMessage(err);
        recordAuditLog({
          category: "service",
          severity: "error",
          action: targetWasEnabled ? "service.stop" : "service.start",
          target: svc.name,
          summary: `Failed to ${targetWasEnabled ? "stop" : "start"} ${svc.containerName}`,
          detail: msg,
        });
        throw new Error(msg);
      } finally {
        setServiceLoading(serviceId, false);
      }
    }

    svc.enabled = !svc.enabled;
    svc.uptime = svc.enabled ? "just now" : "stopped";
    svc.logs.push({
      timestamp: nowStamp(),
      level: svc.enabled ? "INFO" : "WARN",
      message: svc.enabled
        ? `Container ${svc.containerName} started (${svc.image}, ${svc.endpoint})`
        : `Container ${svc.containerName} stopped`,
    });
    persistGlobalServices();
    recordAuditLog({
      category: "service",
      severity: svc.enabled ? "success" : "info",
      action: svc.enabled ? "service.start" : "service.stop",
      target: svc.name,
      summary: `${svc.enabled ? "Started" : "Stopped"} ${svc.containerName}`,
      detail: svc.endpoint,
    });
    return svc;
  }

  async function restartGlobalService(serviceId: string): Promise<GlobalServiceItem | undefined> {
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return undefined;

    if (backendManagedServicesReady.value) {
      setServiceLoading(serviceId, true);
      try {
        const state = await RestartManagedService(serviceId);
        if (state) {
          const updated = applyManagedServiceState(state);
          await refreshGlobalServiceLogs(serviceId);
          recordAuditLog({
            category: "service",
            severity: "success",
            action: "service.restart",
            target: updated.name,
            summary: `Restarted container ${updated.containerName}`,
            detail: updated.endpoint,
          });
          return updated;
        }
        return svc;
      } catch (err) {
        const msg = extractErrorMessage(err);
        recordAuditLog({
          category: "service",
          severity: "error",
          action: "service.restart",
          target: svc.name,
          summary: `Failed to restart ${svc.containerName}`,
          detail: msg,
        });
        throw new Error(msg);
      } finally {
        setServiceLoading(serviceId, false);
      }
    }

    svc.enabled = true;
    svc.uptime = "just now";
    svc.logs.push({
      timestamp: nowStamp(),
      level: "INFO",
      message: `Container ${svc.containerName} restarted cleanly (${svc.endpoint})`,
    });
    persistGlobalServices();
    recordAuditLog({
      category: "service",
      severity: "success",
      action: "service.restart",
      target: svc.name,
      summary: `Restarted ${svc.containerName}`,
      detail: svc.endpoint,
    });
    return svc;
  }

  async function resetGlobalService(serviceId: string): Promise<GlobalServiceItem | undefined> {
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return undefined;

    if (backendManagedServicesReady.value) {
      setServiceLoading(serviceId, true);
      try {
        const state = await ResetManagedService(serviceId);
        if (state) {
          const updated = applyManagedServiceState(state);
          await refreshGlobalServiceLogs(serviceId);
          recordAuditLog({
            category: "service",
            severity: "warn",
            action: "service.reset",
            target: updated.name,
            summary: `Reset container & wiped volume for ${updated.containerName}`,
            detail: updated.volumeHostPath || updated.endpoint,
          });
          return updated;
        }
        return svc;
      } catch (err) {
        const msg = extractErrorMessage(err);
        recordAuditLog({
          category: "service",
          severity: "error",
          action: "service.reset",
          target: svc.name,
          summary: `Failed to reset ${svc.containerName}`,
          detail: msg,
        });
        throw new Error(msg);
      } finally {
        setServiceLoading(serviceId, false);
      }
    }

    svc.enabled = true;
    svc.uptime = "just now";
    svc.logs = [
      {
        timestamp: nowStamp(),
        level: "INFO",
        message: "Container & volume reset cleanly (fresh start)",
      },
    ];
    persistGlobalServices();
    recordAuditLog({
      category: "service",
      severity: "warn",
      action: "service.reset",
      target: svc.name,
      summary: `Reset container & wiped volume for ${svc.containerName}`,
      detail: svc.volumeHostPath || svc.endpoint,
    });
    return svc;
  }

  async function updateGlobalServiceConfig(
    serviceId: string,
    patch: ServiceConfigPatch,
  ): Promise<GlobalServiceItem | undefined> {
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return undefined;

    if (backendManagedServicesReady.value) {
      setServiceLoading(serviceId, true);
      try {
        const payload = toManagedServiceConfigPayload(svc, patch);
        const state = await UpdateManagedServiceConfig(payload);
        if (state) {
          const updated = applyManagedServiceState(state);
          await refreshGlobalServiceLogs(serviceId);
          recordAuditLog({
            category: "service",
            severity: "info",
            action: "service.config_update",
            target: updated.name,
            summary: `Updated config for ${updated.containerName}`,
            detail: `${updated.image} • ${updated.endpoint}`,
          });
          return updated;
        }
        return svc;
      } catch (err) {
        const msg = extractErrorMessage(err);
        recordAuditLog({
          category: "service",
          severity: "error",
          action: "service.config_update",
          target: svc.name,
          summary: `Failed to update config for ${svc.containerName}`,
          detail: msg,
        });
        throw new Error(msg);
      } finally {
        setServiceLoading(serviceId, false);
      }
    }

    svc.image = patch.image.trim() || svc.image;
    svc.network = patch.network.trim() || svc.network;
    svc.ports = patch.ports.map((p) => ({ ...p }));
    svc.envVars = patch.envVars.filter((e) => e.key.trim() !== "").map((e) => ({ ...e }));
    svc.volumeHostPath = patch.volumeHostPath.trim();
    svc.volumeContainerPath = patch.volumeContainerPath.trim();
    svc.memoryLimitMb = patch.memoryLimitMb;
    svc.restartPolicy = patch.restartPolicy;
    svc.autoStart = patch.autoStart;

    if (svc.ports.length > 0) {
      svc.endpoint = `:${svc.ports[0].hostPort}`;
      if (svc.webUiUrl) {
        const uiPort =
          svc.ports.find((p) => /ui|console|dashboard/i.test(p.label)) ?? svc.ports[0];
        const host = uiPort.hostIp === "0.0.0.0" || !uiPort.hostIp ? "127.0.0.1" : uiPort.hostIp;
        svc.webUiUrl = `http://${host}:${uiPort.hostPort}${svc.webUiPath || ""}`;
      }
    }

    svc.enabled = true;
    svc.uptime = "just now";
    svc.logs.push({
      timestamp: nowStamp(),
      level: "INFO",
      message: `Recreated ${svc.containerName} (${svc.image}, ${svc.endpoint}, ${svc.envVars.length} env vars)`,
    });
    persistGlobalServices();
    recordAuditLog({
      category: "service",
      severity: "info",
      action: "service.config_update",
      target: svc.name,
      summary: `Updated config for ${svc.containerName}`,
      detail: `${svc.image} • ${svc.endpoint}`,
    });
    return svc;
  }

  function clearGlobalServiceLogs(serviceId: string) {
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return;
    svc.logs = [];
    persistGlobalServices();
  }

  async function runGlobalServiceShellCommand(serviceId: string, command: string) {
    const trimmed = command.trim();
    if (!trimmed) return;
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return;

    if (trimmed === "clear") {
      svc.shellHistory = [];
      persistGlobalServices();
      return;
    }

    svc.shellHistory.push(`$ ${trimmed}`);

    if (backendManagedServicesReady.value) {
      try {
        const res = await ExecManagedServiceCommand(serviceId, trimmed);
        if (res.stdout) {
          for (const line of res.stdout.split(/\r?\n/)) {
            if (line !== "") svc.shellHistory.push(line);
          }
        }
        if (res.stderr) {
          for (const line of res.stderr.split(/\r?\n/)) {
            if (line !== "") svc.shellHistory.push(`[stderr] ${line}`);
          }
        }
        if (!res.stdout && !res.stderr) {
          svc.shellHistory.push(`(exit ${res.exit_code} in ${res.duration_ms}ms)`);
        } else if (res.exit_code !== 0) {
          svc.shellHistory.push(`[exit ${res.exit_code}]`);
        }
      } catch (err) {
        svc.shellHistory.push(`[error] ${extractErrorMessage(err)}`);
      }
      persistGlobalServices();
      recordAuditLog({
        category: "service",
        severity: "info",
        action: "service.exec",
        target: svc.name,
        summary: `Executed command inside ${svc.containerName}`,
        detail: `$ ${trimmed}`,
      });
      return;
    }

    if (trimmed === "status") {
      svc.shellHistory.push(
        `container=${svc.containerName} status=${svc.enabled ? "running" : "stopped"} image=${svc.image} endpoint=${svc.endpoint}`,
      );
    } else if (trimmed === "ports") {
      for (const p of svc.ports) {
        svc.shellHistory.push(`${p.label}: ${p.hostIp}:${p.hostPort} -> ${p.containerPort}/${p.protocol}`);
      }
    } else if (trimmed === "env") {
      for (const e of svc.envVars) {
        svc.shellHistory.push(`${e.key}=${e.secret ? "••••••••" : e.value}`);
      }
    } else if (trimmed === "help") {
      svc.shellHistory.push("Commands: status | ports | env | clear | help");
    } else {
      svc.shellHistory.push(`[${svc.containerName}] executed: ${trimmed}`);
    }
    persistGlobalServices();
    recordAuditLog({
      category: "service",
      severity: "info",
      action: "service.exec",
      target: svc.name,
      summary: `Executed command in ${svc.containerName}`,
      detail: `$ ${trimmed}`,
    });
  }

  function togglePinProject(projectId: string) {
    const proj = projects.value.find((p) => p.id === projectId);
    if (!proj) return;
    proj.pinned = !proj.pinned;
    persistProjects();
  }

  function addProject(input: AddProjectInput): ProjectWorkspace {
    const slug = input.name
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9-]+/g, "-")
      .replace(/^-|-$/g, "") || `proj-${Date.now()}`;
    const uniqueId = projects.value.some((p) => p.id === slug) ? `${slug}-${Date.now().toString().slice(-4)}` : slug;
    const cleanCode = (input.code || input.name.slice(0, 2)).trim().toUpperCase().slice(0, 3) || "PR";

    const useHttps = Boolean(input.useHttps);
    const scheme = useHttps ? "https://" : "http://";
    const strippedDomain = input.domain.trim().replace(/^https?:\/\//i, "");
    const domain = `${scheme}${strippedDomain || `${uniqueId}.test`}`;

    const hasGit = Boolean(input.hasGit);
    const branch = hasGit ? input.branch.trim() : "";
    const runtime = input.runtime.trim();
    const languages = Array.from(new Set((input.languages ?? []).map((l) => l.trim()).filter(Boolean)));
    const frameworks = Array.from(new Set((input.frameworks ?? []).map((f) => f.trim()).filter(Boolean)));
    const path = input.path.trim() || `~/workspace/${uniqueId}`;

    const linkedDatabaseIds = Array.from(new Set((input.linkedDatabaseIds ?? []).filter(Boolean)));
    const linkedServiceIds = Array.from(new Set((input.linkedServiceIds ?? []).filter(Boolean)));

    const newProject: ProjectWorkspace = {
      id: uniqueId,
      code: cleanCode,
      name: input.name.trim(),
      path,
      hasGit,
      branch,
      domain,
      useHttps,
      runtime,
      languages,
      frameworks,
      pinned: false,
      updatedAt: Date.now(),
      linkedDatabaseIds,
      linkedServiceIds,
      configSource: input.configSource,
    };

    projects.value.push(newProject);
    activeProjectId.value = newProject.id;
    activeToolTab.value = "workspace";
    persistProjects();
    recordAuditLog({
      category: "project",
      severity: "success",
      action: "project.create",
      target: newProject.name,
      summary: `Created project workspace (${newProject.path})`,
      detail: newProject.domain,
      projectId: newProject.id,
    });
    return newProject;
  }

  function updateProject(
    projectId: string,
    patch: Partial<Omit<ProjectWorkspace, "id">>,
  ): ProjectWorkspace | undefined {
    const proj = projects.value.find((p) => p.id === projectId);
    if (!proj) return undefined;

    const normalized: Partial<Omit<ProjectWorkspace, "id">> = { ...patch };

    if (patch.name !== undefined) {
      const trimmedName = patch.name.trim();
      if (trimmedName) {
        normalized.name = trimmedName;
      } else {
        delete normalized.name;
      }
    }

    if (patch.code !== undefined) {
      const cleanCode = patch.code.trim().toUpperCase().slice(0, 3);
      normalized.code = cleanCode || proj.code;
    }

    const nextUseHttps = patch.useHttps !== undefined ? Boolean(patch.useHttps) : proj.useHttps;
    if (patch.useHttps !== undefined) {
      normalized.useHttps = nextUseHttps;
    }

    if (patch.domain !== undefined || patch.useHttps !== undefined) {
      const rawHost = (patch.domain ?? proj.domain).trim().replace(/^https?:\/\//i, "");
      normalized.domain = `${nextUseHttps ? "https://" : "http://"}${rawHost || `${proj.id}.test`}`;
    }

    if (patch.path !== undefined) {
      const trimmedPath = patch.path.trim();
      normalized.path = trimmedPath || proj.path;
    }

    if (patch.hasGit !== undefined) {
      const nextHasGit = Boolean(patch.hasGit);
      normalized.hasGit = nextHasGit;
      if (!nextHasGit) {
        normalized.branch = "";
      }
    }

    if (patch.branch !== undefined && normalized.hasGit !== false) {
      normalized.branch = patch.branch.trim();
    }

    if (patch.runtime !== undefined) {
      normalized.runtime = patch.runtime.trim();
    }

    if (patch.languages !== undefined) {
      normalized.languages = Array.from(
        new Set(patch.languages.map((l) => l.trim()).filter(Boolean)),
      );
    }

    if (patch.frameworks !== undefined) {
      normalized.frameworks = Array.from(
        new Set(patch.frameworks.map((f) => f.trim()).filter(Boolean)),
      );
    }

    if (patch.linkedDatabaseIds !== undefined) {
      normalized.linkedDatabaseIds = Array.from(
        new Set(patch.linkedDatabaseIds.filter(Boolean)),
      );
    }

    if (patch.linkedServiceIds !== undefined) {
      normalized.linkedServiceIds = Array.from(
        new Set(patch.linkedServiceIds.filter(Boolean)),
      );
    }

    Object.assign(proj, normalized, { updatedAt: Date.now() });
    persistProjects();
    recordAuditLog({
      category: "project",
      severity: "info",
      action: "project.update",
      target: proj.name,
      summary: "Updated project workspace",
      detail: `${proj.domain} • ${proj.path}`,
      projectId: proj.id,
    });
    return proj;
  }

  function deleteProject(projectId: string) {
    const existing = projects.value.find((p) => p.id === projectId);
    if (!existing) return;
    projects.value = projects.value.filter((p) => p.id !== projectId);
    if (activeProjectId.value === projectId) {
      activeProjectId.value = projects.value[0]?.id ?? "";
    }
    if (
      projects.value.length === 0 &&
      (activeToolTab.value === "vps" || activeToolTab.value === "services" || activeToolTab.value === "dsn")
    ) {
      activeToolTab.value = "workspace";
    }
    persistProjects();
    recordAuditLog({
      category: "project",
      severity: "warn",
      action: "project.delete",
      target: existing.name,
      summary: `Removed project workspace (${existing.path})`,
      projectId: existing.id,
    });
  }

  function toggleProjectLinkedDatabase(projectId: string, dbId: string) {
    const proj = projects.value.find((p) => p.id === projectId);
    if (!proj || !dbId) return;
    const exists = proj.linkedDatabaseIds.includes(dbId);
    proj.linkedDatabaseIds = exists
      ? proj.linkedDatabaseIds.filter((id) => id !== dbId)
      : [...proj.linkedDatabaseIds, dbId];
    proj.updatedAt = Date.now();
    persistProjects();
    const dbName = databaseConnections.value.find((d) => d.id === dbId)?.name || dbId;
    recordAuditLog({
      category: "project",
      severity: "info",
      action: exists ? "project.unlink_database" : "project.link_database",
      target: proj.name,
      summary: `${exists ? "Unlinked" : "Linked"} database ${dbName}`,
      detail: dbId,
      projectId: proj.id,
    });
  }

  function toggleProjectLinkedService(projectId: string, svcId: string) {
    const proj = projects.value.find((p) => p.id === projectId);
    if (!proj || !svcId) return;
    const exists = proj.linkedServiceIds.includes(svcId);
    proj.linkedServiceIds = exists
      ? proj.linkedServiceIds.filter((id) => id !== svcId)
      : [...proj.linkedServiceIds, svcId];
    proj.updatedAt = Date.now();
    persistProjects();
    const svcName = globalServices.value.find((s) => s.id === svcId)?.name || svcId;
    recordAuditLog({
      category: "project",
      severity: "info",
      action: exists ? "project.unlink_service" : "project.link_service",
      target: proj.name,
      summary: `${exists ? "Unlinked" : "Linked"} service ${svcName}`,
      detail: svcId,
      projectId: proj.id,
    });
  }

  async function hydrateSystemStats() {
    try {
      systemStats.value = await GetSystemStats();
    } catch {
      // Safe fallback when running in standalone browser preview without dev bridge
    }
  }

  async function hydrateManagedServices() {
    try {
      const states = await ListManagedServices();
      if (Array.isArray(states) && states.length > 0) {
        for (const state of states) {
          applyManagedServiceState(state);
        }
        backendManagedServicesReady.value = true;
      }
    } catch {
      // Safe fallback to local simulated state in standalone browser preview
    }
    try {
      const vqStatus = await GetVietQRServerStatus();
      if (vqStatus) {
        syncVietQRServiceStatus(vqStatus);
      }
    } catch {
      // Ignore if running in browser preview without dev bridge
    }
  }

  function persistDatabaseConnections() {
    if (typeof window === "undefined") return;
    try {
      window.localStorage.setItem(DB_CONNECTIONS_STORAGE_KEY, JSON.stringify(databaseConnections.value));
    } catch {
      // ignore storage quota errors
    }
  }

  async function hydrateDatabaseConnections() {
    try {
      const list = await ListDatabaseConnections();
      if (Array.isArray(list)) {
        databaseConnections.value = list;
        backendDatabasesReady.value = true;
        persistDatabaseConnections();
        if (!activeDatabaseId.value || !list.some((c) => c.id === activeDatabaseId.value)) {
          activeDatabaseId.value = list[0]?.id ?? "";
        }
      }
    } catch {
      // Safe fallback to local storage in standalone browser preview
    }
  }

  function openDatabaseConnection(connId: string) {
    activeDatabaseId.value = connId;
    activeToolTab.value = "database-studio";
  }

  async function saveDatabaseConnection(conn: DatabaseConnection): Promise<DatabaseConnection> {
    const targetSummary = conn.driver === "sqlite"
      ? conn.file_path || "sqlite"
      : `${conn.host}:${conn.port}/${conn.database}`;

    if (backendDatabasesReady.value) {
      const saved = await SaveDatabaseConnection(conn);
      await hydrateDatabaseConnections();
      if (saved) {
        activeDatabaseId.value = saved.id;
        recordAuditLog({
          category: "database",
          severity: "success",
          action: "database.save",
          target: saved.name,
          summary: `Saved ${saved.driver} connection`,
          detail: targetSummary,
        });
        return saved;
      }
      return conn;
    }

    const next: DatabaseConnection = {
      ...conn,
      id: conn.id || `db-${Date.now().toString(36)}`,
    };
    const idx = databaseConnections.value.findIndex((c) => c.id === next.id);
    if (idx >= 0) {
      databaseConnections.value[idx] = next;
    } else {
      databaseConnections.value = [...databaseConnections.value, next];
    }
    activeDatabaseId.value = next.id;
    persistDatabaseConnections();
    recordAuditLog({
      category: "database",
      severity: "success",
      action: "database.save",
      target: next.name,
      summary: `Saved ${next.driver} connection`,
      detail: targetSummary,
    });
    return next;
  }

  async function deleteDatabaseConnection(connId: string) {
    const existing = databaseConnections.value.find((c) => c.id === connId);
    if (backendDatabasesReady.value) {
      await DeleteDatabaseConnection(connId);
      await hydrateDatabaseConnections();
    } else {
      databaseConnections.value = databaseConnections.value.filter((c) => c.id !== connId);
      persistDatabaseConnections();
    }
    if (activeDatabaseId.value === connId) {
      activeDatabaseId.value = databaseConnections.value[0]?.id ?? "";
      if (activeToolTab.value === "database-studio" && !activeDatabaseId.value) {
        activeToolTab.value = "workspace";
      }
    }
    recordAuditLog({
      category: "database",
      severity: "warn",
      action: "database.delete",
      target: existing?.name || connId,
      summary: `Deleted database connection ${existing?.name || connId}`,
    });
  }

  return {
    projects,
    activeProjectId,
    activeProject,
    activeToolTab,
    sidebarOpen,
    sidebarWidth,
    globalServices,
    activeGlobalServiceId,
    activeServiceDetailTab,
    activeGlobalService,
    databaseConnections,
    activeDatabaseId,
    backendDatabasesReady,
    auditLogs,
    systemStats,
    backendManagedServicesReady,
    serviceActionLoading,
    recordAuditLog,
    clearAuditLogs,
    selectProject,
    setToolTab,
    setSidebarOpen,
    toggleSidebar,
    setSidebarWidth,
    resetSidebarWidth,
    openGlobalService,
    setServiceDetailTab,
    syncVietQRServiceStatus,
    toggleGlobalService,
    restartGlobalService,
    resetGlobalService,
    updateGlobalServiceConfig,
    refreshGlobalServiceLogs,
    clearGlobalServiceLogs,
    runGlobalServiceShellCommand,
    togglePinProject,
    addProject,
    updateProject,
    deleteProject,
    toggleProjectLinkedDatabase,
    toggleProjectLinkedService,
    hydrateSystemStats,
    hydrateManagedServices,
    hydrateDatabaseConnections,
    openDatabaseConnection,
    saveDatabaseConnection,
    deleteDatabaseConnection,
  };
}
