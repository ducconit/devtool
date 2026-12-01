import { ref, computed } from "vue";
import {
  DeleteDatabaseConnection,
  ExecManagedServiceCommand,
  GetManagedServiceLogs,
  GetSystemStats,
  ListDatabaseConnections,
  ListManagedServices,
  RestartManagedService,
  SaveDatabaseConnection,
  StartManagedService,
  StopManagedService,
  UpdateManagedServiceConfig,
} from "../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  DatabaseConnection,
  ManagedServiceConfig,
  ManagedServiceLogLine,
  ManagedServiceState,
  SystemStats,
} from "../../bindings/devtool/internal/domain/models";

export type WorkspaceToolTab = "workspace" | "services" | "dsn" | "vps" | "logs" | "settings" | "service-detail" | "database-studio";
export type ServiceDetailTab = "ui" | "config" | "inspect";
export type WorkspaceFilterMode = "all" | "running" | "pinned";
export type WorkspaceSortMode = "recent" | "name-asc" | "name-desc" | "services";

export interface WorkspaceAgentLine {
  kind: "cmd" | "diff-add" | "diff-del" | "success" | "info" | "prompt";
  text: string;
}

export interface WorkspaceAgentSession {
  id: string;
  name: string;
  cli: string;
  status: "running" | "idle" | "stopped";
  branch: string;
  uptime: string;
  lines: WorkspaceAgentLine[];
}

export interface WorkspaceServiceItem {
  id: string;
  name: string;
  version: string;
  endpoint: string;
  kind: "runtime" | "database" | "cache" | "proxy" | "mail";
  enabled: boolean;
}

export interface WorkspaceDsnItem {
  id: string;
  name: string;
  serviceType: string;
  rawDsn: string;
  environment: string;
  notes: string;
}

export interface WorkspaceVpsNode {
  id: string;
  name: string;
  host: string;
  port: number;
  user: string;
  os: string;
  latencyMs: number;
  status: "online" | "warning" | "offline";
  tunnelActive: boolean;
  tunnelSpec: string;
}

export interface WorkspaceLogEntry {
  id: string;
  timestamp: string;
  level: "INFO" | "WARN" | "ERROR";
  source: string;
  message: string;
}

export interface ProjectWorkspace {
  id: string;
  code: string;
  name: string;
  path: string;
  branch: string;
  domain: string;
  useHttps?: boolean;
  runtime: string;
  status: "running" | "idle";
  pinned: boolean;
  updatedAt: number;
  activeAgentId: string;
  linkedDatabaseIds?: string[];
  linkedServiceIds?: string[];
  configSource?: string;
  agents: WorkspaceAgentSession[];
  cliHistory: string[];
  services: WorkspaceServiceItem[];
  dsns: WorkspaceDsnItem[];
  vpsNodes: WorkspaceVpsNode[];
  logs: WorkspaceLogEntry[];
}

export const SIDEBAR_MIN_WIDTH = 200;
export const SIDEBAR_DEFAULT_WIDTH = 240;
export const SIDEBAR_MAX_WIDTH = 360;

export type GlobalServiceCategory = "database" | "storage" | "search" | "observability" | "realtime";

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
  branch: string;
  runtime: string;
  linkedDatabaseIds?: string[];
  linkedServiceIds?: string[];
  configSource?: string;
}

const STORAGE_KEY = "devtool_workspaces_v1";
const SIDEBAR_OPEN_STORAGE_KEY = "devtool_sidebar_open_v1";
const SIDEBAR_WIDTH_STORAGE_KEY = "devtool_sidebar_width_v1";
const GLOBAL_SERVICES_STORAGE_KEY = "devtool_global_services_v1";
const DB_CONNECTIONS_STORAGE_KEY = "devtool_db_connections_v1";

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

