<script setup lang="ts">
import { ref, computed, watch } from "vue";
import {
  ScrollText,
  RefreshCw,
  Copy,
  Layers,
  Activity,
  Download,
  Trash2,
  Search,
  ShieldCheck,
  AlertTriangle,
  Info,
  XCircle,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { ListNotifications } from "../../../bindings/devtool/internal/bridge/devtoolservice";
import {
  useWorkspaceStore,
  type AuditLogCategory,
  type AuditLogSeverity,
} from "@/composables/useWorkspaceStore";

const {
  activeProject,
  globalServices,
  auditLogs,
  refreshGlobalServiceLogs,
  recordAuditLog,
  clearAuditLogs,
} = useWorkspaceStore();

const activeSubTab = ref<"audit" | "containers">("audit");

// --- Activity & Audit Log State ---
const auditSearch = ref("");
const auditCategoryFilter = ref<"ALL" | AuditLogCategory>("ALL");
const auditSeverityFilter = ref<"ALL" | AuditLogSeverity>("ALL");
const auditScopeFilter = ref<"all" | "project">("all");
const refreshingAudit = ref(false);

const auditStats = computed(() => {
  const total = auditLogs.value.length;
  let infoOrSuccess = 0;
  let warnOrError = 0;
  for (const item of auditLogs.value) {
    if (item.severity === "warn" || item.severity === "error") {
      warnOrError += 1;
    } else {
      infoOrSuccess += 1;
    }
  }
  return { total, infoOrSuccess, warnOrError };
});

const filteredAuditLogs = computed(() => {
  const q = auditSearch.value.trim().toLowerCase();
  const curProjId = activeProject.value?.id;
  return auditLogs.value.filter((entry) => {
    if (auditScopeFilter.value === "project" && curProjId && entry.projectId !== curProjId) {
      return false;
    }
    if (auditCategoryFilter.value !== "ALL" && entry.category !== auditCategoryFilter.value) {
      return false;
    }
    if (auditSeverityFilter.value !== "ALL" && entry.severity !== auditSeverityFilter.value) {
      return false;
    }
    if (!q) return true;
    const hay = `${entry.action} ${entry.target} ${entry.summary} ${entry.detail || ""} ${entry.category}`.toLowerCase();
    return hay.includes(q);
  });
});

async function refreshAuditFromBackend() {
  refreshingAudit.value = true;
  try {
    const notifs = await ListNotifications(100, false);
    if (Array.isArray(notifs)) {
      for (const n of notifs) {
        if (!n) continue;
        recordAuditLog({
          id: n.id ? `notif-${n.id}` : undefined,
          timestamp: n.created_at || undefined,
          category: n.category === "server" ? "vps" : "system",
          severity:
            n.level === "error"
              ? "error"
              : n.level === "warning"
                ? "warn"
                : n.level === "success"
                  ? "success"
                  : "info",
          action: `system.${n.category || "notification"}`,
          target: n.title || "System",
          summary: n.message || n.title || "Notification",
        });
      }
    }
  } catch {
    // Standalone preview mode operates strictly on local audit entries
  } finally {
    refreshingAudit.value = false;
  }
}

function handleExportAuditJson() {
  if (filteredAuditLogs.value.length === 0) return;
  const blob = new Blob([JSON.stringify(filteredAuditLogs.value, null, 2)], {
    type: "application/json",
  });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = "devtool-audit-log.json";
  a.click();
  URL.revokeObjectURL(url);
  toast.success("Exported devtool-audit-log.json");
}

async function copyAuditLogs() {
  if (filteredAuditLogs.value.length === 0) return;
  const text = filteredAuditLogs.value
    .map((e) => `${e.timestamp} [${e.severity.toUpperCase()}] [${e.category}] ${e.action} (${e.target}) — ${e.summary}${e.detail ? ` | ${e.detail}` : ""}`)
    .join("\n");
  try {
    await navigator.clipboard.writeText(text);
    toast.success("Copied activity & audit log");
  } catch {
    toast.error("Failed to copy activity & audit log");
  }
}

function handleClearAuditLogs() {
  clearAuditLogs();
  toast.success("Cleared activity & audit log");
}

// --- Container Logs State ---
const levelFilter = ref<"ALL" | "INFO" | "WARN" | "ERROR">("ALL");
const serviceFilter = ref<string>("__all__");
const refreshingContainers = ref(false);

const linkedServices = computed(() => {
  const proj = activeProject.value;
  if (!proj) return [];
  const linked = new Set(proj.linkedServiceIds ?? []);
  return globalServices.value.filter((s) => linked.has(s.id));
});

interface CombinedLogRow {
  id: string;
  serviceId: string;
  serviceName: string;
  timestamp: string;
  level: "INFO" | "WARN" | "ERROR";
  message: string;
}

const filteredContainerLogs = computed<CombinedLogRow[]>(() => {
  const out: CombinedLogRow[] = [];
  for (const svc of linkedServices.value) {
    if (serviceFilter.value !== "__all__" && svc.id !== serviceFilter.value) {
      continue;
    }
    for (let i = 0; i < svc.logs.length; i++) {
      const entry = svc.logs[i];
      if (levelFilter.value !== "ALL" && entry.level !== levelFilter.value) {
        continue;
      }
      out.push({
        id: `${svc.id}-${i}-${entry.timestamp}`,
        serviceId: svc.id,
        serviceName: svc.name,
        timestamp: entry.timestamp,
        level: entry.level,
        message: entry.message,
      });
    }
  }
  return out;
});

async function refreshLinkedLogs() {
  if (linkedServices.value.length === 0) return;
  refreshingContainers.value = true;
  try {
    await Promise.all(linkedServices.value.map((s) => refreshGlobalServiceLogs(s.id, 100)));
  } finally {
    refreshingContainers.value = false;
  }
}

async function copyContainerLogs() {
  if (filteredContainerLogs.value.length === 0) return;
  const text = filteredContainerLogs.value
    .map((l) => `${l.timestamp} [${l.level}] ${l.serviceName}: ${l.message}`)
    .join("\n");
  try {
    await navigator.clipboard.writeText(text);
    toast.success("Copied container logs");
  } catch {
    toast.error("Failed to copy logs");
  }
}

watch(
  () => [activeProject.value?.id, linkedServices.value.map((s) => s.id).join(",")] as const,
  () => {
    serviceFilter.value = "__all__";
    if (!activeProject.value) {
      auditScopeFilter.value = "all";
    }
    void refreshLinkedLogs();
  },
  { immediate: true },
);
</script>

<template>
  <div data-testid="project-logs-view" class="max-w-6xl mx-auto w-full space-y-4">
    <!-- Sub-tab Switcher & Summary -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex items-center gap-1 p-1 rounded-lg bg-[#060A14] border border-border">
        <button
          type="button"
          data-testid="audit-log-tab"
          :class="[
            'px-3 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 transition-colors cursor-pointer',
            activeSubTab === 'audit'
              ? 'bg-primary text-primary-foreground font-semibold'
              : 'text-muted-foreground hover:text-foreground'
          ]"
          @click="activeSubTab = 'audit'"
        >
          <Activity class="w-3.5 h-3.5" />
          <span>Activity &amp; Audit Log</span>
          <Badge variant="outline" class="font-mono text-[10px] border-current/30 ml-0.5">
            {{ auditLogs.length }}
          </Badge>
        </button>

        <button
          type="button"
          data-testid="container-logs-tab"
          :class="[
            'px-3 py-1.5 rounded-md text-xs font-medium flex items-center gap-1.5 transition-colors cursor-pointer',
            activeSubTab === 'containers'
              ? 'bg-primary text-primary-foreground font-semibold'
              : 'text-muted-foreground hover:text-foreground'
          ]"
          @click="activeSubTab = 'containers'"
        >
          <ScrollText class="w-3.5 h-3.5" />
          <span>Container Logs</span>
          <Badge variant="outline" class="font-mono text-[10px] border-current/30 ml-0.5">
            {{ filteredContainerLogs.length }}
          </Badge>
        </button>
      </div>

      <div v-if="activeSubTab === 'audit'" class="flex items-center gap-2 font-mono text-[11px]">
        <span class="px-2.5 py-1 rounded-md bg-[#0B1120] border border-border text-muted-foreground">
          Total: <strong class="text-foreground">{{ auditStats.total }}</strong>
        </span>
        <span class="px-2.5 py-1 rounded-md bg-[#0B1120] border border-border text-emerald-400">
          Info/OK: <strong>{{ auditStats.infoOrSuccess }}</strong>
        </span>
        <span class="px-2.5 py-1 rounded-md bg-[#0B1120] border border-border text-amber-400">
          Warn/Err: <strong>{{ auditStats.warnOrError }}</strong>
        </span>
      </div>
    </div>

    <!-- TAB 1: ACTIVITY & AUDIT LOG -->
    <Card v-if="activeSubTab === 'audit'" class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 space-y-3">
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <CardTitle class="text-base flex items-center gap-2">
              <Activity class="w-4 h-4 text-primary" />
              Workstation Activity &amp; Audit Log
            </CardTitle>
            <CardDescription class="text-xs font-mono">
              Chronological trail of project, container service, database, SSH/VPS, and system actions
            </CardDescription>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              size="sm"
              variant="outline"
              :disabled="refreshingAudit"
              class="h-8 text-xs font-mono border-border cursor-pointer"
              @click="refreshAuditFromBackend"
            >
              <RefreshCw :class="['w-3.5 h-3.5 mr-1.5', refreshingAudit && 'animate-spin']" />
              Refresh
            </Button>

            <Button
              type="button"
              size="sm"
              variant="outline"
              data-testid="audit-log-export-btn"
              :disabled="filteredAuditLogs.length === 0"
              class="h-8 text-xs font-mono border-border cursor-pointer"
              @click="handleExportAuditJson"
            >
              <Download class="w-3.5 h-3.5 mr-1.5" />
              Export JSON
            </Button>

            <Button
              type="button"
              size="sm"
              variant="outline"
              :disabled="filteredAuditLogs.length === 0"
              class="h-8 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
              @click="copyAuditLogs"
            >
              <Copy class="w-3.5 h-3.5 mr-1.5" />
              Copy
            </Button>

            <Button
              type="button"
              size="sm"
              variant="outline"
              data-testid="audit-log-clear-btn"
              :disabled="auditLogs.length === 0"
              class="h-8 text-xs font-mono border-rose-500/40 text-rose-400 hover:bg-rose-500/10 cursor-pointer"
              @click="handleClearAuditLogs"
            >
              <Trash2 class="w-3.5 h-3.5 mr-1.5" />
              Clear
            </Button>
          </div>
        </div>

        <!-- Audit Filters -->
        <div class="flex flex-wrap items-center gap-2">
          <div class="relative flex-1 min-w-[200px]">
            <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              v-model="auditSearch"
              data-testid="audit-log-search-input"
              type="text"
              placeholder="Search action, target, summary..."
              class="w-full h-8 pl-8 pr-3 rounded-md bg-[#060A14] border border-border text-xs font-mono text-foreground placeholder:text-muted-foreground/70 outline-none focus:border-primary/50"
            />
          </div>

          <Select v-model="auditCategoryFilter">
            <SelectTrigger size="sm" class="h-8 min-w-36 px-2.5 font-mono text-xs">
              <SelectValue placeholder="All categories" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ALL">All categories</SelectItem>
              <SelectItem value="project">Project</SelectItem>
              <SelectItem value="service">Service</SelectItem>
              <SelectItem value="database">Database</SelectItem>
              <SelectItem value="vps">VPS / SSH</SelectItem>
              <SelectItem value="system">System</SelectItem>
            </SelectContent>
          </Select>

          <div class="flex items-center rounded-lg bg-[#060A14] border border-border p-0.5">
            <button
              v-for="sev in (['ALL', 'info', 'success', 'warn', 'error'] as const)"
              :key="sev"
              type="button"
              :class="[
                'px-2 py-1 rounded-md text-[11px] font-mono uppercase transition-colors cursor-pointer',
                auditSeverityFilter === sev
                  ? 'bg-primary text-primary-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
              @click="auditSeverityFilter = sev"
            >
              {{ sev }}
            </button>
          </div>

          <div v-if="activeProject" class="flex items-center rounded-lg bg-[#060A14] border border-border p-0.5">
            <button
              type="button"
              :class="[
                'px-2.5 py-1 rounded-md text-[11px] font-mono transition-colors cursor-pointer',
                auditScopeFilter === 'all'
                  ? 'bg-primary text-primary-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
              @click="auditScopeFilter = 'all'"
            >
              All
            </button>
            <button
              type="button"
              :class="[
                'px-2.5 py-1 rounded-md text-[11px] font-mono transition-colors cursor-pointer',
                auditScopeFilter === 'project'
                  ? 'bg-primary text-primary-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
              @click="auditScopeFilter = 'project'"
            >
              {{ activeProject.name }}
            </button>
          </div>
        </div>
      </CardHeader>

      <CardContent class="p-5">
        <div
          data-testid="audit-log-list"
          class="rounded-xl bg-[#060A14] border border-border p-3 font-mono text-xs space-y-2 max-h-[500px] overflow-y-auto select-text"
        >
          <div v-if="filteredAuditLogs.length === 0" class="text-muted-foreground py-10 text-center space-y-1.5">
            <Activity class="w-5 h-5 mx-auto text-muted-foreground/70" />
            <div>
              {{ auditLogs.length === 0 ? "No activity recorded yet." : "No audit entries match current filters." }}
            </div>
            <div class="text-[11px]">
              Operations across projects, containers, databases, and SSH hosts appear here automatically.
            </div>
          </div>

          <div
            v-for="entry in filteredAuditLogs"
            :key="entry.id"
            class="rounded-lg bg-[#0B1120]/70 border border-border/70 px-3 py-2 flex flex-col sm:flex-row sm:items-start justify-between gap-2"
          >
            <div class="flex items-start gap-2.5 min-w-0">
              <component
                :is="
                  entry.severity === 'error'
                    ? XCircle
                    : entry.severity === 'warn'
                      ? AlertTriangle
                      : entry.severity === 'success'
                        ? ShieldCheck
                        : Info
                "
                :class="[
                  'w-3.5 h-3.5 mt-0.5 shrink-0',
                  entry.severity === 'error'
                    ? 'text-rose-400'
                    : entry.severity === 'warn'
                      ? 'text-amber-400'
                      : entry.severity === 'success'
                        ? 'text-emerald-400'
                        : 'text-primary'
                ]"
              />

              <div class="min-w-0 space-y-1">
                <div class="flex flex-wrap items-center gap-1.5">
                  <Badge variant="outline" class="text-[10px] uppercase border-border text-muted-foreground">
                    {{ entry.category }}
                  </Badge>
                  <span class="px-1.5 py-0.5 rounded bg-primary/10 border border-primary/25 text-primary text-[11px] font-semibold">
                    {{ entry.action }}
                  </span>
                  <span class="text-foreground font-semibold truncate">{{ entry.target }}</span>
                </div>
                <div class="text-slate-300 leading-relaxed">{{ entry.summary }}</div>
                <div v-if="entry.detail" class="text-[11px] text-muted-foreground break-all">
                  {{ entry.detail }}
                </div>
              </div>
            </div>

            <span
              class="text-[11px] text-muted-foreground tabular-nums shrink-0"
              :title="entry.timestamp"
            >
              {{ entry.displayTime }}
            </span>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- TAB 2: CONTAINER LOGS -->
    <Card v-else class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <CardTitle class="text-base flex items-center gap-2">
            <ScrollText class="w-4 h-4 text-primary" />
            Container Logs — {{ activeProject?.name || "No Project" }}
          </CardTitle>
          <CardDescription class="text-xs font-mono">
            Live container log output from services linked to this project
          </CardDescription>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <Select v-if="linkedServices.length > 0" v-model="serviceFilter">
            <SelectTrigger size="sm" class="h-8 min-w-36 px-2.5 font-mono text-xs">
              <SelectValue placeholder="All services" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">All linked services</SelectItem>
              <SelectItem v-for="svc in linkedServices" :key="svc.id" :value="svc.id">
                {{ svc.name }}
              </SelectItem>
            </SelectContent>
          </Select>

          <div class="flex items-center rounded-lg bg-[#060A14] border border-border p-0.5">
            <button
              v-for="lvl in (['ALL', 'INFO', 'WARN', 'ERROR'] as const)"
              :key="lvl"
              type="button"
              :class="[
                'px-2.5 py-1 rounded-md text-[11px] font-mono transition-colors cursor-pointer',
                levelFilter === lvl
                  ? 'bg-primary text-primary-foreground font-semibold'
                  : 'text-muted-foreground hover:text-foreground'
              ]"
              @click="levelFilter = lvl"
            >
              {{ lvl }}
            </button>
          </div>

          <Button
            type="button"
            size="sm"
            variant="outline"
            :disabled="refreshingContainers || linkedServices.length === 0"
            class="h-8 text-xs font-mono border-border cursor-pointer"
            @click="refreshLinkedLogs"
          >
            <RefreshCw :class="['w-3.5 h-3.5 mr-1.5', refreshingContainers && 'animate-spin']" />
            Refresh
          </Button>

          <Button
            type="button"
            size="sm"
            variant="outline"
            :disabled="filteredContainerLogs.length === 0"
            class="h-8 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
            @click="copyContainerLogs"
          >
            <Copy class="w-3.5 h-3.5 mr-1.5" />
            Copy
          </Button>
        </div>
      </CardHeader>

      <CardContent class="p-5">
        <div class="rounded-xl bg-[#060A14] border border-border p-4 font-mono text-xs space-y-1.5 max-h-[460px] overflow-y-auto select-text">
          <div v-if="linkedServices.length === 0" class="text-muted-foreground py-8 text-center space-y-1.5">
            <Layers class="w-5 h-5 mx-auto text-muted-foreground/70" />
            <div>No services linked to {{ activeProject?.name || "this project" }}.</div>
            <div class="text-[11px]">Link services in the Workspace tab or sidebar to inspect live container logs.</div>
          </div>

          <div v-else-if="filteredContainerLogs.length === 0" class="text-muted-foreground py-6 text-center">
            No container log lines matching {{ levelFilter }}.
          </div>

          <div
            v-for="entry in filteredContainerLogs"
            :key="entry.id"
            class="flex items-start gap-3 leading-relaxed"
          >
            <span class="text-muted-foreground shrink-0">{{ entry.timestamp }}</span>
            <span
              :class="[
                'w-12 shrink-0 font-bold',
                entry.level === 'ERROR'
                  ? 'text-rose-400'
                  : entry.level === 'WARN'
                    ? 'text-amber-400'
                    : 'text-primary'
              ]"
            >
              [{{ entry.level }}]
            </span>
            <span class="text-emerald-400 shrink-0">{{ entry.serviceName }}</span>
            <span class="text-slate-200 break-all">{{ entry.message }}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
