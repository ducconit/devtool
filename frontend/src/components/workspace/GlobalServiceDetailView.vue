<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from "vue";
import {
  Database,
  HardDrive,
  Search,
  Activity,
  Power,
  RotateCw,
  RotateCcw,
  AlertTriangle,
  ExternalLink,
  Copy,
  Check,
  Eye,
  EyeOff,
  Plus,
  Trash2,
  ChevronDown,
  ChevronUp,
  Terminal,
  FileText,
  SlidersHorizontal,
  Code2,
  Play,
  Square,
  RefreshCw,
  Maximize2,
  Minimize2,
  Radio,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import {
  useWorkspaceStore,
  buildContainerRunCommand,
  type ServiceDetailTab,
  type ServicePortMapping,
  type ServiceEnvVar,
} from "@/composables/useWorkspaceStore";
import { GetContainerEngineInfo } from "../../../bindings/devtool/internal/bridge/devtoolservice";
import { openExternalUrl } from "@/lib/externalUrl";
import SockudoControlDeck from "./SockudoControlDeck.vue";
import VietQRControlDeck from "../payment/VietQRControlDeck.vue";

const {
  activeGlobalService,
  activeServiceDetailTab,
  backendManagedServicesReady,
  serviceActionLoading,
  setServiceDetailTab,
  toggleGlobalService,
  restartGlobalService,
  resetGlobalService,
  updateGlobalServiceConfig,
  refreshGlobalServiceLogs,
  clearGlobalServiceLogs,
  runGlobalServiceShellCommand,
} = useWorkspaceStore();

const service = activeGlobalService;
const isBusy = computed(() => Boolean(serviceActionLoading.value[service.value.id]));
const effectiveWebUiUrl = computed(() => service.value.proxyWebUiUrl || service.value.webUiUrl);

const iframeKey = ref(0);
const resetDialogOpen = ref(false);
const resetting = ref(false);
const webUiReachable = ref(true);
const probingWebUi = ref(false);
const webUiFullscreen = ref(false);
const dsnRevealed = ref(false);
const copiedKey = ref<string | null>(null);
const detectedEngine = ref<"docker" | "podman">("podman");

// Bottom IDE Drawer State
const drawerOpen = ref(true);
const drawerTab = ref<"logs" | "shell">("logs");
const followLogs = ref(true);
const shellInput = ref("");
const logsContainerRef = ref<HTMLElement | null>(null);
const shellContainerRef = ref<HTMLElement | null>(null);

async function scrollLogsToBottom() {
  await nextTick();
  const el = logsContainerRef.value;
  if (el) {
    el.scrollTop = el.scrollHeight;
  }
}

async function scrollShellToBottom() {
  await nextTick();
  const el = shellContainerRef.value;
  if (el) {
    el.scrollTop = el.scrollHeight;
  }
}

// Config Editor Draft State
const draftImage = ref("");
const draftNetwork = ref("");
const draftPorts = ref<ServicePortMapping[]>([]);
const draftEnvVars = ref<ServiceEnvVar[]>([]);
const draftVolumeHost = ref("");
const draftVolumeContainer = ref("");
const draftMemoryMb = ref(512);
const draftRestartPolicy = ref<"unless-stopped" | "always" | "no">("unless-stopped");
const draftAutoStart = ref(false);
const revealedEnvIds = ref<Record<string, boolean>>({});
const portError = ref("");

function syncDraftFromService() {
  const s = service.value;
  if (!s) return;
  draftImage.value = s.image;
  draftNetwork.value = s.network;
  draftPorts.value = s.ports.map((p) => ({ ...p }));
  draftEnvVars.value = s.envVars.map((e) => ({ ...e }));
  draftVolumeHost.value = s.volumeHostPath;
  draftVolumeContainer.value = s.volumeContainerPath;
  draftMemoryMb.value = s.memoryLimitMb;
  draftRestartPolicy.value = s.restartPolicy;
  draftAutoStart.value = s.autoStart;
  portError.value = "";
}

async function probeWebUi() {
  const url = service.value.webUiUrl || service.value.proxyWebUiUrl;
  if (!url || !service.value.enabled) {
    webUiReachable.value = false;
    return;
  }
  probingWebUi.value = true;
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), 700);
  try {
    await fetch(url, { mode: "no-cors", signal: ctrl.signal });
    webUiReachable.value = true;
  } catch {
    webUiReachable.value = false;
  } finally {
    clearTimeout(timer);
    probingWebUi.value = false;
  }
}

watch(
  () => [service.value.id, service.value.webUiUrl, service.value.proxyWebUiUrl, service.value.enabled, iframeKey.value] as const,
  () => {
    void probeWebUi();
  },
  { immediate: true },
);

watch(
  () => service.value.id,
  (id) => {
    syncDraftFromService();
    dsnRevealed.value = false;
    if (backendManagedServicesReady.value) {
      void refreshGlobalServiceLogs(id);
    }
  },
  { immediate: true },
);

let logsPollTimer: ReturnType<typeof setInterval> | null = null;

function stopLogsPolling() {
  if (logsPollTimer !== null) {
    clearInterval(logsPollTimer);
    logsPollTimer = null;
  }
}

watch(
  () => [
    backendManagedServicesReady.value,
    service.value.id,
    drawerOpen.value,
    drawerTab.value,
    followLogs.value,
    service.value.enabled,
  ] as const,
  ([ready, serviceId, open, tab, follow, enabled]) => {
    stopLogsPolling();
    if (ready && open && tab === "logs" && follow && enabled) {
      void refreshGlobalServiceLogs(serviceId);
      logsPollTimer = setInterval(() => {
        void refreshGlobalServiceLogs(serviceId);
      }, 3000);
    }
  },
  { immediate: true },
);

watch(
  () => {
    const logs = service.value.logs;
    const last = logs.length > 0 ? logs[logs.length - 1] : undefined;
    return [
      service.value.id,
      drawerOpen.value,
      drawerTab.value,
      followLogs.value,
      logs.length,
      last?.timestamp ?? "",
      last?.message ?? "",
    ] as const;
  },
  ([, open, tab, follow]) => {
    if (open && tab === "logs" && follow) {
      void scrollLogsToBottom();
    }
  },
  { immediate: true, flush: "post" },
);