function createInitialProjects(): ProjectWorkspace[] {
  const now = Date.now();
  return [
    {
      id: "devtool",
      code: "DT",
      name: "devtool",
      path: "~/Workspace/labs/devtool",
      branch: "main",
      domain: "https://devtool.test",
      runtime: "Go 1.27 + Wails v3",
      status: "running",
      pinned: false,
      updatedAt: now - 60_000,
      activeAgentId: "dt-claude",
      agents: [
        {
          id: "dt-claude",
          name: "Claude Code",
          cli: "claude",
          status: "running",
          branch: "main",
          uptime: "14m",
          lines: [
            { kind: "info", text: "Refactoring internal/proxy/router.go..." },
            { kind: "diff-del", text: "-  tlsTimeout := 5 * time.Second" },
            { kind: "diff-add", text: "+  tlsTimeout := 30 * time.Second" },
            { kind: "success", text: "✓ go test -timeout 60s ./internal/... (8 passed)" },
          ],
        },
        {
          id: "dt-codex",
          name: "Codex CLI",
          cli: "codex",
          status: "idle",
          branch: "main",
          uptime: "idle",
          lines: [
            { kind: "info", text: "Ready on ~/Workspace/labs/devtool (main)" },
            { kind: "cmd", text: "$ devtool-cli status --json" },
            { kind: "success", text: "✓ Workspace schema v3 synced" },
          ],
        },
      ],
      cliHistory: [
        "$ devtool-cli status",
        "SERVICE         PORT    STATUS    UPTIME",
        "api-server      :8080   healthy   4h 12m",
        "postgres-17     :5432   healthy   4h 12m",
        "tls-proxy       :443    active    4h 12m",
      ],
      services: [
        { id: "dt-go", name: "Go 1.27", version: "1.27.3", endpoint: ":8080", kind: "runtime", enabled: true },
        { id: "dt-pg", name: "Postgres 17", version: "17.2", endpoint: ":5432", kind: "database", enabled: true },
        { id: "dt-redis", name: "Redis", version: "7.4", endpoint: ":6379", kind: "cache", enabled: false },
        { id: "dt-tls", name: "TLS", version: "local-ca", endpoint: "*.test", kind: "proxy", enabled: true },
      ],
      dsns: [
        {
          id: "dt-dsn-pg",
          name: "DevTool Postgres Local",
          serviceType: "postgresql",
          rawDsn: "postgres://devtool:localpass123@127.0.0.1:5432/devtool?sslmode=disable",
          environment: "local",
          notes: "Primary isolated SQL/Postgres container",
        },
        {
          id: "dt-dsn-redis",
          name: "DevTool Redis Cache",
          serviceType: "redis",
          rawDsn: "redis://:localcache@127.0.0.1:6379/0",
          environment: "local",
          notes: "Queue & ephemeral session store",
        },
      ],
      vpsNodes: [
        {
          id: "dt-vps-sg",
          name: "prod-sg-01",
          host: "103.82.14.21",
          port: 22,
          user: "deploy",
          os: "Ubuntu 24.04",
          latencyMs: 14,
          status: "online",
          tunnelActive: false,
          tunnelSpec: "15432:127.0.0.1:5432",
        },
        {
          id: "dt-vps-eu",
          name: "staging-eu-02",
          host: "46.101.88.9",
          port: 22,
          user: "ubuntu",
          os: "Debian 12",
          latencyMs: 38,
          status: "warning",
          tunnelActive: false,
          tunnelSpec: "18080:127.0.0.1:8080",
        },
      ],
      logs: [
        { id: "dt-l1", timestamp: "18:40:12", level: "INFO", source: "tls-proxy", message: "TLS route https://devtool.test -> 127.0.0.1:8080 ready" },
        { id: "dt-l2", timestamp: "18:41:03", level: "INFO", source: "postgres-17", message: "Checkpoint complete, 0 active locks" },
        { id: "dt-l3", timestamp: "18:41:45", level: "WARN", source: "staging-eu-02", message: "SSH probe latency elevated (38ms -> 62ms)" },
        { id: "dt-l4", timestamp: "18:42:10", level: "ERROR", source: "redis", message: "Redis cache stopped by user policy" },
      ],
    },
    {
      id: "shop-api",
      code: "SH",
      name: "shop-api",
      path: "~/Workspace/apps/shop-api",
      branch: "feat/checkout",
      domain: "https://shop.devtool.test",
      runtime: "PHP 8.4 + FrankenPHP",
      status: "running",
      pinned: false,
      updatedAt: now - 120_000,
      activeAgentId: "sh-antigravity",
      agents: [
        {
          id: "sh-antigravity",
          name: "Antigravity",
          cli: "antigravity",
          status: "running",
          branch: "feat/checkout",
          uptime: "28m",
          lines: [
            { kind: "info", text: "Inspecting CheckoutController & Stripe webhook idempotency..." },
            { kind: "diff-add", text: "+  $lock = Cache::lock('order:' . $orderId, 15);" },
            { kind: "success", text: "✓ php artisan test --filter=CheckoutTest (14 passed)" },
          ],
        },
      ],
      cliHistory: [
        "$ devtool-cli status --project shop-api",
        "SERVICE         PORT    STATUS    UPTIME",
        "frankenphp      :8081   healthy   2h 05m",
        "mysql-8.4       :3306   healthy   2h 05m",
        "mailpit         :8025   healthy   2h 05m",
      ],
      services: [
        { id: "sh-php", name: "PHP 8.4", version: "8.4.4", endpoint: ":8081", kind: "runtime", enabled: true },
        { id: "sh-mysql", name: "MySQL 8.4", version: "8.4.3", endpoint: ":3306", kind: "database", enabled: true },
        { id: "sh-mail", name: "Mailpit", version: "1.22", endpoint: ":8025", kind: "mail", enabled: true },
        { id: "sh-tls", name: "TLS", version: "local-ca", endpoint: "*.test", kind: "proxy", enabled: true },
      ],
      dsns: [
        {
          id: "sh-dsn-mysql",
          name: "Shop MySQL Local",
          serviceType: "mysql",
          rawDsn: "mysql://shop:secret_shop@127.0.0.1:3306/shop_api",
          environment: "local",
          notes: "Branch-isolated checkout database",
        },
      ],
      vpsNodes: [
        {
          id: "sh-vps-edge",
          name: "shop-edge-tokyo",
          host: "172.104.92.18",
          port: 22,
          user: "forge",
          os: "Ubuntu 24.04",
          latencyMs: 22,
          status: "online",
          tunnelActive: true,
          tunnelSpec: "13306:127.0.0.1:3306",
        },
      ],
      logs: [
        { id: "sh-l1", timestamp: "18:38:02", level: "INFO", source: "frankenphp", message: "Worker pool warmed (4 threads)" },
        { id: "sh-l2", timestamp: "18:39:19", level: "INFO", source: "mailpit", message: "Captured test receipt email -> order#9941" },
      ],
    },
    {
      id: "web-ui",
      code: "WB",
      name: "web-ui",
      path: "~/Workspace/apps/web-ui",
      branch: "chore/tokens",
      domain: "https://web.devtool.test",
      runtime: "Node 26 + Vite 8",
      status: "idle",
      pinned: false,
      updatedAt: now - 180_000,
      activeAgentId: "wb-gemini",
      agents: [
        {
          id: "wb-gemini",
          name: "Gemini CLI",
          cli: "gemini",
          status: "idle",
          branch: "chore/tokens",
          uptime: "idle",
          lines: [
            { kind: "info", text: "Waiting for prompt in ~/Workspace/apps/web-ui" },
            { kind: "cmd", text: "$ pnpm run typecheck" },
            { kind: "success", text: "✓ Zero TypeScript errors" },
          ],
        },
      ],
      cliHistory: [
        "$ devtool-cli status --project web-ui",
        "SERVICE         PORT    STATUS    UPTIME",
        "vite-dev        :5173   stopped   --",
        "tls-proxy       :443    ready     --",
      ],
      services: [
        { id: "wb-node", name: "Vite Dev", version: "8.3.5", endpoint: ":5173", kind: "runtime", enabled: false },
        { id: "wb-tls", name: "TLS", version: "local-ca", endpoint: "*.test", kind: "proxy", enabled: true },
      ],
      dsns: [
        {
          id: "wb-dsn-api",
          name: "Upstream API Endpoint",
          serviceType: "http",
          rawDsn: "https://api.devtool.test/v1?token=dev_preview_token",
          environment: "local",
          notes: "Local gateway endpoint",
        },
      ],
      vpsNodes: [
        {
          id: "wb-vps-cdn",
          name: "cdn-origin-01",
          host: "139.59.41.77",
          port: 22,
          user: "deploy",
          os: "Alpine 3.21",
          latencyMs: 19,
          status: "online",
          tunnelActive: false,
          tunnelSpec: "15173:127.0.0.1:5173",
        },
      ],
      logs: [
        { id: "wb-l1", timestamp: "18:20:00", level: "INFO", source: "vite-dev", message: "Vite server stopped cleanly" },
      ],
    },
  ];
}

