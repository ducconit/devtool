<script setup lang="ts">
import { ref, watch, onMounted } from "vue";
import { Copy, Server, Terminal, TerminalSquare, Plus, Trash2, Activity, Loader2, Upload, Download, KeyRound, Lock, Zap } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { PasswordInput } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";
import { useSshTerminalStore } from "@/composables/useSshTerminalStore";
import ImportServersDialog from "./ImportServersDialog.vue";
import ExportServersDialog from "./ExportServersDialog.vue";
import SshTerminalWorkspace from "./SshTerminalWorkspace.vue";
import {
  ListServers,
  CreateServer,
  PingServer,
  DeleteServer,
  RevealServerPassword,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type { ServerExportResult, ServerImportResult, ServerItem } from "../../../bindings/devtool/internal/domain/models";

const { activeProject, recordAuditLog } = useWorkspaceStore();
const terminalStore = useSshTerminalStore();

const servers = ref<ServerItem[]>([]);
const loading = ref(false);
const showAddForm = ref(false);
const importDialogOpen = ref(false);
const exportDialogOpen = ref(false);
const saving = ref(false);
const pingingId = ref<string | null>(null);
const copyingPasswordId = ref<string | null>(null);
const pingMessages = ref<Record<string, string>>({});

const form = ref({
  name: "",
  host: "",
  port: 22,
  user: "ubuntu",
  authType: "ssh_key",
  keyPath: "~/.ssh/id_ed25519",
  password: "",
  tags: "",
});

async function loadServers() {
  loading.value = true;
  try {
    const res = await ListServers();
    servers.value = Array.isArray(res) ? res : [];
  } catch {
    servers.value = [];
  } finally {
    loading.value = false;
  }
}

async function copySshCommand(user: string, host: string, port: number) {
  const cmd = port === 22 ? `ssh ${user}@${host}` : `ssh -p ${port} ${user}@${host}`;
  try {
    await navigator.clipboard.writeText(cmd);
    toast.success(`Copied: ${cmd}`);
  } catch {
    toast.info(cmd);
  }
}

async function handleCopyPassword(srv: ServerItem) {
  copyingPasswordId.value = srv.id;
  try {
    const plain = await RevealServerPassword(srv.id);
    if (!plain) {
      toast.info("No password saved for this host");
      return;
    }
    try {
      await navigator.clipboard.writeText(plain);
      toast.success(`Copied SSH password for "${srv.name}"`);
    } catch {
      toast.success(`Decrypted SSH password for "${srv.name}" (clipboard unavailable)`);
    }
    recordAuditLog({
      category: "vps",
      severity: "info",
      action: "vps.password_copy",
      target: srv.name,
      summary: `Copied encrypted SSH password for ${srv.user}@${srv.host}`,
    });
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to decrypt SSH password");
  } finally {
    copyingPasswordId.value = null;
  }
}

async function handleCreateServer() {
  if (!form.value.name.trim() || !form.value.host.trim()) {
    toast.error("Server name and host are required");
    return;
  }
  saving.value = true;
  try {
    const now = new Date().toISOString();
    const keyPath = form.value.authType === "ssh_key" ? form.value.keyPath.trim() : "";
    const created = await CreateServer({
      id: "",
      name: form.value.name.trim(),
      host: form.value.host.trim(),
      port: Number(form.value.port) || 22,
      user: form.value.user.trim() || "root",
      auth_type: form.value.authType,
      key_path: keyPath,
      password: form.value.authType === "password" ? form.value.password : "",
      has_password: false,
      status: "unknown",
      tags: form.value.tags.trim(),
      created_at: now,
      updated_at: now,
    });
    if (created) {
      servers.value = [created, ...servers.value];
    } else {
      await loadServers();
    }
    const createdHost = `${form.value.user.trim() || "root"}@${form.value.host.trim()}:${Number(form.value.port) || 22}`;
    recordAuditLog({
      category: "vps",
      severity: "success",
      action: "vps.create",
      target: form.value.name.trim(),
      summary: `Saved SSH host ${createdHost}`,
    });
    form.value = { name: "", host: "", port: 22, user: "ubuntu", authType: "ssh_key", keyPath: "~/.ssh/id_ed25519", password: "", tags: "" };
    showAddForm.value = false;
    toast.success("Saved SSH host");
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to save SSH host");
  } finally {
    saving.value = false;
  }
}

async function handlePing(srv: ServerItem) {
  pingingId.value = srv.id;
  try {
    const result = await PingServer(srv.id);
    pingMessages.value = { ...pingMessages.value, [srv.id]: result };
    toast.info(`${srv.name}: ${result}`);
    recordAuditLog({
      category: "vps",
      severity: "info",
      action: "vps.ping",
      target: srv.name,
      summary: result,
      detail: `${srv.host}:${srv.port}`,
    });
    await loadServers();
  } catch (err) {
    const msg = err instanceof Error ? err.message : "Ping failed";
    pingMessages.value = { ...pingMessages.value, [srv.id]: msg };
    toast.error(msg);
  } finally {
    pingingId.value = null;
  }
}

async function handleDelete(srv: ServerItem) {
  try {
    await DeleteServer(srv.id);
    servers.value = servers.value.filter((s) => s.id !== srv.id);
    toast.success(`Removed SSH host "${srv.name}"`);
    recordAuditLog({
      category: "vps",
      severity: "warn",
      action: "vps.delete",
      target: srv.name,
      summary: `Removed SSH host ${srv.host}:${srv.port}`,
    });
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to remove SSH host");
  }
}

async function handleImportedServers(result: ServerImportResult) {
  await loadServers();
  const count = result?.imported_count ?? 0;
  const skipped = result?.skipped_count ?? 0;
  if (count > 0) {
    toast.success(
      skipped > 0
        ? `Đã import ${count} SSH hosts (bỏ qua ${skipped} host trùng/lỗi)`
        : `Đã import ${count} SSH hosts`,
    );
  } else {
    toast.info(`Không có SSH host mới được import (đã bỏ qua ${skipped})`);
  }
  recordAuditLog({
    category: "vps",
    severity: count > 0 ? "success" : "info",
    action: "vps.import",
    target: `${count} SSH hosts`,
    summary: `Imported ${count} SSH hosts (${skipped} skipped)`,
  });
}

function handleExportedServers(result: ServerExportResult) {
  recordAuditLog({
    category: "vps",
    severity: "info",
    action: "vps.export",
    target: result.filename,
    summary: `Exported ${result.server_count} SSH hosts (${result.format})`,
  });
}

onMounted(() => {
  void loadServers();
});

watch(
  () => terminalStore.passwordSavedRevision.value,
  () => {
    void loadServers();
  },
);
</script>

<template>
  <div data-testid="project-vps-view" class="max-w-6xl mx-auto w-full space-y-4">
    <Card class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-4">
        <div>
          <CardTitle class="text-base flex items-center gap-2">
            <Server class="w-4 h-4 text-primary" />
            SSH Hosts &amp; VPS — {{ activeProject?.name || "Workstation" }}
          </CardTitle>
          <CardDescription class="text-xs font-mono">
            Real SSH targets stored in ~/.devtool/devtool.db with live TCP probe
          </CardDescription>
        </div>

        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <!-- Hosts / Terminal Segmented Switcher -->
          <div class="inline-flex items-center rounded-lg border border-border bg-[#060A14] p-0.5 mr-1">
            <button
              type="button"
              data-testid="vps-mode-hosts"
              :class="[
                'h-7 px-2.5 rounded-md text-xs font-mono transition-colors cursor-pointer',
                terminalStore.viewMode.value === 'hosts'
                  ? 'bg-primary text-primary-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
              @click="terminalStore.setViewMode('hosts')"
            >
              Hosts
            </button>
            <button
              type="button"
              data-testid="vps-mode-terminal"
              :class="[
                'h-7 px-2.5 rounded-md text-xs font-mono inline-flex items-center gap-1.5 transition-colors cursor-pointer',
                terminalStore.viewMode.value === 'terminal'
                  ? 'bg-primary text-primary-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
              @click="terminalStore.setViewMode('terminal')"
            >
              <TerminalSquare class="w-3.5 h-3.5" />
              <span>Terminal</span>
              <span
                v-if="terminalStore.totalPaneCount.value > 0"
                :class="[
                  'px-1 rounded text-[10px]',
                  terminalStore.viewMode.value === 'terminal'
                    ? 'bg-black/20 text-primary-foreground'
                    : 'bg-primary/15 text-primary'
                ]"
              >
                {{ terminalStore.totalPaneCount.value }}
              </span>
            </button>
          </div>

          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="vps-open-snippets-btn"
            title="Mở bảng Snippets chèn lệnh nhanh & đo hiệu năng VPS"
            class="h-8 px-2.5 text-xs font-mono border-primary/40 text-primary hover:bg-primary/10 cursor-pointer"
            @click="terminalStore.openSnippetsForPane()"
          >
            <Zap class="w-3.5 h-3.5 mr-1.5" />
            Snippets
          </Button>

          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="vps-import-btn"
            class="h-8 px-3 text-xs font-mono border-border hover:border-primary/40 hover:text-primary cursor-pointer"
            @click="importDialogOpen = true"
          >
            <Upload class="w-3.5 h-3.5 mr-1.5" />
            Import
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="vps-export-btn"
            :disabled="servers.length === 0"
            class="h-8 px-3 text-xs font-mono border-border hover:border-primary/40 hover:text-primary cursor-pointer"
            @click="exportDialogOpen = true"
          >
            <Download class="w-3.5 h-3.5 mr-1.5" />
            Export
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="vps-add-btn"
            class="h-8 px-3 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
            @click="showAddForm = !showAddForm; terminalStore.setViewMode('hosts')"
          >
            <Plus class="w-3.5 h-3.5 mr-1" />
            {{ showAddForm ? "Cancel" : "Add SSH Host" }}
          </Button>
        </div>
      </CardHeader>

      <CardContent v-if="terminalStore.viewMode.value === 'terminal'" class="p-4">
        <SshTerminalWorkspace :servers="servers" />
      </CardContent>

      <CardContent v-else class="p-5 space-y-3">
        <!-- Add Server Form -->
        <form
          v-if="showAddForm"
          class="p-4 rounded-xl bg-[#060A14] border border-primary/30 space-y-3"
          @submit.prevent="handleCreateServer"
        >
          <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5">
            <div class="sm:col-span-4 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Name</label>
              <input
                v-model="form.name"
                data-testid="vps-form-name"
                type="text"
                placeholder="prod-bastion"
                class="w-full h-8 px-2.5 rounded-md bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
            <div class="sm:col-span-4 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Host / IP</label>
              <input
                v-model="form.host"
                data-testid="vps-form-host"
                type="text"
                placeholder="203.0.113.10"
                class="w-full h-8 px-2.5 rounded-md bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
            <div class="sm:col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Port</label>
              <input
                v-model.number="form.port"
                data-testid="vps-form-port"
                type="number"
                min="1"
                max="65535"
                class="w-full h-8 px-2.5 rounded-md bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
            <div class="sm:col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">User</label>
              <input
                v-model="form.user"
                data-testid="vps-form-user"
                type="text"
                class="w-full h-8 px-2.5 rounded-md bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5 items-end">
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Auth</label>
              <Select v-model="form.authType">
                <SelectTrigger data-testid="vps-form-auth-select" class="w-full h-8 font-mono text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ssh_key">ssh_key</SelectItem>
                  <SelectItem value="password">password</SelectItem>
                  <SelectItem value="agent">agent</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div v-if="form.authType === 'ssh_key'" class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Key Path</label>
              <input
                v-model="form.keyPath"
                data-testid="vps-form-key-path"
                type="text"
                placeholder="~/.ssh/id_ed25519"
                class="w-full h-8 px-2.5 rounded-md bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
            <div v-else-if="form.authType === 'password'" class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground flex items-center gap-1">
                <Lock class="w-3 h-3 text-emerald-400" />
                <span>Password (AES-256-GCM)</span>
              </label>
              <PasswordInput
                v-model="form.password"
                data-testid="vps-form-password"
                autocomplete="new-password"
                placeholder="Optional SSH password (encrypted locally)"
                class="bg-card"
              />
            </div>
            <div v-else class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">SSH Agent</label>
              <div
                data-testid="vps-form-auth-hint"
                class="h-8 px-2.5 rounded-md bg-card/50 border border-border/70 font-mono text-[11px] text-muted-foreground flex items-center truncate"
              >
                Sử dụng SSH Agent (ssh-agent) hiện có trên máy
              </div>
            </div>
            <div class="flex justify-end">
              <Button
                type="submit"
                size="sm"
                data-testid="vps-form-save-btn"
                :disabled="saving"
                class="h-8 px-4 bg-primary text-primary-foreground hover:bg-primary/90 font-semibold text-xs cursor-pointer"
              >
                {{ saving ? "Saving..." : "Save Host" }}
              </Button>
            </div>
          </div>
        </form>

        <div
          v-if="loading"
          class="p-6 rounded-xl bg-[#060A14]/60 border border-border text-xs text-muted-foreground text-center font-mono"
        >
          Loading SSH hosts...
        </div>

        <div
          v-else-if="servers.length === 0"
          class="p-6 rounded-xl bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
        >
          No SSH hosts saved yet. Click "Add SSH Host" to register a server.
        </div>

        <div
          v-for="srv in servers"
          :key="srv.id"
          class="p-4 rounded-xl bg-[#060A14]/75 border border-border hover:border-primary/30 transition-colors flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <div class="space-y-1 min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span
                :class="[
                  'w-2.5 h-2.5 rounded-full shrink-0',
                  srv.status === 'online' ? 'bg-emerald-400' : srv.status === 'offline' ? 'bg-rose-400' : 'bg-slate-500'
                ]"
              ></span>
              <span class="text-sm font-semibold text-foreground">{{ srv.name }}</span>
              <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground uppercase">
                {{ srv.status || "unknown" }}
              </Badge>
              <Badge variant="outline" class="font-mono text-[10px] border-border text-primary">
                {{ srv.auth_type }}
              </Badge>
              <Badge
                v-if="srv.has_password"
                :data-testid="`vps-password-badge-${srv.id}`"
                variant="outline"
                class="font-mono text-[10px] border-emerald-500/40 bg-emerald-500/10 text-emerald-300"
              >
                <Lock class="w-2.5 h-2.5 mr-1" />
                Encrypted
              </Badge>
              <Badge
                v-for="tag in (srv.tags || '').split(',').map((t) => t.trim()).filter(Boolean)"
                :key="tag"
                variant="outline"
                class="font-mono text-[10px] border-primary/30 bg-primary/10 text-primary/90"
              >
                {{ tag }}
              </Badge>
            </div>
            <div class="font-mono text-xs text-muted-foreground pl-4">
              ssh {{ srv.user }}@{{ srv.host }}:{{ srv.port }}
              <span v-if="pingMessages[srv.id]" class="ml-2 text-slate-300">• {{ pingMessages[srv.id] }}</span>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="default"
              :data-testid="`vps-connect-btn-${srv.id}`"
              class="h-8 px-3 text-xs font-mono bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
              @click="terminalStore.openServerInNewTab(srv)"
            >
              <TerminalSquare class="w-3.5 h-3.5 mr-1.5" />
              Connect SSH
            </Button>
            <Button
              type="button"
              size="sm"
              variant="outline"
              :disabled="pingingId === srv.id"
              class="h-8 px-3 text-xs font-mono border-border cursor-pointer"
              @click="handlePing(srv)"
            >
              <Loader2 v-if="pingingId === srv.id" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
              <Activity v-else class="w-3.5 h-3.5 mr-1.5 text-primary" />
              {{ pingingId === srv.id ? "Pinging..." : "Ping TCP" }}
            </Button>
            <Button
              v-if="srv.has_password"
              type="button"
              size="sm"
              variant="outline"
              :data-testid="`vps-copy-password-btn-${srv.id}`"
              :disabled="copyingPasswordId === srv.id"
              class="h-8 px-3 text-xs font-mono border-emerald-500/40 text-emerald-300 hover:bg-emerald-500/10 cursor-pointer"
              @click="handleCopyPassword(srv)"
            >
              <Loader2 v-if="copyingPasswordId === srv.id" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
              <KeyRound v-else class="w-3.5 h-3.5 mr-1.5" />
              Copy Pass
            </Button>
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="h-8 px-3 text-xs font-mono border-border cursor-pointer"
              @click="copySshCommand(srv.user, srv.host, srv.port)"
            >
              <Terminal class="w-3.5 h-3.5 mr-1.5 text-primary" />
              Copy SSH
              <Copy class="w-3 h-3 ml-1.5 text-muted-foreground" />
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              class="h-8 w-8 p-0 text-muted-foreground hover:text-rose-300 cursor-pointer"
              title="Delete SSH Host"
              @click="handleDelete(srv)"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>

    <ImportServersDialog
      v-model:open="importDialogOpen"
      @imported="handleImportedServers"
    />

    <ExportServersDialog
      v-model:open="exportDialogOpen"
      :servers="servers"
      @exported="handleExportedServers"
    />
  </div>
</template>