watch(
  () => [drawerOpen.value, drawerTab.value, service.value.shellHistory.length] as const,
  ([open, tab]) => {
    if (open && tab === "shell") {
      void scrollShellToBottom();
    }
  },
  { flush: "post" },
);

function handleFullscreenKeyDown(e: KeyboardEvent) {
  if (e.key === "Escape" && webUiFullscreen.value) {
    e.preventDefault();
    webUiFullscreen.value = false;
  }
}

watch(
  () => [service.value.id, activeServiceDetailTab.value, service.value.enabled] as const,
  ([, tab, enabled]) => {
    if (tab !== "ui" || !enabled) {
      webUiFullscreen.value = false;
    }
  },
);

onUnmounted(() => {
  stopLogsPolling();
  window.removeEventListener("keydown", handleFullscreenKeyDown);
});

onMounted(async () => {
  window.addEventListener("keydown", handleFullscreenKeyDown);
  if (service.value.engine === "docker" || service.value.engine === "podman") {
    detectedEngine.value = service.value.engine;
  }
  try {
    const info = await GetContainerEngineInfo();
    if (info.active_engine === "docker") {
      detectedEngine.value = "docker";
    } else if (info.active_engine === "podman") {
      detectedEngine.value = "podman";
    }
  } catch {
    // Fallback to podman in standalone browser preview
  }
});

const draftServicePreview = computed(() => ({
  ...service.value,
  image: draftImage.value,
  network: draftNetwork.value,
  ports: draftPorts.value,
  envVars: draftEnvVars.value,
  volumeHostPath: draftVolumeHost.value,
  volumeContainerPath: draftVolumeContainer.value,
  memoryLimitMb: draftMemoryMb.value,
  restartPolicy: draftRestartPolicy.value,
  autoStart: draftAutoStart.value,
}));

const liveCommandPreview = computed(() =>
  buildContainerRunCommand(draftServicePreview.value, detectedEngine.value),
);

const inspectPayload = computed(() => {
  const s = service.value;
  return JSON.stringify(
    {
      id: s.id,
      name: s.name,
      container_name: s.containerName,
      category: s.category,
      engine: detectedEngine.value,
      image: s.image,
      status: s.enabled ? "running" : "stopped",
      container_status: s.containerStatus ?? (s.enabled ? "running" : "stopped"),
      uptime: s.uptime,
      network: s.network,
      web_ui_url: s.webUiUrl ?? null,
      proxy_web_ui_url: s.proxyWebUiUrl ?? null,
      ports: s.ports,
      env: s.envVars.map((e) => ({
        key: e.key,
        value: e.secret ? "••••••••" : e.value,
      })),
      volumes: [
        {
          host: s.volumeHostPath,
          container: s.volumeContainerPath,
        },
      ],
      resources: {
        memory_limit_mb: s.memoryLimitMb,
        restart_policy: s.restartPolicy,
        auto_start: s.autoStart,
      },
    },
    null,
    2,
  );
});

const maskedDsn = computed(() => {
  const raw = service.value.dsnTemplate || "";
  return raw.replace(/:\/\/([^:]*):([^@]+)@/, "://$1:••••••••@");
});

const serviceIcon = computed(() => {
  switch (service.value.category) {
    case "database":
      return Database;
    case "storage":
      return HardDrive;
    case "search":
      return Search;
    case "realtime":
      return Radio;
    case "observability":
    default:
      return Activity;
  }
});

const tabs = computed<{ id: ServiceDetailTab; label: string }[]>(() => [
  { id: "ui", label: service.value.webUiUrl ? "Web UI" : "Overview" },
  { id: "config", label: "Config" },
  { id: "inspect", label: "Inspect" },
]);

async function handleTogglePower() {
  try {
    const updated = await toggleGlobalService(service.value.id);
    if (updated) {
      iframeKey.value += 1;
      toast.info(`${updated.name} is now ${updated.enabled ? "Running" : "Stopped"}`);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to toggle service container");
  }
}

async function handleRestart() {
  try {
    const updated = await restartGlobalService(service.value.id);
    if (updated) {
      iframeKey.value += 1;
      toast.success(`Restarted ${updated.name} (${updated.endpoint})`);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to restart service container");
  }
}

async function handleConfirmReset() {
  if (resetting.value) return;
  resetting.value = true;
  try {
    const updated = await resetGlobalService(service.value.id);
    resetDialogOpen.value = false;
    iframeKey.value += 1;
    if (updated) {
      toast.success(`Reset ${updated.name} thành công (đã xóa volume & khởi động lại mới tinh)`);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to reset service container");
  } finally {
    resetting.value = false;
  }
}

async function handleOpenExternal() {
  const targetUrl = service.value.webUiUrl || service.value.proxyWebUiUrl;
  if (!targetUrl) return;
  try {
    await openExternalUrl(targetUrl);
  } catch (err) {
    toast.error(err instanceof Error ? err.message : `Failed to open ${targetUrl}`);
  }
}

async function copyText(key: string, text: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedKey.value = key;
    toast.success(`Copied ${key}`);
    setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = null;
    }, 1800);
  } catch {
    toast.info(text);
  }
}

function addPortMapping() {
  draftPorts.value.push({
    id: `port-${Date.now()}`,
    label: "Custom Port",
    hostIp: "127.0.0.1",
    hostPort: 8080,
    containerPort: 8080,
    protocol: "tcp",
  });
}

function removePortMapping(idx: number) {
  draftPorts.value.splice(idx, 1);
}

function addEnvVar() {
  draftEnvVars.value.push({
    id: `env-${Date.now()}-${draftEnvVars.value.length}`,
    key: "",
    value: "",
    secret: false,
  });
}

function removeEnvVar(idx: number) {
  draftEnvVars.value.splice(idx, 1);
}