function loadStoredProjects(): ProjectWorkspace[] {
  if (typeof window === "undefined") return createInitialProjects();
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return createInitialProjects();
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed) && parsed.length > 0) {
      const baseNow = Date.now();
      return parsed.map((p, idx) => ({
        ...(p as ProjectWorkspace),
        pinned: Boolean((p as Partial<ProjectWorkspace>).pinned),
        updatedAt:
          typeof (p as Partial<ProjectWorkspace>).updatedAt === "number"
            ? (p as ProjectWorkspace).updatedAt
            : baseNow - (idx + 1) * 60_000,
      }));
    }
  } catch {
    // Fallback to clean defaults on corrupt storage
  }
  return createInitialProjects();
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

const projects = ref<ProjectWorkspace[]>(loadStoredProjects());
const activeProjectId = ref<string>(projects.value[0]?.id ?? "devtool");
const activeToolTab = ref<WorkspaceToolTab>("workspace");
const databaseConnections = ref<DatabaseConnection[]>(loadStoredDatabaseConnections());
const activeDatabaseId = ref<string>(databaseConnections.value[0]?.id ?? "");
const backendDatabasesReady = ref(false);
const sidebarOpen = ref<boolean>(loadStoredSidebarOpen());
const sidebarWidth = ref<number>(loadStoredSidebarWidth());
const globalServices = ref<GlobalServiceItem[]>(loadStoredGlobalServices());
const activeGlobalServiceId = ref<string>(globalServices.value[0]?.id ?? "global-postgres");
const activeServiceDetailTab = ref<ServiceDetailTab>("ui");
const composerDraft = ref<string>("");
const composerTags = ref<string[]>(["@file"]);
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

