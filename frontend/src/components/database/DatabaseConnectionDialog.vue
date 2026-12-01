<script setup lang="ts">
import { ref, reactive, watch } from "vue";
import {
  Database,
  Lock,
  PlugZap,
  CheckCircle2,
  XCircle,
  Loader2,
  Sparkles,
  Copy,
  Terminal,
  AlertTriangle,
  ShieldCheck,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { PasswordInput } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import {
  DB_CONNECT_TIMEOUT_MS,
  extractErrorMessage,
  withTimeout,
} from "@/components/database/dbError";
import {
  TestDatabaseConnection,
  TestDatabaseSSHTunnel,
  TrustSSHHostKey,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  DatabaseConnection,
  DatabaseConnectionTestResult,
  SSHHostKeyPrompt,
} from "../../../bindings/devtool/internal/domain/models";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const props = defineProps<{
  open: boolean;
  editingConnection?: DatabaseConnection | null;
}>();

const emit = defineEmits<{
  (e: "update:open", value: boolean): void;
  (e: "saved", conn: DatabaseConnection): void;
}>();

const { saveDatabaseConnection, backendDatabasesReady } = useWorkspaceStore();

const saving = ref(false);
const testing = ref(false);
const testResult = ref<DatabaseConnectionTestResult | null>(null);
const sshTesting = ref(false);
const sshTestResult = ref<DatabaseConnectionTestResult | null>(null);
const trustingHostKey = ref(false);

const form = reactive({
  id: "",
  name: "",
  driver: "postgres",
  host: "127.0.0.1",
  port: 5432,
  username: "devtool",
  password: "",
  database: "devtool",
  filePath: "",
  sslMode: "disable",
  color: "#38BDF8",
  sshEnabled: false,
  sshHost: "",
  sshPort: 22,
  sshUser: "root",
  sshAuthType: "private_key",
  sshPassword: "",
  sshPrivateKeyPath: "~/.ssh/id_ed25519",
  sshPassphrase: "",
  sshStrictHostKey: false,
  readOnly: false,
});

function populateFromConnection(conn?: DatabaseConnection | null) {
  testResult.value = null;
  sshTestResult.value = null;
  if (!conn) {
    form.id = "";
    form.name = "";
    form.driver = "postgres";
    form.host = "127.0.0.1";
    form.port = 5432;
    form.username = "devtool";
    form.password = "devtool_local";
    form.database = "devtool";
    form.filePath = "";
    form.sslMode = "disable";
    form.color = "#38BDF8";
    form.sshEnabled = false;
    form.sshHost = "";
    form.sshPort = 22;
    form.sshUser = "ubuntu";
    form.sshAuthType = "private_key";
    form.sshPassword = "";
    form.sshPrivateKeyPath = "~/.ssh/id_ed25519";
    form.sshPassphrase = "";
    form.sshStrictHostKey = false;
    form.readOnly = false;
    return;
  }

  form.id = conn.id;
  form.name = conn.name;
  form.driver = conn.driver || "postgres";
  form.host = conn.host || "127.0.0.1";
  form.port = conn.port || (conn.driver === "postgres" ? 5432 : 3306);
  form.username = conn.username || "";
  form.password = conn.password || "";
  form.database = conn.database || "";
  form.filePath = conn.file_path || "";
  form.sslMode = conn.ssl_mode || "disable";
  form.color = conn.color || "#38BDF8";
  form.sshEnabled = Boolean(conn.ssh_enabled);
  form.sshHost = conn.ssh_host || "";
  form.sshPort = conn.ssh_port || 22;
  form.sshUser = conn.ssh_user || "ubuntu";
  form.sshAuthType = conn.ssh_auth_type || "private_key";
  form.sshPassword = conn.ssh_password || "";
  form.sshPrivateKeyPath = conn.ssh_private_key_path || "~/.ssh/id_ed25519";
  form.sshPassphrase = conn.ssh_passphrase || "";
  form.sshStrictHostKey = Boolean(conn.ssh_strict_host_key);
  form.readOnly = Boolean(conn.read_only);
}

watch(
  () => [props.open, props.editingConnection] as const,
  ([isOpen]) => {
    if (isOpen) {
      populateFromConnection(props.editingConnection);
    }
  },
  { immediate: true },
);

watch(
  () => form.sshEnabled,
  (enabled) => {
    if (!enabled) {
      sshTestResult.value = null;
    }
  },
);

function handleDriverChange(driver: string) {
  form.driver = driver;
  if (driver === "postgres") {
    if (form.port === 3306 || form.port === 0) form.port = 5432;
    if (!form.sslMode) form.sslMode = "disable";
  } else if (driver === "mysql" || driver === "mariadb") {
    if (form.port === 5432 || form.port === 0) form.port = 3306;
  } else if (driver === "sqlite" && !form.filePath) {
    form.filePath = "~/.devtool/devtool.db";
  }
}

function applyPreset(preset: "pg" | "mysql" | "sqlite") {
  testResult.value = null;
  sshTestResult.value = null;
  if (preset === "pg") {
    form.name = "DevTool PostgreSQL";
    form.driver = "postgres";
    form.host = "127.0.0.1";
    form.port = 5432;
    form.username = "devtool";
    form.password = "devtool_local";
    form.database = "devtool";
    form.sslMode = "disable";
    form.color = "#38BDF8";
    form.sshEnabled = false;
  } else if (preset === "mysql") {
    form.name = "DevTool MySQL 8.4";
    form.driver = "mysql";
    form.host = "127.0.0.1";
    form.port = 3306;
    form.username = "devtool";
    form.password = "devtool_local";
    form.database = "devtool";
    form.color = "#F59E0B";
    form.sshEnabled = false;
  } else {
    form.name = "DevTool Local SQLite";
    form.driver = "sqlite";
    form.filePath = "~/.devtool/devtool.db";
    form.color = "#34D399";
    form.sshEnabled = false;
  }
}

function buildPayload(): DatabaseConnection {
  return {
    id: form.id,
    name: form.name.trim(),
    driver: form.driver,
    host: form.host.trim(),
    port: Number(form.port) || 0,
    username: form.username.trim(),
    password: form.password,
    database: form.database.trim(),
    file_path: form.driver === "sqlite" ? form.filePath.trim() : "",
    ssl_mode: form.sslMode.trim(),
    color: form.color,
    ssh_enabled: form.driver !== "sqlite" && form.sshEnabled,
    ssh_host: form.sshHost.trim(),
    ssh_port: Number(form.sshPort) || 22,
    ssh_user: form.sshUser.trim(),
    ssh_auth_type: form.sshAuthType,
    ssh_password: form.sshPassword,
    ssh_private_key_path: form.sshPrivateKeyPath.trim(),
    ssh_passphrase: form.sshPassphrase,
    ssh_strict_host_key: form.sshStrictHostKey,
    read_only: form.readOnly,
  };
}

async function handleTestConnection() {
  const payload = buildPayload();
  if (!payload.name) {
    payload.name = "Test Connection";
  }

  testing.value = true;
  testResult.value = null;
  const startedAt = Date.now();
  try {
    if (!backendDatabasesReady.value) {
      testResult.value = {
        connected: true,
        server_version: payload.driver === "postgres" ? "PostgreSQL 18.0 (preview)" : `${payload.driver} (preview)`,
        latency_ms: 4,
        tunnel_active: payload.ssh_enabled,
        message: "Connection verified (preview)",
        logs: [
          "[+0ms] [db] Preview mode: skipping live socket dial",
          "[+4ms] [db] Connection verified (preview)",
        ],
      };
      return;
    }
    testResult.value = await withTimeout(
      TestDatabaseConnection(payload),
      DB_CONNECT_TIMEOUT_MS,
      "Connection timed out after 30s (UI safeguard)",
    );
  } catch (err) {
    const msg = extractErrorMessage(err, "Connection failed");
    const elapsedMs = Date.now() - startedAt;
    testResult.value = {
      connected: false,
      server_version: "",
      latency_ms: elapsedMs,
      tunnel_active: payload.ssh_enabled,
      message: msg,
      logs: [`[+${elapsedMs}ms] [error] ${msg}`],
    };
  } finally {
    testing.value = false;
  }
}

async function copyTestLogs() {
  const lines = testResult.value?.logs ?? [];
  if (lines.length === 0) return;
  try {
    await navigator.clipboard.writeText(lines.join("\n"));
    toast.success("Copied diagnostic logs");
  } catch {
    toast.error("Failed to copy diagnostic logs");
  }
}

async function handleTestSSHTunnel() {
  const payload = buildPayload();
  payload.ssh_enabled = true;
  if (!payload.name) {
    payload.name = "SSH Tunnel Test";
  }

  sshTesting.value = true;
  sshTestResult.value = null;
  const startedAt = Date.now();
  try {
    if (!backendDatabasesReady.value) {
      sshTestResult.value = {
        connected: true,
        server_version: "SSH-2.0-OpenSSH_9.6 (preview)",
        latency_ms: 5,
        tunnel_active: true,
        message: `SSH connected to ${payload.ssh_user || "ubuntu"}@${payload.ssh_host || "bastion"}:${payload.ssh_port} (preview)`,
        logs: [
          `[+0ms] [ssh] Preview mode: skipping live SSH dial to ${payload.ssh_host || "bastion"}:${payload.ssh_port}`,
          `[+5ms] [ssh] SSH authentication succeeded (DB target not tested — use Test Connection to verify DB)`,
        ],
      };
      return;
    }
    sshTestResult.value = await withTimeout(
      TestDatabaseSSHTunnel(payload),
      DB_CONNECT_TIMEOUT_MS,
      "SSH tunnel test timed out after 30s (UI safeguard)",
    );
  } catch (err) {
    const msg = extractErrorMessage(err, "SSH tunnel test failed");
    const elapsedMs = Date.now() - startedAt;
    sshTestResult.value = {
      connected: false,
      server_version: "",
      latency_ms: elapsedMs,
      tunnel_active: false,
      message: msg,
      logs: [`[+${elapsedMs}ms] [error] ${msg}`],
    };
  } finally {
    sshTesting.value = false;
  }
}

async function copySSHTestLogs() {
  const lines = sshTestResult.value?.logs ?? [];
  if (lines.length === 0) return;
  try {
    await navigator.clipboard.writeText(lines.join("\n"));
    toast.success("Copied SSH tunnel logs");
  } catch {
    toast.error("Failed to copy SSH tunnel logs");
  }
}

async function handleTrustHostKey(prompt: SSHHostKeyPrompt, retestMode: "ssh" | "db") {
  if (prompt.mismatch) {
    toast.error("Host key mismatch detected! Verify server key before modifying known_hosts.");
    return;
  }
  trustingHostKey.value = true;
  try {
    if (backendDatabasesReady.value) {
      await TrustSSHHostKey(prompt.host, prompt.public_key);
    }
    toast.success(`Trusted ${prompt.host} and added to known_hosts`);
    if (retestMode === "ssh") {
      await handleTestSSHTunnel();
    } else {
      await handleTestConnection();
    }
  } catch (err) {
    toast.error(extractErrorMessage(err, "Failed to add host key to known_hosts"));
  } finally {
    trustingHostKey.value = false;
  }
}

async function handleSave() {
  const payload = buildPayload();
  if (!payload.name) {
    toast.error("Connection name is required");
    return;
  }
  saving.value = true;
  try {
    const saved = await saveDatabaseConnection(payload);
    toast.success(`Saved connection "${saved.name}"`);
    emit("saved", saved);
    emit("update:open", false);
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to save database connection");
  } finally {
    saving.value = false;
  }
}

const colorSwatches = ["#38BDF8", "#34D399", "#F59E0B", "#A78BFA", "#FB7185"];
</script>

<template>
  <Dialog :open="props.open" @update:open="emit('update:open', $event)">
    <DialogContent
      data-testid="db-connection-dialog"
      class="sm:max-w-2xl max-h-[90vh] overflow-y-auto bg-card border-border text-foreground"
    >
      <DialogHeader>
        <DialogTitle class="text-base font-bold flex items-center gap-2">
          <Database class="w-4 h-4 text-primary" />
          {{ form.id ? `Edit Database: ${form.name}` : "New Database Connection" }}
        </DialogTitle>
        <DialogDescription class="text-xs font-mono">
          Connect directly or through an encrypted SSH Tunnel to PostgreSQL, MySQL, MariaDB, or SQLite.
        </DialogDescription>
      </DialogHeader>

      <!-- 1-click Local Presets (Create Mode) -->
      <div v-if="!form.id" class="flex flex-wrap items-center gap-2 pb-1">
        <span class="text-[11px] font-mono text-muted-foreground flex items-center gap-1">
          <Sparkles class="w-3 h-3 text-primary" />
          Presets:
        </span>
        <button
          type="button"
          class="px-2 py-1 rounded border border-border bg-[#060A14] hover:border-primary/40 text-[11px] font-mono text-foreground cursor-pointer"
          @click="applyPreset('pg')"
        >
          PostgreSQL :5432
        </button>
        <button
          type="button"
          class="px-2 py-1 rounded border border-border bg-[#060A14] hover:border-primary/40 text-[11px] font-mono text-foreground cursor-pointer"
          @click="applyPreset('mysql')"
        >
          MySQL :3306
        </button>
        <button
          type="button"
          class="px-2 py-1 rounded border border-border bg-[#060A14] hover:border-primary/40 text-[11px] font-mono text-foreground cursor-pointer"
          @click="applyPreset('sqlite')"
        >
          Local SQLite
        </button>
      </div>

      <form class="space-y-3" @submit.prevent="handleSave">
        <div class="grid grid-cols-1 sm:grid-cols-12 gap-3">
          <div class="sm:col-span-6 space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Connection Name</label>
            <input
              v-model="form.name"
              data-testid="db-conn-name-input"
              type="text"
              placeholder="Prod Analytics PG"
              class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
            />
          </div>

          <div class="sm:col-span-4 space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Driver</label>
            <Select
              :model-value="form.driver"
              @update:model-value="(val) => handleDriverChange(String(val ?? 'postgres'))"
            >
              <SelectTrigger
                data-testid="db-conn-driver-select"
                class="w-full h-8 font-mono text-xs"
              >
                <SelectValue placeholder="Select driver" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="postgres">PostgreSQL</SelectItem>
                <SelectItem value="mysql">MySQL</SelectItem>
                <SelectItem value="mariadb">MariaDB</SelectItem>
                <SelectItem value="sqlite">SQLite (File)</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="sm:col-span-2 space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Tag Color</label>
            <div class="h-8 flex items-center gap-1.5">
              <button
                v-for="c in colorSwatches"
                :key="c"
                type="button"
                class="w-4 h-4 rounded-full cursor-pointer border transition-transform"
                :class="form.color === c ? 'border-white scale-110' : 'border-transparent opacity-70 hover:opacity-100'"
                :style="{ backgroundColor: c }"
                @click="form.color = c"
              ></button>
            </div>
          </div>
        </div>

        <!-- SQLite File Path -->
        <div v-if="form.driver === 'sqlite'" class="space-y-1">
          <label class="text-[11px] font-mono text-muted-foreground block">SQLite File Path</label>
          <input
            v-model="form.filePath"
            data-testid="db-conn-filepath-input"
            type="text"
            placeholder="~/.devtool/devtool.db"
            class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
          />
        </div>

        <!-- Network DB Credentials -->
        <template v-else>
          <div class="grid grid-cols-1 sm:grid-cols-12 gap-3">
            <div class="sm:col-span-6 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Host</label>
              <input
                v-model="form.host"
                data-testid="db-conn-host-input"
                type="text"
                placeholder="127.0.0.1"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>

            <div class="sm:col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Port</label>
              <input
                v-model.number="form.port"
                data-testid="db-conn-port-input"
                type="number"
                min="1"
                max="65535"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>

            <div class="sm:col-span-4 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Database</label>
              <input
                v-model="form.database"
                data-testid="db-conn-database-input"
                type="text"
                placeholder="postgres / app_db"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Username</label>
              <input
                v-model="form.username"
                data-testid="db-conn-user-input"
                type="text"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>

            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Password</label>
              <PasswordInput
                v-model="form.password"
                data-testid="db-conn-password-input"
              />
            </div>

            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">SSL Mode</label>
              <Select
                :model-value="form.sslMode"
                @update:model-value="(val) => { form.sslMode = String(val ?? 'disable'); }"
              >
                <SelectTrigger class="w-full h-8 font-mono text-xs">
                  <SelectValue placeholder="SSL Mode" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="disable">disable</SelectItem>
                  <SelectItem value="require">require</SelectItem>
                  <SelectItem value="verify-full">verify-full</SelectItem>
                  <SelectItem value="skip-verify">skip-verify (MySQL)</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <!-- SSH Tunnel Section -->
          <div class="rounded-lg border border-border bg-[#060A14]/70 p-3 space-y-3">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <Lock class="w-3.5 h-3.5 text-amber-400" />
                <span class="text-xs font-bold font-mono">SSH Tunnel (Bastion Jump Host)</span>
              </div>
              <Switch v-model="form.sshEnabled" data-testid="db-conn-ssh-switch" />
            </div>

            <div v-if="form.sshEnabled" class="space-y-3 pt-1 border-t border-border/60">
              <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5">
                <div class="sm:col-span-6 space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground block">SSH Host</label>
                  <input
                    v-model="form.sshHost"
                    data-testid="db-conn-ssh-host-input"
                    type="text"
                    placeholder="bastion.company.com"
                    class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                  />
                </div>
                <div class="sm:col-span-2 space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground block">SSH Port</label>
                  <input
                    v-model.number="form.sshPort"
                    data-testid="db-conn-ssh-port-input"
                    type="number"
                    min="1"
                    max="65535"
                    class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                  />
                </div>
                <div class="sm:col-span-4 space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground block">SSH User</label>
                  <input
                    v-model="form.sshUser"
                    data-testid="db-conn-ssh-user-input"
                    type="text"
                    placeholder="ubuntu"
                    class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                  />
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
                <div class="space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground block">Auth Method</label>
                  <Select
                    :model-value="form.sshAuthType"
                    @update:model-value="(val) => { form.sshAuthType = String(val ?? 'private_key'); }"
                  >
                    <SelectTrigger
                      data-testid="db-conn-ssh-auth-select"
                      class="w-full h-8 font-mono text-xs"
                    >
                      <SelectValue placeholder="Auth Method" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="private_key">Private Key</SelectItem>
                      <SelectItem value="password">Password</SelectItem>
                      <SelectItem value="agent">SSH Agent</SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                <template v-if="form.sshAuthType === 'private_key'">
                  <div class="space-y-1">
                    <label class="text-[11px] font-mono text-muted-foreground block">Private Key Path</label>
                    <input
                      v-model="form.sshPrivateKeyPath"
                      data-testid="db-conn-ssh-keypath-input"
                      type="text"
                      placeholder="~/.ssh/id_ed25519"
                      class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                    />
                  </div>
                  <div class="space-y-1">
                    <label class="text-[11px] font-mono text-muted-foreground block">Key Passphrase</label>
                    <PasswordInput
                      v-model="form.sshPassphrase"
                      data-testid="db-conn-ssh-passphrase-input"
                      placeholder="Optional"
                    />
                  </div>
                </template>

                <div v-else-if="form.sshAuthType === 'password'" class="sm:col-span-2 space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground block">SSH Password</label>
                  <PasswordInput
                    v-model="form.sshPassword"
                    data-testid="db-conn-ssh-password-input"
                  />
                </div>
              </div>

              <div class="flex flex-wrap items-center justify-between gap-2 pt-0.5">
                <label class="inline-flex items-center gap-2 text-[11px] font-mono text-muted-foreground cursor-pointer">
                  <Switch v-model="form.sshStrictHostKey" />
                  <span>Verify ~/.ssh/known_hosts strictly</span>
                </label>

                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  data-testid="db-test-ssh-btn"
                  :disabled="sshTesting || testing"
                  class="h-7 px-2.5 border-amber-500/40 bg-amber-500/10 text-amber-300 hover:bg-amber-500/20 font-mono text-[11px] cursor-pointer"
                  @click="handleTestSSHTunnel"
                >
                  <Loader2 v-if="sshTesting" class="w-3 h-3 mr-1.5 animate-spin" />
                  <Lock v-else class="w-3 h-3 mr-1.5" />
                  {{ sshTesting ? "Testing SSH..." : "Test SSH Tunnel" }}
                </Button>
              </div>

              <!-- SSH Tunnel Testing Progress -->
              <div
                v-if="sshTesting"
                data-testid="db-ssh-test-connecting"
                class="rounded-md border border-amber-500/30 bg-amber-500/10 px-2.5 py-1.5 font-mono text-[11px] text-amber-300 flex items-center gap-2"
              >
                <Loader2 class="w-3 h-3 shrink-0 animate-spin" />
                <span class="truncate">
                  Testing SSH {{ form.sshHost || "..." }}:{{ form.sshPort || 22 }}... (timeout 20s)
                </span>
              </div>

              <!-- Isolated SSH Tunnel Feedback -->
              <div
                v-if="sshTestResult"
                data-testid="db-ssh-test-result"
                :class="[
                  'rounded-md border px-2.5 py-2 font-mono text-[11px] space-y-2',
                  sshTestResult.connected
                    ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-300'
                    : 'border-rose-500/40 bg-rose-500/10 text-rose-300'
                ]"
              >
                <div class="flex items-start gap-2">
                  <CheckCircle2 v-if="sshTestResult.connected" class="w-3.5 h-3.5 shrink-0 mt-0.5 text-emerald-400" />
                  <XCircle v-else class="w-3.5 h-3.5 shrink-0 mt-0.5 text-rose-400" />
                  <div class="min-w-0 flex-1 break-all">
                    <div class="font-bold">
                      {{
                        sshTestResult.connected
                          ? `SSH Connected (${sshTestResult.latency_ms}ms)`
                          : `SSH Config Failed (${sshTestResult.latency_ms}ms)`
                      }}
                    </div>
                    <div v-if="sshTestResult.server_version" class="text-[10px] opacity-85">
                      {{ sshTestResult.server_version }}
                    </div>
                    <div class="opacity-95 mt-0.5">
                      {{ sshTestResult.message }}
                    </div>
                  </div>
                </div>

                <!-- Interactive SSH Host Key Prompt (TOFU) -->
                <div
                  v-if="sshTestResult.host_key_prompt"
                  data-testid="db-ssh-hostkey-prompt"
                  :class="[
                    'rounded border p-2.5 space-y-2',
                    sshTestResult.host_key_prompt.mismatch
                      ? 'border-rose-500/60 bg-rose-950/50 text-rose-200'
                      : 'border-amber-500/50 bg-amber-950/30 text-amber-100'
                  ]"
                >
                  <div class="flex items-start justify-between gap-2 flex-wrap">
                    <div class="space-y-0.5 min-w-0">
                      <div class="font-bold flex items-center gap-1.5">
                        <ShieldCheck v-if="!sshTestResult.host_key_prompt.mismatch" class="w-3.5 h-3.5 text-amber-400 shrink-0" />
                        <AlertTriangle v-else class="w-3.5 h-3.5 text-rose-400 shrink-0" />
                        <span>
                          {{
                            sshTestResult.host_key_prompt.mismatch
                              ? "SECURITY WARNING: SSH Host Key Mismatch!"
                              : "Unknown SSH Host Key — Trust On First Use"
                          }}
                        </span>
                      </div>
                      <div class="text-[10px] opacity-90 break-all">
                        Host: <span class="text-foreground">{{ sshTestResult.host_key_prompt.host }}</span>
                        • Type: <span class="text-foreground">{{ sshTestResult.host_key_prompt.key_type }}</span>
                      </div>
                      <div class="text-[10px] opacity-90 break-all">
                        Fingerprint: <span class="text-amber-300 font-semibold">{{ sshTestResult.host_key_prompt.fingerprint }}</span>
                      </div>
                      <div class="text-[10px] opacity-75 break-all">
                        File: {{ sshTestResult.host_key_prompt.known_hosts_path || "~/.ssh/known_hosts" }}
                      </div>
                    </div>
                    <Button
                      v-if="!sshTestResult.host_key_prompt.mismatch"
                      type="button"
                      size="sm"
                      variant="outline"
                      data-testid="db-trust-hostkey-btn"
                      :disabled="trustingHostKey || sshTesting"
                      class="h-7 px-2.5 border-amber-400/50 bg-amber-500/20 text-amber-100 hover:bg-amber-500/30 font-mono text-[11px] cursor-pointer shrink-0"
                      @click="handleTrustHostKey(sshTestResult.host_key_prompt, 'ssh')"
                    >
                      <Loader2 v-if="trustingHostKey" class="w-3 h-3 mr-1 animate-spin" />
                      <ShieldCheck v-else class="w-3 h-3 mr-1" />
                      {{ trustingHostKey ? "Trusting..." : "Trust & Add to known_hosts & Retest" }}
                    </Button>
                  </div>
                  <div v-if="sshTestResult.host_key_prompt.mismatch" class="text-[10px] text-rose-300">
                    The server key differs from your known_hosts entry. Verify it with your sysadmin and run
                    <code>ssh-keygen -R "{{ sshTestResult.host_key_prompt.host }}"</code> before retrying.
                  </div>
                </div>

                <div
                  v-if="sshTestResult.logs && sshTestResult.logs.length > 0"
                  data-testid="db-ssh-test-logs"
                  class="rounded bg-[#060A14] border border-border/80 p-2 max-h-36 overflow-y-auto space-y-0.5 text-[11px] font-mono text-slate-300"
                >
                  <div class="flex items-center justify-between gap-2 pb-1 mb-1 border-b border-border/60 text-[10px] text-muted-foreground">
                    <span class="flex items-center gap-1 uppercase tracking-wider">
                      <Terminal class="w-3 h-3" />
                      SSH Tunnel Logs
                    </span>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 text-[10px] hover:text-foreground cursor-pointer"
                      @click="copySSHTestLogs"
                    >
                      <Copy class="w-3 h-3" />
                      Copy
                    </button>
                  </div>
                  <div
                    v-for="(line, idx) in sshTestResult.logs"
                    :key="idx"
                    :class="[
                      'break-all leading-relaxed',
                      line.includes('[error]') ? 'text-rose-300' : line.includes('[warn]') ? 'text-amber-300' : 'text-slate-300'
                    ]"
                  >
                    {{ line }}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- Read-Only Safety Toggle -->
        <label class="flex items-center justify-between rounded-md bg-[#060A14] border border-border px-3 py-2 text-xs font-mono cursor-pointer">
          <div>
            <span class="font-semibold text-foreground block">Read-Only Mode</span>
            <span class="text-[11px] text-muted-foreground">Blocks INSERT, UPDATE, DELETE, DDL &amp; DB Import on this connection</span>
          </div>
          <Switch v-model="form.readOnly" />
        </label>

        <!-- Connecting Indicator -->
        <div
          v-if="testing"
          data-testid="db-test-connecting"
          class="rounded-md border border-primary/30 bg-primary/10 px-3 py-2 font-mono text-xs text-primary flex items-center gap-2"
        >
          <Loader2 class="w-3.5 h-3.5 shrink-0 animate-spin" />
          <span class="truncate">
            {{
              form.sshEnabled && form.driver !== "sqlite"
                ? `Connecting via SSH ${form.sshHost || "..."}:${form.sshPort || 22} -> ${form.host || "127.0.0.1"}:${form.port}... (timeout 25s)`
                : `Connecting to ${form.driver === "sqlite" ? form.filePath || "sqlite" : `${form.host || "127.0.0.1"}:${form.port}`}... (timeout 25s)`
            }}
          </span>
        </div>

        <!-- Test Connection Feedback -->
        <div
          v-if="testResult"
          data-testid="db-test-result"
          :class="[
            'rounded-md border px-3 py-2 font-mono text-xs space-y-2',
            testResult.connected
              ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-300'
              : 'border-rose-500/40 bg-rose-500/10 text-rose-300'
          ]"
        >
          <div class="flex items-start gap-2">
            <CheckCircle2 v-if="testResult.connected" class="w-4 h-4 shrink-0 mt-0.5 text-emerald-400" />
            <XCircle v-else class="w-4 h-4 shrink-0 mt-0.5 text-rose-400" />
            <div class="min-w-0 flex-1 break-all">
              <div class="font-bold">
                {{ testResult.connected ? `Connected (${testResult.latency_ms}ms)` : `Connection Failed (${testResult.latency_ms}ms)` }}
                <span v-if="testResult.tunnel_active" class="ml-1 text-amber-300">• SSH Tunnel</span>
              </div>
              <div class="text-[11px] opacity-90">
                {{ testResult.connected ? testResult.server_version : testResult.message }}
              </div>
            </div>
          </div>

          <!-- Interactive SSH Host Key Prompt (when testing DB connection directly with SSH enabled) -->
          <div
            v-if="testResult.host_key_prompt"
            data-testid="db-conn-hostkey-prompt"
            :class="[
              'rounded border p-2.5 space-y-2',
              testResult.host_key_prompt.mismatch
                ? 'border-rose-500/60 bg-rose-950/50 text-rose-200'
                : 'border-amber-500/50 bg-amber-950/30 text-amber-100'
            ]"
          >
            <div class="flex items-start justify-between gap-2 flex-wrap">
              <div class="space-y-0.5 min-w-0">
                <div class="font-bold flex items-center gap-1.5">
                  <ShieldCheck v-if="!testResult.host_key_prompt.mismatch" class="w-3.5 h-3.5 text-amber-400 shrink-0" />
                  <AlertTriangle v-else class="w-3.5 h-3.5 text-rose-400 shrink-0" />
                  <span>
                    {{
                      testResult.host_key_prompt.mismatch
                        ? "SECURITY WARNING: SSH Host Key Mismatch!"
                        : "Unknown SSH Host Key — Trust On First Use"
                    }}
                  </span>
                </div>
                <div class="text-[10px] opacity-90 break-all">
                  Host: <span class="text-foreground">{{ testResult.host_key_prompt.host }}</span>
                  • Type: <span class="text-foreground">{{ testResult.host_key_prompt.key_type }}</span>
                </div>
                <div class="text-[10px] opacity-90 break-all">
                  Fingerprint: <span class="text-amber-300 font-semibold">{{ testResult.host_key_prompt.fingerprint }}</span>
                </div>
              </div>
              <Button
                v-if="!testResult.host_key_prompt.mismatch"
                type="button"
                size="sm"
                variant="outline"
                data-testid="db-conn-trust-hostkey-btn"
                :disabled="trustingHostKey || testing"
                class="h-7 px-2.5 border-amber-400/50 bg-amber-500/20 text-amber-100 hover:bg-amber-500/30 font-mono text-[11px] cursor-pointer shrink-0"
                @click="handleTrustHostKey(testResult.host_key_prompt, 'db')"
              >
                <Loader2 v-if="trustingHostKey" class="w-3 h-3 mr-1 animate-spin" />
                <ShieldCheck v-else class="w-3 h-3 mr-1" />
                {{ trustingHostKey ? "Trusting..." : "Trust & Add to known_hosts & Retest" }}
              </Button>
            </div>
            <div v-if="testResult.host_key_prompt.mismatch" class="text-[10px] text-rose-300">
              The server key differs from your known_hosts entry. Verify it and run
              <code>ssh-keygen -R "{{ testResult.host_key_prompt.host }}"</code> before retrying.
            </div>
          </div>

          <div
            v-if="testResult.logs && testResult.logs.length > 0"
            data-testid="db-test-logs"
            class="rounded bg-[#060A14] border border-border/80 p-2 max-h-40 overflow-y-auto space-y-0.5 text-[11px] font-mono text-slate-300"
          >
            <div class="flex items-center justify-between gap-2 pb-1 mb-1 border-b border-border/60 text-[10px] text-muted-foreground">
              <span class="flex items-center gap-1 uppercase tracking-wider">
                <Terminal class="w-3 h-3" />
                Connection Logs
              </span>
              <button
                type="button"
                class="inline-flex items-center gap-1 text-[10px] hover:text-foreground cursor-pointer"
                @click="copyTestLogs"
              >
                <Copy class="w-3 h-3" />
                Copy
              </button>
            </div>
            <div
              v-for="(line, idx) in testResult.logs"
              :key="idx"
              :class="[
                'break-all leading-relaxed',
                line.includes('[error]') ? 'text-rose-300' : line.includes('[warn]') ? 'text-amber-300' : 'text-slate-300'
              ]"
            >
              {{ line }}
            </div>
          </div>
        </div>

        <DialogFooter class="pt-2 flex flex-row items-center justify-between gap-2 sm:justify-between">
          <Button
            type="button"
            variant="outline"
            data-testid="db-test-connection-btn"
            :disabled="testing"
            class="border-primary/40 text-primary hover:bg-primary/10 font-mono text-xs cursor-pointer"
            @click="handleTestConnection"
          >
            <Loader2 v-if="testing" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
            <PlugZap v-else class="w-3.5 h-3.5 mr-1.5" />
            {{ testing ? "Testing..." : "Test Connection" }}
          </Button>

          <div class="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              class="border-border font-mono text-xs cursor-pointer"
              @click="emit('update:open', false)"
            >
              Cancel
            </Button>
            <Button
              type="submit"
              data-testid="db-save-connection-btn"
              :disabled="saving"
              class="bg-primary text-primary-foreground hover:bg-primary/90 text-xs font-semibold cursor-pointer"
            >
              {{ saving ? "Saving..." : form.id ? "Save Changes" : "Save Connection" }}
            </Button>
          </div>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