function toggleEnvSecretView(id: string) {
  revealedEnvIds.value = {
    ...revealedEnvIds.value,
    [id]: !revealedEnvIds.value[id],
  };
}

async function handleSaveConfig() {
  for (const p of draftPorts.value) {
    if (!Number.isInteger(Number(p.hostPort)) || Number(p.hostPort) < 1 || Number(p.hostPort) > 65535) {
      portError.value = `Invalid host port "${p.hostPort}" (must be 1–65535).`;
      return;
    }
    if (!Number.isInteger(Number(p.containerPort)) || Number(p.containerPort) < 1 || Number(p.containerPort) > 65535) {
      portError.value = `Invalid container port "${p.containerPort}" (must be 1–65535).`;
      return;
    }
  }
  portError.value = "";

  try {
    const updated = await updateGlobalServiceConfig(service.value.id, {
      image: draftImage.value,
      network: draftNetwork.value,
      ports: draftPorts.value.map((p) => ({
        ...p,
        hostPort: Number(p.hostPort),
        containerPort: Number(p.containerPort),
      })),
      envVars: draftEnvVars.value,
      volumeHostPath: draftVolumeHost.value,
      volumeContainerPath: draftVolumeContainer.value,
      memoryLimitMb: Number(draftMemoryMb.value) || 512,
      restartPolicy: draftRestartPolicy.value,
      autoStart: draftAutoStart.value,
    });

    if (updated) {
      syncDraftFromService();
      iframeKey.value += 1;
      toast.success(`Saved & recreated ${updated.containerName} (${updated.endpoint})`);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to save and recreate container");
  }
}

function handleClearDrawer() {
  if (drawerTab.value === "logs") {
    clearGlobalServiceLogs(service.value.id);
  } else {
    void runGlobalServiceShellCommand(service.value.id, "clear");
  }
}

async function handleShellSubmit() {
  const cmd = shellInput.value;
  if (!cmd.trim()) return;
  shellInput.value = "";
  await runGlobalServiceShellCommand(service.value.id, cmd);
}
</script>

<template>
  <div class="w-full h-full min-h-0 flex flex-col overflow-hidden bg-background">
    <VietQRControlDeck
      v-if="service.id === 'global-vietqr'"
      :service="service"
    />

    <template v-else>
      <!-- Top Service Header & IDE Underline Tabs -->
    <header
      data-testid="service-detail-header"
      class="bg-[#0B1120] border-b border-border shrink-0"
    >
      <div class="px-5 py-2.5 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5 min-w-0">
          <div class="w-7 h-7 rounded-lg bg-primary/15 border border-primary/30 flex items-center justify-center shrink-0">
            <component :is="serviceIcon" class="w-4 h-4 text-primary" />
          </div>

          <h1 class="text-base font-bold tracking-tight text-foreground truncate">
            {{ service.name }}
          </h1>

          <span
            :class="[
              'inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full font-mono text-[11px] border shrink-0',
              service.enabled
                ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-400'
                : 'bg-secondary/70 border-border text-muted-foreground'
            ]"
          >
            <span
              :class="[
                'w-1.5 h-1.5 rounded-full',
                service.enabled ? 'bg-emerald-400' : 'bg-slate-500'
              ]"
            ></span>
            {{ service.enabled ? `Running • ${service.uptime}` : "Stopped" }}
          </span>

          <Badge variant="outline" class="font-mono text-[11px] border-border text-primary hidden sm:inline-flex">
            {{ service.endpoint }}
          </Badge>

          <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground hidden md:inline-flex">
            {{ service.image }}
          </Badge>

          <Badge
            v-if="backendManagedServicesReady && service.engine && service.engine !== 'none'"
            data-testid="service-engine-badge"
            variant="outline"
            class="font-mono text-[10px] uppercase border-primary/30 text-primary hidden lg:inline-flex"
          >
            {{ service.engine }}
          </Badge>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="service-detail-restart-btn"
            :disabled="isBusy || resetting"
            class="h-7 px-2.5 text-xs font-mono border-border hover:border-primary/50 cursor-pointer disabled:opacity-50"
            @click="handleRestart"
          >
            <RotateCw :class="['w-3.5 h-3.5 mr-1.5', isBusy && 'animate-spin']" />
            Restart
          </Button>

          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="service-detail-reset-btn"
            :disabled="isBusy || resetting"
            title="Xóa container + volume dữ liệu và khởi tạo lại mới tinh"
            class="h-7 px-2.5 text-xs font-mono border-amber-500/40 text-amber-400 hover:bg-amber-500/10 cursor-pointer disabled:opacity-50"
            @click="resetDialogOpen = true"
          >
            <RotateCcw :class="['w-3.5 h-3.5 mr-1.5', resetting && 'animate-spin']" />
            Reset
          </Button>

          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="service-detail-power-btn"
            :disabled="isBusy"
            :class="[
              'h-7 px-2.5 text-xs font-mono cursor-pointer disabled:opacity-50',
              service.enabled
                ? 'border-rose-500/40 text-rose-400 hover:bg-rose-500/10'
                : 'border-emerald-500/40 text-emerald-400 hover:bg-emerald-500/10'
            ]"
            @click="handleTogglePower"
          >
            <Square v-if="service.enabled" class="w-3 h-3 mr-1.5" />
            <Play v-else class="w-3 h-3 mr-1.5" />
            {{ isBusy ? "Working..." : service.enabled ? "Stop" : "Start" }}
          </Button>

          <Button
            v-if="service.webUiUrl"
            type="button"
            size="sm"
            variant="outline"
            data-testid="service-detail-open-external-btn"
            class="h-7 px-2.5 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
            @click="handleOpenExternal"
          >
            Open
            <ExternalLink class="w-3.5 h-3.5 ml-1.5" />
          </Button>
        </div>
      </div>

      <!-- IDE Underline Tabs -->
      <nav class="px-5 flex items-center gap-5 border-t border-border/50">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          :data-testid="`service-tab-${tab.id}`"
          :class="[
            'py-2 text-xs font-medium border-b-2 transition-colors cursor-pointer -mb-px',
            activeServiceDetailTab === tab.id
              ? 'border-primary text-primary font-semibold'
              : 'border-transparent text-muted-foreground hover:text-foreground'
          ]"
          @click="setServiceDetailTab(tab.id)"
        >
          {{ tab.label }}
        </button>
      </nav>
    </header>

    <!-- Upper Tab Content Viewport -->
    <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
      <!-- TAB 1: Web UI or Database Overview -->
      <template v-if="activeServiceDetailTab === 'ui'">
        <!-- Stopped Empty State -->
        <div
          v-if="!service.enabled"
          class="flex-1 flex items-center justify-center p-6"
        >
          <div class="max-w-md w-full rounded-xl bg-card border border-border p-6 text-center space-y-3">
            <div class="w-10 h-10 rounded-xl bg-primary/10 border border-primary/30 mx-auto flex items-center justify-center">
              <Power class="w-5 h-5 text-primary" />
            </div>
            <h2 class="text-sm font-bold text-foreground">{{ service.name }} container is stopped</h2>
            <p class="text-xs text-muted-foreground leading-relaxed">
              Start <span class="font-mono text-foreground">{{ service.containerName }}</span> ({{ service.image }}) to access
              {{ service.webUiUrl ? service.webUiLabel : "local connections and quick CLI" }}.
            </p>
            <div class="pt-1 flex items-center justify-center gap-2">
              <Button
                type="button"
                size="sm"
                data-testid="service-start-from-empty-btn"
                :disabled="isBusy"
                class="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold text-xs cursor-pointer disabled:opacity-50"
                @click="handleTogglePower"
              >
                <Play class="w-3.5 h-3.5 mr-1.5" />
                {{ isBusy ? "Starting..." : `Start ${service.name}` }}
              </Button>
              <Button
                type="button"
                size="sm"
                variant="outline"
                class="border-border text-xs cursor-pointer"
                @click="setServiceDetailTab('config')"
              >
                <SlidersHorizontal class="w-3.5 h-3.5 mr-1.5" />
                Edit Config
              </Button>
            </div>
          </div>
        </div>

        <!-- Embedded Web UI (RustFS, Meilisearch, OTEL) -->
        <div
          v-else-if="service.webUiUrl"
          data-testid="service-webui-container"
          :class="webUiFullscreen ? 'fixed inset-0 z-50 flex flex-col bg-[#060A14]' : 'flex-1 min-h-0 flex flex-col'"
        >
          <div class="px-4 py-1.5 bg-[#0B1120]/95 border-b border-border/80 flex items-center justify-between gap-3 shrink-0">
            <div class="flex items-center gap-2 min-w-0 font-mono text-[11px]">
              <span class="w-2 h-2 rounded-full bg-emerald-400 shrink-0"></span>
              <span v-if="webUiFullscreen" class="font-semibold text-foreground shrink-0">{{ service.name }} •</span>
              <span class="text-muted-foreground shrink-0">{{ service.webUiLabel }}:</span>
              <span class="text-primary truncate">{{ service.webUiUrl }}</span>
            </div>

            <div class="flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                class="h-6 px-2 rounded border border-border bg-[#060A14] hover:border-primary/40 text-[11px] font-mono text-muted-foreground hover:text-foreground flex items-center gap-1 cursor-pointer"
                @click="copyText('Web UI URL', service.webUiUrl!)"
              >
                <Check v-if="copiedKey === 'Web UI URL'" class="w-3 h-3 text-emerald-400" />
                <Copy v-else class="w-3 h-3" />
                Copy URL
              </button>
              <button
                type="button"
                class="h-6 w-6 rounded border border-border bg-[#060A14] hover:border-primary/40 text-muted-foreground hover:text-foreground flex items-center justify-center cursor-pointer"
                title="Reload embedded Web UI"
                @click="iframeKey += 1"
              >
                <RefreshCw :class="['w-3 h-3', probingWebUi && 'animate-spin']" />
              </button>
              <button
                type="button"
                data-testid="service-webui-fullscreen-btn"
                :title="webUiFullscreen ? 'Exit Fullscreen (Esc)' : 'Fullscreen Web UI'"
                :class="[
                  'h-6 px-2 rounded border text-[11px] font-mono flex items-center gap-1 cursor-pointer transition-colors',
                  webUiFullscreen
                    ? 'border-primary/50 bg-primary/15 text-primary hover:bg-primary/25'
                    : 'border-border bg-[#060A14] hover:border-primary/40 text-muted-foreground hover:text-foreground'
                ]"
                @click="webUiFullscreen = !webUiFullscreen"
              >
                <Minimize2 v-if="webUiFullscreen" class="w-3 h-3" />
                <Maximize2 v-else class="w-3 h-3" />
                <span>{{ webUiFullscreen ? "Exit" : "Fullscreen" }}</span>
              </button>
              <button
                v-if="webUiFullscreen"
                type="button"
                class="h-6 px-2 rounded border border-primary/40 bg-primary/10 hover:bg-primary/20 text-[11px] font-mono text-primary flex items-center gap-1 cursor-pointer"
                title="Open in External Browser"
                @click="handleOpenExternal"
              >
                Open
                <ExternalLink class="w-3 h-3" />
              </button>
            </div>
          </div>

          <div class="relative flex-1 min-h-0 flex flex-col bg-[#060A14]">
            <iframe
              data-testid="service-webui-iframe"
              :key="`${service.id}-${iframeKey}`"
              :src="effectiveWebUiUrl"
              :title="service.webUiLabel || service.name"
              class="flex-1 w-full h-full border-0 bg-[#060A14]"
            ></iframe>

            <div
              v-if="!webUiReachable"
              data-testid="service-webui-offline-overlay"
              class="absolute inset-0 bg-[#060A14] flex items-center justify-center p-6"
            >
              <div class="max-w-lg w-full rounded-xl bg-card border border-border p-5 space-y-3.5 shadow-xl">
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <div class="w-8 h-8 rounded-lg bg-primary/15 border border-primary/30 flex items-center justify-center shrink-0">
                      <component :is="serviceIcon" class="w-4 h-4 text-primary" />
                    </div>
                    <div class="min-w-0">
                      <div class="text-sm font-bold text-foreground truncate">{{ service.webUiLabel }}</div>
                      <div class="font-mono text-[11px] text-amber-400 truncate">
                        Waiting for local endpoint {{ service.webUiUrl }}
                      </div>
                    </div>
                  </div>
                  <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground uppercase">
                    {{ detectedEngine }}
                  </Badge>
                </div>

                <div class="p-3 rounded-lg bg-[#060A14] border border-border space-y-1.5">
                  <div class="flex items-center justify-between text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
                    <span>Container Command</span>
                    <button
                      type="button"
                      class="text-primary hover:underline cursor-pointer"
                      @click="copyText('Command', buildContainerRunCommand(service, detectedEngine))"
                    >
                      Copy
                    </button>
                  </div>
                  <code class="block font-mono text-[11px] text-slate-300 break-all select-text">
                    {{ buildContainerRunCommand(service, detectedEngine) }}
                  </code>
                </div>

                <div class="flex flex-wrap items-center justify-end gap-2">
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    class="h-7 px-2.5 text-xs font-mono border-border cursor-pointer"
                    @click="setServiceDetailTab('config')"
                  >
                    <SlidersHorizontal class="w-3.5 h-3.5 mr-1.5" />
                    Edit Config
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    class="h-7 px-2.5 text-xs font-mono border-border cursor-pointer"
                    @click="handleOpenExternal"
                  >
                    Open ↗
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    class="h-7 px-3 text-xs font-semibold bg-primary text-primary-foreground hover:bg-primary/90 cursor-pointer"
                    @click="iframeKey += 1"
                  >
                    <RefreshCw :class="['w-3.5 h-3.5 mr-1.5', probingWebUi && 'animate-spin']" />
                    Retry Connection
                  </Button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Native Sockudo Realtime Control Deck -->
        <SockudoControlDeck
          v-else-if="service.id === 'global-sockudo'"
          :service="service"
        />

        <!-- Database Overview (PostgreSQL, MySQL, Redis, Valkey) -->
        <div v-else class="flex-1 overflow-y-auto p-5">
          <div class="max-w-5xl mx-auto w-full space-y-4">
            <!-- Quick Connect DSN -->
            <Card data-testid="service-db-dsn-card" class="bg-card border-border overflow-hidden py-0 gap-0">
              <CardHeader class="px-5 py-3.5 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-3">
                <div>
                  <CardTitle class="text-sm font-bold flex items-center gap-2">
                    <Database class="w-4 h-4 text-primary" />
                    Quick Connect DSN — {{ service.name }}
                  </CardTitle>
                  <CardDescription class="text-xs font-mono">
                    {{ service.containerName }} • {{ service.image }}
                  </CardDescription>
                </div>

                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  class="h-7 px-2.5 text-xs font-mono border-border hover:border-primary/40 cursor-pointer"
                  @click="setServiceDetailTab('config')"
                >
                  <SlidersHorizontal class="w-3.5 h-3.5 mr-1.5" />
                  Container Config
                </Button>
              </CardHeader>

              <CardContent class="p-4 space-y-3">
                <div class="p-3 rounded-lg bg-[#060A14] border border-border flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                  <code class="font-mono text-xs text-slate-200 truncate select-text">
                    {{ dsnRevealed ? service.dsnTemplate : maskedDsn }}
                  </code>

                  <div class="flex items-center gap-1.5 shrink-0">
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      data-testid="service-db-reveal-dsn"
                      class="h-7 px-2 text-[11px] font-mono border-border cursor-pointer"
                      @click="dsnRevealed = !dsnRevealed"
                    >
                      <EyeOff v-if="dsnRevealed" class="w-3 h-3 mr-1" />
                      <Eye v-else class="w-3 h-3 mr-1" />
                      {{ dsnRevealed ? "Hide" : "Reveal" }}
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      data-testid="service-db-copy-dsn"
                      class="h-7 px-2.5 text-[11px] font-mono bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
                      @click="copyText('DSN', service.dsnTemplate || '')"
                    >
                      <Check v-if="copiedKey === 'DSN'" class="w-3 h-3 mr-1" />
                      <Copy v-else class="w-3 h-3 mr-1" />
                      {{ copiedKey === "DSN" ? "Copied" : "Copy DSN" }}
                    </Button>
                  </div>
                </div>

                <div
                  v-if="service.cliCommand"
                  class="p-3 rounded-lg bg-[#060A14] border border-border flex flex-col sm:flex-row sm:items-center justify-between gap-2"
                >
                  <div class="min-w-0">
                    <span class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground block mb-0.5">
                      CLI Command
                    </span>
                    <code class="font-mono text-xs text-primary truncate block select-text">
                      {{ service.cliCommand }}
                    </code>
                  </div>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    class="h-7 px-2.5 text-[11px] font-mono border-border shrink-0 cursor-pointer"
                    @click="copyText('CLI', service.cliCommand!)"
                  >
                    <Check v-if="copiedKey === 'CLI'" class="w-3 h-3 mr-1 text-emerald-400" />
                    <Copy v-else class="w-3 h-3 mr-1" />
                    Copy CLI
                  </Button>
                </div>
              </CardContent>
            </Card>

            <!-- Ports & Volume Summary -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <Card class="bg-card border-border overflow-hidden py-0 gap-0">
                <CardHeader class="px-4 py-3 border-b border-border/80 bg-[#0B1120]/70">
                  <CardTitle class="text-xs font-bold uppercase tracking-wider">Port Mappings</CardTitle>
                </CardHeader>
                <CardContent class="p-4 space-y-2">
                  <div
                    v-for="p in service.ports"
                    :key="p.id"
                    class="px-3 py-2 rounded-lg bg-[#060A14] border border-border flex items-center justify-between font-mono text-xs"
                  >
                    <span class="text-muted-foreground">{{ p.label }}</span>
                    <span class="text-primary">{{ p.hostIp }}:{{ p.hostPort }} → {{ p.containerPort }}/{{ p.protocol }}</span>
                  </div>
                </CardContent>
              </Card>

              <Card class="bg-card border-border overflow-hidden py-0 gap-0">
                <CardHeader class="px-4 py-3 border-b border-border/80 bg-[#0B1120]/70">
                  <CardTitle class="text-xs font-bold uppercase tracking-wider">Storage &amp; Runtime</CardTitle>
                </CardHeader>
                <CardContent class="p-4 space-y-2 font-mono text-xs">
                  <div class="flex justify-between gap-2">
                    <span class="text-muted-foreground">Host Volume</span>
                    <span class="text-foreground truncate">{{ service.volumeHostPath }}</span>
                  </div>
                  <div class="flex justify-between gap-2">
                    <span class="text-muted-foreground">Container Path</span>
                    <span class="text-foreground truncate">{{ service.volumeContainerPath }}</span>
                  </div>
                  <div class="flex justify-between gap-2">
                    <span class="text-muted-foreground">Network / RAM</span>
                    <span class="text-primary">{{ service.network }} • {{ service.memoryLimitMb }} MB</span>
                  </div>
                </CardContent>
              </Card>
            </div>
          </div>
        </div>
      </template>

      <!-- TAB 2: Container Config (Docker / Podman) -->
      <div
        v-else-if="activeServiceDetailTab === 'config'"
        data-testid="service-config-panel"
        class="flex-1 overflow-y-auto p-5"
      >
        <div class="max-w-5xl mx-auto w-full space-y-4">
          <!-- Runtime & Image -->
          <Card class="bg-card border-border overflow-hidden py-0 gap-0">
            <CardHeader class="px-5 py-3.5 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-3">
              <div>
                <CardTitle class="text-sm font-bold flex items-center gap-2">
                  <SlidersHorizontal class="w-4 h-4 text-primary" />
                  Container Runtime &amp; Image
                </CardTitle>
                <CardDescription class="text-xs font-mono">
                  {{ service.containerName }} • Managed via {{ detectedEngine }}
                </CardDescription>
              </div>
              <Badge variant="outline" class="font-mono text-xs border-primary/40 text-primary uppercase">
                {{ detectedEngine }}
              </Badge>
            </CardHeader>

            <CardContent class="p-5 grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label class="text-xs font-mono text-muted-foreground block">Image &amp; Tag</label>
                <input
                  v-model="draftImage"
                  data-testid="service-config-image"
                  type="text"
                  class="w-full h-9 px-3 rounded-lg bg-[#060A14] border border-border focus:border-primary/60 font-mono text-xs text-foreground outline-none"
                />
              </div>

              <div class="space-y-1.5">
                <label class="text-xs font-mono text-muted-foreground block">Bridge Network</label>
                <input
                  v-model="draftNetwork"
                  type="text"
                  class="w-full h-9 px-3 rounded-lg bg-[#060A14] border border-border focus:border-primary/60 font-mono text-xs text-foreground outline-none"
                />
              </div>
            </CardContent>
          </Card>

          <!-- Port Mappings -->
          <Card class="bg-card border-border overflow-hidden py-0 gap-0">
            <CardHeader class="px-5 py-3.5 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-3">
              <div>
                <CardTitle class="text-sm font-bold">Port Mappings</CardTitle>
                <CardDescription class="text-xs">Bind host ports cleanly to container endpoints</CardDescription>
              </div>
              <Button
                type="button"
                size="sm"
                variant="outline"
                data-testid="service-config-add-port"
                class="h-7 px-2.5 text-xs font-mono border-border hover:border-primary/40 cursor-pointer"
                @click="addPortMapping"
              >
                <Plus class="w-3.5 h-3.5 mr-1" />
                Add Port
              </Button>
            </CardHeader>

            <CardContent class="p-5 space-y-2.5">
              <p v-if="portError" class="text-xs font-mono text-rose-400">{{ portError }}</p>

              <div
                v-for="(p, idx) in draftPorts"
                :key="p.id"
                class="grid grid-cols-12 gap-2 items-center"
              >
                <input
                  v-model="p.label"
                  type="text"
                  placeholder="Label"
                  class="col-span-4 h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none"
                />
                <input
                  v-model="p.hostIp"
                  type="text"
                  placeholder="127.0.0.1"
                  class="col-span-3 h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none"
                />
                <input
                  v-model.number="p.hostPort"
                  :data-testid="`service-config-port-host-${idx}`"
                  type="number"
                  min="1"
                  max="65535"
                  class="col-span-2 h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-primary outline-none"
                />
                <input
                  v-model.number="p.containerPort"
                  type="number"
                  min="1"
                  max="65535"
                  class="col-span-2 h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-muted-foreground outline-none"
                />
                <button
                  type="button"
                  class="col-span-1 h-8 rounded-md flex items-center justify-center text-muted-foreground hover:text-rose-400 hover:bg-rose-500/10 cursor-pointer"
                  title="Remove port"
                  @click="removePortMapping(idx)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </CardContent>
          </Card>

          <!-- Environment Variables -->
          <Card class="bg-card border-border overflow-hidden py-0 gap-0">
            <CardHeader class="px-5 py-3.5 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-3">
              <div>
                <CardTitle class="text-sm font-bold">Environment Variables</CardTitle>
                <CardDescription class="text-xs">Injected as -e KEY=VALUE into container runtime</CardDescription>
              </div>
              <Button
                type="button"
                size="sm"
                variant="outline"
                data-testid="service-config-add-env"
                class="h-7 px-2.5 text-xs font-mono border-border hover:border-primary/40 cursor-pointer"
                @click="addEnvVar"
              >
                <Plus class="w-3.5 h-3.5 mr-1" />
                Add Env
              </Button>
            </CardHeader>

            <CardContent class="p-5 space-y-2.5">
              <div
                v-for="(env, idx) in draftEnvVars"
                :key="env.id"
                class="grid grid-cols-12 gap-2 items-center"
              >
                <input
                  v-model="env.key"
                  :data-testid="`service-config-env-key-${idx}`"
                  type="text"
                  placeholder="ENV_KEY"
                  class="col-span-5 h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none"
                />
                <input
                  v-model="env.value"
                  :data-testid="`service-config-env-val-${idx}`"
                  :type="env.secret && !revealedEnvIds[env.id] ? 'password' : 'text'"
                  placeholder="value"
                  class="col-span-5 h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-slate-200 outline-none"
                />
                <button
                  type="button"
                  class="col-span-1 h-8 rounded-md flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-secondary/60 cursor-pointer"
                  :title="env.secret ? 'Toggle secret visibility' : 'Mark secret'"
                  @click="env.secret ? toggleEnvSecretView(env.id) : (env.secret = true)"
                >
                  <EyeOff v-if="env.secret && revealedEnvIds[env.id]" class="w-3.5 h-3.5" />
                  <Eye v-else class="w-3.5 h-3.5" />
                </button>
                <button
                  type="button"
                  class="col-span-1 h-8 rounded-md flex items-center justify-center text-muted-foreground hover:text-rose-400 hover:bg-rose-500/10 cursor-pointer"
                  title="Remove variable"
                  @click="removeEnvVar(idx)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </CardContent>
          </Card>

          <!-- Volume & Limits -->
          <Card class="bg-card border-border overflow-hidden py-0 gap-0">
            <CardHeader class="px-5 py-3.5 border-b border-border/80 bg-[#0B1120]/70">
              <CardTitle class="text-sm font-bold">Volumes &amp; Resource Policy</CardTitle>
            </CardHeader>

            <CardContent class="p-5 grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label class="text-xs font-mono text-muted-foreground block">Host Volume Path</label>
                <input
                  v-model="draftVolumeHost"
                  type="text"
                  class="w-full h-9 px-3 rounded-lg bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none"
                />
              </div>

              <div class="space-y-1.5">
                <label class="text-xs font-mono text-muted-foreground block">Container Mount Path</label>
                <input
                  v-model="draftVolumeContainer"
                  type="text"
                  class="w-full h-9 px-3 rounded-lg bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none"
                />
              </div>

              <div class="space-y-1.5">
                <label class="text-xs font-mono text-muted-foreground block">Memory Limit (MB)</label>
                <input
                  v-model.number="draftMemoryMb"
                  type="number"
                  min="128"
                  step="128"
                  class="w-full h-9 px-3 rounded-lg bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none"
                />
              </div>

              <div class="flex items-center justify-between px-3 py-2 rounded-lg bg-[#060A14] border border-border">
                <div>
                  <div class="text-xs font-semibold text-foreground">Auto-start with DevTool</div>
                  <div class="text-[11px] text-muted-foreground">Start container automatically on launch</div>
                </div>
                <Switch v-model="draftAutoStart" />
              </div>
            </CardContent>
          </Card>

          <!-- Live Command Preview & Save -->
          <div class="rounded-xl bg-[#060A14] border border-border p-4 space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-[11px] font-mono uppercase tracking-wider text-muted-foreground">
                Live {{ detectedEngine }} run preview
              </span>
              <button
                type="button"
                class="text-[11px] font-mono text-primary hover:underline cursor-pointer"
                @click="copyText('Command', liveCommandPreview)"
              >
                Copy command
              </button>
            </div>
            <pre class="font-mono text-xs text-slate-300 whitespace-pre-wrap break-all select-text">{{ liveCommandPreview }}</pre>

            <div class="pt-2 border-t border-border/80 flex items-center justify-end gap-2">
              <Button
                type="button"
                size="sm"
                variant="outline"
                class="border-border text-xs cursor-pointer"
                @click="syncDraftFromService"
              >
                Discard
              </Button>
              <Button
                type="button"
                size="sm"
                data-testid="service-config-save-btn"
                :disabled="isBusy"
                class="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold text-xs cursor-pointer disabled:opacity-50"
                @click="handleSaveConfig"
              >
                {{ isBusy ? "Recreating..." : "Save & Recreate" }}
              </Button>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 3: Inspect JSON -->
      <div
        v-else
        data-testid="service-inspect-panel"
        class="flex-1 overflow-y-auto p-5"
      >
        <div class="max-w-5xl mx-auto w-full">
          <Card class="bg-card border-border overflow-hidden py-0 gap-0">
            <CardHeader class="px-5 py-3.5 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between">
              <CardTitle class="text-sm font-bold flex items-center gap-2">
                <Code2 class="w-4 h-4 text-primary" />
                Container Inspect — {{ service.containerName }}
              </CardTitle>
              <Button
                type="button"
                size="sm"
                variant="outline"
                class="h-7 px-2.5 text-xs font-mono border-border cursor-pointer"
                @click="copyText('Inspect JSON', inspectPayload)"
              >
                <Check v-if="copiedKey === 'Inspect JSON'" class="w-3 h-3 mr-1 text-emerald-400" />
                <Copy v-else class="w-3 h-3 mr-1" />
                Copy JSON
              </Button>
            </CardHeader>
            <CardContent class="p-4">
              <pre class="p-4 rounded-xl bg-[#060A14] border border-border font-mono text-xs text-slate-200 overflow-x-auto select-text">{{ inspectPayload }}</pre>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>

    <!-- Option 2 Docked Collapsible Bottom Drawer: Logs & Container Shell -->
    <section
      data-testid="service-bottom-drawer"
      class="shrink-0 border-t border-border bg-[#060A14] flex flex-col"
    >
      <div class="h-9 px-4 bg-[#0B1120] border-b border-border/80 flex items-center justify-between gap-2">
        <div class="flex items-center gap-4">
          <button
            type="button"
            data-testid="service-drawer-tab-logs"
            :class="[
              'h-9 text-xs font-mono flex items-center gap-1.5 border-b-2 transition-colors cursor-pointer',
              drawerTab === 'logs'
                ? 'border-primary text-primary font-semibold'
                : 'border-transparent text-muted-foreground hover:text-foreground'
            ]"
            @click="drawerTab = 'logs'; drawerOpen = true"
          >
            <FileText class="w-3.5 h-3.5" />
            <span>Logs ({{ service.containerName }})</span>
          </button>

          <button
            type="button"
            data-testid="service-drawer-tab-shell"
            :class="[
              'h-9 text-xs font-mono flex items-center gap-1.5 border-b-2 transition-colors cursor-pointer',
              drawerTab === 'shell'
                ? 'border-primary text-primary font-semibold'
                : 'border-transparent text-muted-foreground hover:text-foreground'
            ]"
            @click="drawerTab = 'shell'; drawerOpen = true"
          >
            <Terminal class="w-3.5 h-3.5" />
            <span>Container Shell</span>
          </button>
        </div>

        <div class="flex items-center gap-2.5 shrink-0">
          <label
            v-if="drawerTab === 'logs'"
            class="hidden sm:inline-flex items-center gap-1.5 text-[11px] font-mono text-muted-foreground cursor-pointer"
          >
            <span>Follow</span>
            <Switch v-model="followLogs" data-testid="service-logs-follow-switch" />
          </label>

          <button
            type="button"
            data-testid="service-drawer-clear-btn"
            class="text-[11px] font-mono text-muted-foreground hover:text-foreground cursor-pointer"
            @click="handleClearDrawer"
          >
            Clear
          </button>

          <button
            type="button"
            data-testid="service-drawer-toggle-btn"
            :title="drawerOpen ? 'Collapse drawer' : 'Expand drawer'"
            class="w-6 h-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-card cursor-pointer"
            @click="drawerOpen = !drawerOpen"
          >
            <ChevronDown v-if="drawerOpen" class="w-3.5 h-3.5" />
            <ChevronUp v-else class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      <div v-if="drawerOpen" class="h-44 flex flex-col overflow-hidden">
        <!-- Logs Stream -->
        <div
          v-if="drawerTab === 'logs'"
          ref="logsContainerRef"
          data-testid="service-logs-stream"
          class="flex-1 min-h-0 overflow-y-auto px-4 py-2.5 font-mono text-xs leading-relaxed space-y-1 select-text"
        >
          <div v-if="service.logs.length === 0" class="text-muted-foreground py-3">
            No container logs yet.
          </div>
          <div
            v-for="(entry, idx) in service.logs"
            :key="idx"
            class="flex items-start gap-2.5"
          >
            <span class="text-muted-foreground shrink-0">{{ entry.timestamp }}</span>
            <span
              :class="[
                'font-bold shrink-0',
                entry.level === 'ERROR'
                  ? 'text-rose-400'
                  : entry.level === 'WARN'
                    ? 'text-amber-400'
                    : 'text-emerald-400'
              ]"
            >
              [{{ entry.level }}]
            </span>
            <span class="text-slate-200">{{ entry.message }}</span>
          </div>
        </div>

        <!-- Container Shell -->
        <template v-else>
          <div
            ref="shellContainerRef"
            class="flex-1 min-h-0 overflow-y-auto px-4 py-2.5 font-mono text-xs leading-relaxed space-y-0.5 select-text"
          >
            <div
              v-for="(line, idx) in service.shellHistory"
              :key="idx"
              :class="line.startsWith('$') ? 'text-primary font-semibold' : 'text-slate-300'"
            >
              {{ line }}
            </div>
          </div>

          <form
            class="px-4 py-1.5 border-t border-border/80 bg-[#0B1120]/40 flex items-center gap-2 font-mono text-xs shrink-0"
            @submit.prevent="handleShellSubmit"
          >
            <span class="text-primary font-bold">$</span>
            <input
              v-model="shellInput"
              data-testid="service-shell-input"
              type="text"
              placeholder="status | ports | env | clear | help"
              class="flex-1 bg-transparent text-foreground placeholder:text-muted-foreground/60 outline-none"
            />
          </form>
        </template>
      </div>
    </section>

    <Dialog v-model:open="resetDialogOpen">
      <DialogContent data-testid="service-reset-confirm-dialog" class="sm:max-w-[460px] bg-card border-border">
        <DialogHeader>
          <DialogTitle class="flex items-center gap-2 text-base text-amber-400">
            <AlertTriangle class="w-4 h-4 shrink-0" />
            <span>Reset {{ service.name }} (Chạy lại mới tinh)</span>
          </DialogTitle>
          <DialogDescription class="text-xs text-muted-foreground leading-relaxed">
            Thao tác này sẽ dừng và xóa container hiện tại, đồng thời <strong>xóa toàn bộ dữ liệu trong volume</strong> để khởi tạo lại service từ đầu. Các cấu hình port và network hiện tại vẫn được giữ nguyên.
          </DialogDescription>
        </DialogHeader>

        <div class="rounded-lg bg-[#060A14] border border-border p-3 space-y-1.5 font-mono text-[11px]">
          <div class="flex items-center justify-between gap-2">
            <span class="text-muted-foreground">Container:</span>
            <span class="text-foreground">{{ service.containerName }}</span>
          </div>
          <div class="flex items-center justify-between gap-2">
            <span class="text-muted-foreground">Volume bị xóa:</span>
            <span class="text-amber-300 truncate">{{ service.volumeHostPath || "none" }}</span>
          </div>
        </div>

        <DialogFooter class="pt-1">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            :disabled="resetting"
            class="cursor-pointer"
            @click="resetDialogOpen = false"
          >
            Cancel
          </Button>
          <Button
            type="button"
            size="sm"
            data-testid="service-reset-confirm-btn"
            :disabled="resetting"
            class="bg-rose-600 text-white hover:bg-rose-500 font-semibold cursor-pointer"
            @click="handleConfirmReset"
          >
            <RotateCcw :class="['w-3.5 h-3.5 mr-1.5', resetting && 'animate-spin']" />
            <span>{{ resetting ? "Resetting..." : "Xóa volume & Chạy lại" }}</span>
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
    </template>
  </div>
</template>