function mapCategory(raw: string): GlobalServiceCategory {
  if (raw === "database" || raw === "storage" || raw === "search" || raw === "observability" || raw === "realtime") {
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
  const activeProject = computed<ProjectWorkspace>(() => {
    return projects.value.find((p) => p.id === activeProjectId.value) ?? projects.value[0];
  });

  const activeAgent = computed<WorkspaceAgentSession | undefined>(() => {
    const proj = activeProject.value;
    if (!proj) return undefined;
    return proj.agents.find((a) => a.id === proj.activeAgentId) ?? proj.agents[0];
  });

  const activeGlobalService = computed<GlobalServiceItem>(() => {
    return globalServices.value.find((s) => s.id === activeGlobalServiceId.value) ?? globalServices.value[0];
  });

  function selectProject(projectId: string) {
    if (projects.value.some((p) => p.id === projectId)) {
      activeProjectId.value = projectId;
      if (activeToolTab.value === "settings" || activeToolTab.value === "service-detail") {
        activeToolTab.value = "workspace";
      }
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

  async function toggleGlobalService(serviceId: string): Promise<GlobalServiceItem | undefined> {
    const svc = globalServices.value.find((s) => s.id === serviceId);
    if (!svc) return undefined;

    if (backendManagedServicesReady.value) {
      setServiceLoading(serviceId, true);
      try {
        const state = svc.enabled
          ? await StopManagedService(serviceId)
          : await StartManagedService(serviceId);
        if (state) {
          const updated = applyManagedServiceState(state);
          await refreshGlobalServiceLogs(serviceId);
          return updated;
        }
        return svc;
      } catch (err) {
        throw new Error(extractErrorMessage(err));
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
          return updated;
        }
        return svc;
      } catch (err) {
        throw new Error(extractErrorMessage(err));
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
          return updated;
        }
        return svc;
      } catch (err) {
        throw new Error(extractErrorMessage(err));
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
  }

  function selectAgent(agentId: string) {
    const proj = activeProject.value;
    if (!proj) return;
    if (proj.agents.some((a) => a.id === agentId)) {
      proj.activeAgentId = agentId;
      proj.updatedAt = Date.now();
      persistProjects();
    }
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
    const domain = `${scheme}${strippedDomain || `${uniqueId}.devtool.test`}`;

    const branch = input.branch.trim() || "main";
    const runtime = input.runtime.trim() || "Go 1.27";
    const path = input.path.trim() || `~/Workspace/${uniqueId}`;

    const linkedDatabaseIds = Array.from(new Set((input.linkedDatabaseIds ?? []).filter(Boolean)));
    const linkedServiceIds = Array.from(new Set((input.linkedServiceIds ?? []).filter(Boolean)));

    const services: WorkspaceServiceItem[] = [
      { id: `${uniqueId}-rt`, name: runtime, version: "latest", endpoint: ":8080", kind: "runtime", enabled: true },
    ];
    if (useHttps) {
      services.push({ id: `${uniqueId}-tls`, name: "TLS", version: "local-ca", endpoint: "*.test", kind: "proxy", enabled: true });
    }
    for (const svcId of linkedServiceIds) {
      const gSvc = globalServices.value.find((s) => s.id === svcId);
      if (gSvc) {
        services.push({
          id: `${uniqueId}-${gSvc.id}`,
          name: gSvc.name,
          version: gSvc.version,
          endpoint: gSvc.endpoint,
          kind: gSvc.category === "database" ? "database" : gSvc.category === "search" ? "cache" : "proxy",
          enabled: gSvc.enabled,
        });
      }
    }

    const dsns: WorkspaceDsnItem[] = [];
    for (const dbId of linkedDatabaseIds) {
      const dbConn = databaseConnections.value.find((d) => d.id === dbId);
      if (dbConn) {
        const rawDsn = dbConn.driver === "sqlite"
          ? `sqlite://${dbConn.file_path || ""}`
          : `${dbConn.driver}://${dbConn.username}@${dbConn.host}:${dbConn.port}/${dbConn.database}`;
        dsns.push({
          id: `${uniqueId}-db-${dbConn.id}`,
          name: dbConn.name,
          serviceType: dbConn.driver,
          rawDsn,
          environment: dbConn.ssh_enabled ? "ssh-tunnel" : "linked",
          notes: `Linked from Databases (${dbConn.driver})`,
        });
      }
    }

    const configNote = input.configSource ? ` (${input.configSource})` : "";

    const newProject: ProjectWorkspace = {
      id: uniqueId,
      code: cleanCode,
      name: input.name.trim(),
      path,
      branch,
      domain,
      useHttps,
      runtime,
      status: "running",
      pinned: false,
      updatedAt: Date.now(),
      activeAgentId: `${uniqueId}-agent`,
      linkedDatabaseIds,
      linkedServiceIds,
      configSource: input.configSource,
      agents: [
        {
          id: `${uniqueId}-agent`,
          name: "Claude Code",
          cli: "claude",
          status: "idle",
          branch,
          uptime: "ready",
          lines: [
            { kind: "info", text: `Initialized isolated workspace for ${input.name.trim()} (${branch})${configNote}` },
            { kind: "success", text: `✓ Domain mapped to ${domain}` },
          ],
        },
      ],
      cliHistory: [
        `$ devtool-cli status --project ${uniqueId}`,
        `Workspace ${input.name.trim()} ready (${runtime})${configNote}`,
      ],
      services,
      dsns,
      vpsNodes: [],
      logs: [
        {
          id: `${uniqueId}-l1`,
          timestamp: nowStamp(),
          level: "INFO",
          source: "workspace",
          message: `Created isolated workspace ${input.name.trim()} -> ${domain}${configNote}`,
        },
      ],
    };

    projects.value.push(newProject);
    activeProjectId.value = newProject.id;
    activeToolTab.value = "workspace";
    persistProjects();
    return newProject;
  }

  function toggleService(projectId: string, serviceId: string): WorkspaceServiceItem | undefined {
    const proj = projects.value.find((p) => p.id === projectId);
    const svc = proj?.services.find((s) => s.id === serviceId);
    if (!proj || !svc) return undefined;

    svc.enabled = !svc.enabled;
    proj.updatedAt = Date.now();
    proj.logs.unshift({
      id: `log-${Date.now()}`,
      timestamp: nowStamp(),
      level: svc.enabled ? "INFO" : "WARN",
      source: svc.name.toLowerCase().replace(/\s+/g, "-"),
      message: `${svc.name} (${svc.endpoint}) switched ${svc.enabled ? "ON" : "OFF"}`,
    });
    persistProjects();
    return svc;
  }

  function toggleVpsTunnel(projectId: string, vpsId: string): WorkspaceVpsNode | undefined {
    const proj = projects.value.find((p) => p.id === projectId);
    const node = proj?.vpsNodes.find((v) => v.id === vpsId);
    if (!proj || !node) return undefined;

    node.tunnelActive = !node.tunnelActive;
    proj.updatedAt = Date.now();
    proj.logs.unshift({
      id: `log-${Date.now()}`,
      timestamp: nowStamp(),
      level: "INFO",
      source: node.name,
      message: `SSH tunnel ${node.tunnelSpec} ${node.tunnelActive ? "established" : "closed"}`,
    });
    persistProjects();
    return node;
  }

  function toggleComposerTag(tag: string) {
    if (composerTags.value.includes(tag)) {
      composerTags.value = composerTags.value.filter((t) => t !== tag);
    } else {
      composerTags.value = [...composerTags.value, tag];
    }
  }

  function injectLogsToComposer(projectId: string, customSnippet?: string) {
    const proj = projects.value.find((p) => p.id === projectId);
    if (!proj) return;
    if (!composerTags.value.includes("@logs")) {
      composerTags.value = [...composerTags.value, "@logs"];
    }
    const latestLogs =
      customSnippet ||
      proj.logs
        .slice(0, 2)
        .map((l) => `[${l.level}] ${l.source}: ${l.message}`)
        .join(" | ");
    composerDraft.value = `Inspect recent logs for ${proj.name}: ${latestLogs}`;
    proj.updatedAt = Date.now();
    activeToolTab.value = "workspace";
  }

  function sendPromptToAgent(projectId: string, agentId: string, promptText: string) {
    const trimmed = promptText.trim();
    if (!trimmed) return;
    const proj = projects.value.find((p) => p.id === projectId);
    const agent = proj?.agents.find((a) => a.id === agentId);
    if (!proj || !agent) return;

    const tagPrefix = composerTags.value.length ? `[${composerTags.value.join(" ")}] ` : "";
    agent.status = "running";
    proj.updatedAt = Date.now();
    agent.lines.push({ kind: "prompt", text: `> ${tagPrefix}${trimmed}` });
    agent.lines.push({ kind: "info", text: `Dispatched to ${agent.name} on ${proj.branch}...` });
    proj.logs.unshift({
      id: `log-${Date.now()}`,
      timestamp: nowStamp(),
      level: "INFO",
      source: agent.cli,
      message: `Prompt dispatched: "${trimmed.slice(0, 64)}"`,
    });
    composerDraft.value = "";
    persistProjects();
  }

  function toggleAgentRunState(projectId: string, agentId: string) {
    const proj = projects.value.find((p) => p.id === projectId);
    const agent = proj?.agents.find((a) => a.id === agentId);
    if (!proj || !agent) return;
    agent.status = agent.status === "running" ? "idle" : "running";
    proj.updatedAt = Date.now();
    persistProjects();
  }

  function runProjectCliCommand(projectId: string, command: string) {
    const trimmed = command.trim();
    if (!trimmed) return;
    const proj = projects.value.find((p) => p.id === projectId);
    if (!proj) return;

    if (trimmed === "clear") {
      proj.cliHistory = [];
      proj.updatedAt = Date.now();
      persistProjects();
      return;
    }

    proj.updatedAt = Date.now();
    proj.cliHistory.push(`$ ${trimmed}`);
    if (trimmed === "devtool status" || trimmed === "devtool-cli status") {
      const enabledCount = proj.services.filter((s) => s.enabled).length;
      proj.cliHistory.push(
        `project=${proj.name} branch=${proj.branch} services=${enabledCount}/${proj.services.length} vps=${proj.vpsNodes.length} agents=${proj.agents.length}`,
      );
    } else if (trimmed === "help") {
      proj.cliHistory.push("Commands: devtool status | clear | help");
    } else {
      proj.cliHistory.push(`queued in ${proj.name} (${proj.path}): ${trimmed}`);
    }
    persistProjects();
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
    if (backendDatabasesReady.value) {
      const saved = await SaveDatabaseConnection(conn);
      await hydrateDatabaseConnections();
      if (saved) {
        activeDatabaseId.value = saved.id;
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
    return next;
  }

  async function deleteDatabaseConnection(connId: string) {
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
  }

  return {
    projects,
    activeProjectId,
    activeProject,
    activeAgent,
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
    composerDraft,
    composerTags,
    systemStats,
    backendManagedServicesReady,
    serviceActionLoading,
    selectProject,
    setToolTab,
    setSidebarOpen,
    toggleSidebar,
    setSidebarWidth,
    resetSidebarWidth,
    openGlobalService,
    setServiceDetailTab,
    toggleGlobalService,
    restartGlobalService,
    updateGlobalServiceConfig,
    refreshGlobalServiceLogs,
    clearGlobalServiceLogs,
    runGlobalServiceShellCommand,
    selectAgent,
    togglePinProject,
    addProject,
    toggleService,
    toggleVpsTunnel,
    toggleComposerTag,
    injectLogsToComposer,
    sendPromptToAgent,
    toggleAgentRunState,
    runProjectCliCommand,
    hydrateSystemStats,
    hydrateManagedServices,
    hydrateDatabaseConnections,
    openDatabaseConnection,
    saveDatabaseConnection,
    deleteDatabaseConnection,
  };
}
