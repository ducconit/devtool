<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from "vue";
import {
  Radio,
  RefreshCw,
  Send,
  Users,
  Activity,
  Trash2,
  Plug,
  Unplug,
  Plus,
  UserX,
  ChevronDown,
  ChevronUp,
  Copy,
  Check,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import SockudoAppsManager from "@/components/workspace/SockudoAppsManager.vue";
import { useWorkspaceStore, type GlobalServiceItem } from "@/composables/useWorkspaceStore";
import {
  ListSockudoApps,
  CreateSockudoApp,
  UpdateSockudoApp,
  DeleteSockudoApp,
  GetSockudoSnapshot,
  TriggerSockudoEvent,
  TerminateSockudoUser,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  SockudoApp,
  SockudoSnapshot,
  SockudoTriggerResult,
} from "../../../bindings/devtool/internal/domain/models";

interface LiveEventEntry {
  id: number;
  timestamp: string;
  channel: string;
  event: string;
  payload: string;
  kind: "system" | "event" | "error";
}

const props = defineProps<{
  service: GlobalServiceItem;
}>();

const { backendManagedServicesReady } = useWorkspaceStore();

const snapshot = ref<SockudoSnapshot | null>(null);
const apps = ref<SockudoApp[]>([]);
const selectedAppId = ref<string>("");
const savingApp = ref(false);
const loadingSnapshot = ref(false);
const autoRefresh = ref(true);
const showMetricsTable = ref(false);
const copiedKey = ref<string | null>(null);

// Event Tester Form
const triggerChannel = ref("devtool-test");
const triggerEvent = ref("test.message");
const triggerData = ref('{\n  "message": "Hello from DevTool",\n  "source": "sockudo-deck"\n}');
const triggerSocketId = ref("");
const triggering = ref(false);
const lastTriggerResult = ref<SockudoTriggerResult | null>(null);

// Terminate User Form
const terminateUserId = ref("");
const terminating = ref(false);

// Live WebSocket Event Inspector
const wsState = ref<"disconnected" | "connecting" | "connected">("disconnected");
const wsSocketId = ref("");
const subscribeInput = ref("devtool-test");
const subscribedChannels = ref<string[]>([]);
const liveEvents = ref<LiveEventEntry[]>([]);
let wsConn: WebSocket | null = null;
let eventSeq = 0;
let pollTimer: ReturnType<typeof setInterval> | null = null;

function stampNow(): string {
  const d = new Date();
  return [d.getHours(), d.getMinutes(), d.getSeconds()]
    .map((n) => String(n).padStart(2, "0"))
    .join(":");
}

function appendLiveEvent(channel: string, event: string, payload: string, kind: LiveEventEntry["kind"] = "event") {
  eventSeq += 1;
  liveEvents.value.unshift({
    id: eventSeq,
    timestamp: stampNow(),
    channel,
    event,
    payload,
    kind,
  });
  if (liveEvents.value.length > 100) {
    liveEvents.value.length = 100;
  }
}

function buildSeedAppFromService(): SockudoApp {
  return {
    id: props.service.envVars.find((e) => e.key === "SOCKUDO_DEFAULT_APP_ID")?.value || "app-id",
    name: "Default App",
    key: props.service.envVars.find((e) => e.key === "SOCKUDO_DEFAULT_APP_KEY")?.value || "app-key",
    secret: props.service.envVars.find((e) => e.key === "SOCKUDO_DEFAULT_APP_SECRET")?.value || "app-secret",
    enabled: true,
    max_connections: 100000,
    max_client_events_per_second: 1000,
    enable_client_messages: true,
    enable_user_authentication: true,
    allowed_origins: ["*"],
  };
}

const httpPort = computed(() => {
  const p = props.service.ports.find((m) => m.containerPort === 6001) ?? props.service.ports[0];
  return p?.hostPort ?? 6001;
});

const metricsPort = computed(() => {
  const p = props.service.ports.find((m) => m.containerPort === 9601);
  return p?.hostPort ?? 9601;
});

const appsList = computed<SockudoApp[]>(() => {
  if (apps.value.length > 0) return apps.value;
  return [buildSeedAppFromService()];
});

const activeApp = computed<SockudoApp>(() => {
  if (selectedAppId.value) {
    const matched = appsList.value.find((a) => a.id === selectedAppId.value);
    if (matched) return matched;
  }
  return appsList.value.find((a) => a.enabled) ?? appsList.value[0];
});

const resolvedAppID = computed(() => {
  if (selectedAppId.value) {
    const matched = appsList.value.find((a) => a.id === selectedAppId.value);
    if (matched) return matched.id;
  }
  return snapshot.value?.app_id || activeApp.value.id;
});

const resolvedAppKey = computed(() => {
  if (selectedAppId.value) {
    const matched = appsList.value.find((a) => a.id === selectedAppId.value);
    if (matched) return matched.key;
  }
  return snapshot.value?.app_key || activeApp.value.key;
});

const resolvedWsUrl = computed(
  () => `ws://127.0.0.1:${httpPort.value}/app/${encodeURIComponent(resolvedAppKey.value)}?protocol=7&client=devtool&version=1.0.0`,
);

const channelsList = computed(() => snapshot.value?.channels ?? []);
const metricsList = computed(() => snapshot.value?.metrics ?? []);

async function copyText(key: string, value: string) {
  try {
    await navigator.clipboard.writeText(value);
    copiedKey.value = key;
    toast.success(`Copied ${key}`);
    setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = null;
    }, 1500);
  } catch {
    toast.info(value);
  }
}

async function loadApps() {
  if (!backendManagedServicesReady.value) {
    if (apps.value.length === 0) {
      apps.value = [buildSeedAppFromService()];
    }
    if (!selectedAppId.value || !apps.value.some((a) => a.id === selectedAppId.value)) {
      selectedAppId.value = apps.value[0]?.id ?? "";
    }
    return;
  }

  try {
    const list = await ListSockudoApps();
    if (Array.isArray(list) && list.length > 0) {
      apps.value = list;
      if (!selectedAppId.value || !list.some((a) => a.id === selectedAppId.value)) {
        selectedAppId.value = (list.find((a) => a.enabled) ?? list[0]).id;
      }
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to load Sockudo apps");
  }
}

async function fetchSnapshot() {
  if (!props.service.enabled) {
    snapshot.value = null;
    return;
  }
  if (!backendManagedServicesReady.value) {
    const targetApp = activeApp.value;
    snapshot.value = {
      healthy: true,
      health_message: "OK (preview)",
      app_id: targetApp.id,
      app_key: targetApp.key,
      apps: appsList.value,
      http_url: `http://127.0.0.1:${httpPort.value}`,
      ws_url: resolvedWsUrl.value,
      metrics_url: `http://127.0.0.1:${metricsPort.value}/metrics`,
      active_connections: subscribedChannels.value.length,
      total_messages: liveEvents.value.length,
      total_http_requests: 1,
      memory_mb: 18.4,
      channels: subscribedChannels.value.map((name) => ({
        name,
        occupied: true,
        subscription_count: 1,
      })),
      metrics: [],
      fetched_at: stampNow(),
    };
    return;
  }

  loadingSnapshot.value = true;
  try {
    const res = await GetSockudoSnapshot(selectedAppId.value || "");
    snapshot.value = res;
    if (Array.isArray(res.apps) && res.apps.length > 0) {
      apps.value = res.apps;
      if (!selectedAppId.value || !res.apps.some((a) => a.id === selectedAppId.value)) {
        selectedAppId.value = res.app_id || res.apps[0].id;
      }
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to query Sockudo API");
  } finally {
    loadingSnapshot.value = false;
  }
}

function handleSelectApp(appId: string) {
  if (selectedAppId.value === appId) return;
  selectedAppId.value = appId;
  if (wsState.value !== "disconnected") {
    disconnectWS();
    appendLiveEvent("-", "ws:app-switched", `Switched active app to ${appId}`, "system");
  }
  void fetchSnapshot();
}

async function handleCreateApp(newApp: SockudoApp) {
  if (!backendManagedServicesReady.value) {
    if (apps.value.length === 0) apps.value = [buildSeedAppFromService()];
    if (apps.value.some((a) => a.id === newApp.id)) {
      toast.error(`App ID "${newApp.id}" already exists`);
      return;
    }
    apps.value = [...apps.value, newApp];
    selectedAppId.value = newApp.id;
    toast.success(`Created app ${newApp.name}`);
    void fetchSnapshot();
    return;
  }

  savingApp.value = true;
  try {
    const created = await CreateSockudoApp(newApp);
    await loadApps();
    if (created?.id) {
      selectedAppId.value = created.id;
    }
    toast.success(`Created app "${newApp.name}" & synced Sockudo config`);
    void fetchSnapshot();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to create Sockudo app");
  } finally {
    savingApp.value = false;
  }
}

async function handleUpdateApp(updatedApp: SockudoApp) {
  if (!backendManagedServicesReady.value) {
    apps.value = appsList.value.map((a) => (a.id === updatedApp.id ? updatedApp : a));
    toast.success(`Updated app ${updatedApp.name}`);
    void fetchSnapshot();
    return;
  }

  savingApp.value = true;
  try {
    await UpdateSockudoApp(updatedApp);
    await loadApps();
    toast.success(`Updated app "${updatedApp.name}" & synced Sockudo config`);
    void fetchSnapshot();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to update Sockudo app");
  } finally {
    savingApp.value = false;
  }
}

async function handleDeleteApp(appId: string) {
  if (!backendManagedServicesReady.value) {
    if (appsList.value.length <= 1) {
      toast.error("Cannot delete the last Sockudo app");
      return;
    }
    apps.value = appsList.value.filter((a) => a.id !== appId);
    if (selectedAppId.value === appId) {
      selectedAppId.value = apps.value[0]?.id ?? "";
    }
    toast.success(`Deleted app ${appId}`);
    void fetchSnapshot();
    return;
  }

  savingApp.value = true;
  try {
    await DeleteSockudoApp(appId);
    if (selectedAppId.value === appId) {
      selectedAppId.value = "";
    }
    await loadApps();
    toast.success(`Deleted app "${appId}" & synced Sockudo config`);
    void fetchSnapshot();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to delete Sockudo app");
  } finally {
    savingApp.value = false;
  }
}

function selectChannel(channelName: string) {
  triggerChannel.value = channelName;
  subscribeInput.value = channelName;
}

async function handleTriggerEvent() {
  const ch = triggerChannel.value.trim();
  const ev = triggerEvent.value.trim();
  if (!ch || !ev) {
    toast.error("Channel and Event name are required");
    return;
  }

  if (!backendManagedServicesReady.value) {
    lastTriggerResult.value = { status_code: 200, response_body: "{}", duration_ms: 2 };
    appendLiveEvent(ch, ev, triggerData.value, "event");
    toast.success(`Simulated ${ev} -> ${ch}`);
    return;
  }

  triggering.value = true;
  try {
    const res = await TriggerSockudoEvent({
      app_id: resolvedAppID.value,
      channel: ch,
      event: ev,
      data: triggerData.value,
      socket_id: triggerSocketId.value.trim() || undefined,
    });
    lastTriggerResult.value = res;
    toast.success(`Triggered ${ev} on ${ch} (${res.duration_ms}ms)`);
    void fetchSnapshot();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to trigger Sockudo event");
  } finally {
    triggering.value = false;
  }
}

async function handleTerminateUser() {
  const uid = terminateUserId.value.trim();
  if (!uid) return;
  if (!backendManagedServicesReady.value) {
    toast.info(`Simulated terminate connections for user ${uid}`);
    terminateUserId.value = "";
    return;
  }
  terminating.value = true;
  try {
    await TerminateSockudoUser(resolvedAppID.value, uid);
    toast.success(`Terminated connections for user ${uid}`);
    terminateUserId.value = "";
    void fetchSnapshot();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to terminate user connections");
  } finally {
    terminating.value = false;
  }
}

function disconnectWS() {
  if (wsConn) {
    try {
      wsConn.onclose = null;
      wsConn.onerror = null;
      wsConn.onmessage = null;
      wsConn.onopen = null;
      wsConn.close();
    } catch {
      // ignore close errors
    }
    wsConn = null;
  }
  wsState.value = "disconnected";
  wsSocketId.value = "";
  subscribedChannels.value = [];
}

function sendSubscribe(channelName: string) {
  const ch = channelName.trim();
  if (!ch || !wsConn || wsConn.readyState !== WebSocket.OPEN) return;
  wsConn.send(
    JSON.stringify({
      event: "pusher:subscribe",
      data: { channel: ch },
    }),
  );
  if (!subscribedChannels.value.includes(ch)) {
    subscribedChannels.value = [...subscribedChannels.value, ch];
  }
}

function unsubscribeChannel(channelName: string) {
  if (wsConn && wsConn.readyState === WebSocket.OPEN) {
    wsConn.send(
      JSON.stringify({
        event: "pusher:unsubscribe",
        data: { channel: channelName },
      }),
    );
  }
  subscribedChannels.value = subscribedChannels.value.filter((c) => c !== channelName);
  appendLiveEvent(channelName, "pusher:unsubscribe", "Unsubscribed", "system");
}

function handleSubscribeSubmit() {
  const ch = subscribeInput.value.trim();
  if (!ch) return;
  if (wsState.value !== "connected") {
    connectWS(ch);
    return;
  }
  sendSubscribe(ch);
}

function connectWS(autoSubChannel?: string) {
  disconnectWS();
  if (!props.service.enabled || typeof WebSocket === "undefined") return;

  wsState.value = "connecting";
  try {
    const ws = new WebSocket(resolvedWsUrl.value);
    wsConn = ws;

    ws.onopen = () => {
      wsState.value = "connected";
      appendLiveEvent("-", "ws:open", `Connected to ${resolvedWsUrl.value}`, "system");
      const targetCh = autoSubChannel || subscribeInput.value.trim();
      if (targetCh) {
        sendSubscribe(targetCh);
      }
    };

    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(String(ev.data)) as { event?: string; channel?: string; data?: unknown };
        const evName = msg.event || "message";
        if (evName === "pusher:ping") {
          if (ws.readyState === WebSocket.OPEN) {
            ws.send(JSON.stringify({ event: "pusher:pong", data: {} }));
          }
          return;
        }
        if (evName === "pusher:connection_established" && typeof msg.data === "string") {
          try {
            const parsed = JSON.parse(msg.data) as { socket_id?: string };
            if (parsed.socket_id) wsSocketId.value = parsed.socket_id;
          } catch {
            // ignore non-JSON data
          }
        }
        const payloadStr =
          typeof msg.data === "string"
            ? msg.data
            : JSON.stringify(msg.data ?? {}, null, 2);
        appendLiveEvent(
          msg.channel || "-",
          evName,
          payloadStr,
          evName.startsWith("pusher:") ? "system" : "event",
        );
        if (evName === "pusher_internal:subscription_succeeded") {
          void fetchSnapshot();
        }
      } catch {
        appendLiveEvent("-", "raw", String(ev.data), "event");
      }
    };

    ws.onerror = () => {
      appendLiveEvent("-", "ws:error", "WebSocket connection error", "error");
    };

    ws.onclose = (ev) => {
      wsConn = null;
      wsState.value = "disconnected";
      wsSocketId.value = "";
      appendLiveEvent("-", "ws:close", `Closed (code ${ev.code})`, "system");
    };
  } catch (err) {
    wsState.value = "disconnected";
    appendLiveEvent("-", "ws:error", err instanceof Error ? err.message : "Failed to open WebSocket", "error");
  }
}

function stopPolling() {
  if (pollTimer !== null) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
}

watch(
  () => [props.service.enabled, autoRefresh.value, backendManagedServicesReady.value] as const,
  ([enabled, auto]) => {
    stopPolling();
    void loadApps();
    if (!enabled) {
      disconnectWS();
      snapshot.value = null;
      return;
    }
    void fetchSnapshot();
    if (auto) {
      pollTimer = setInterval(() => {
        void fetchSnapshot();
      }, 3000);
    }
  },
  { immediate: true },
);

onMounted(() => {
  void loadApps();
  if (props.service.enabled && backendManagedServicesReady.value) {
    void fetchSnapshot();
  }
});

onUnmounted(() => {
  stopPolling();
  disconnectWS();
});
</script>

<template>
  <div data-testid="sockudo-control-deck" class="flex-1 overflow-y-auto p-5">
    <div class="max-w-6xl mx-auto w-full space-y-4">
      <!-- Live Stats Header Bar -->
      <Card class="bg-card border-border overflow-hidden py-0 gap-0">
        <CardHeader class="px-5 py-3 border-b border-border/80 bg-[#0B1120]/70 flex flex-row flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-2.5 min-w-0">
            <Radio class="w-4 h-4 text-primary shrink-0" />
            <div>
              <CardTitle class="text-sm font-bold flex items-center gap-2">
                <span>Sockudo Realtime Control Deck</span>
                <Badge
                  variant="outline"
                  :class="[
                    'font-mono text-[10px]',
                    snapshot?.healthy
                      ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-400'
                      : 'border-amber-500/40 bg-amber-500/10 text-amber-400'
                  ]"
                >
                  {{ snapshot?.healthy ? `Healthy • ${snapshot.health_message}` : snapshot ? `Offline • ${snapshot.health_message}` : "Probing..." }}
                </Badge>
              </CardTitle>
              <CardDescription class="text-xs font-mono">
                Active App: {{ resolvedAppID }} • Key: {{ resolvedAppKey }} • :{{ httpPort }} (WS/HTTP) • :{{ metricsPort }} (Metrics)
              </CardDescription>
            </div>
          </div>

          <div class="flex items-center gap-2.5 shrink-0">
            <button
              type="button"
              class="h-7 px-2 rounded border border-border bg-[#060A14] hover:border-primary/40 text-[11px] font-mono text-muted-foreground hover:text-foreground flex items-center gap-1 cursor-pointer"
              @click="copyText('WebSocket URL', resolvedWsUrl)"
            >
              <Check v-if="copiedKey === 'WebSocket URL'" class="w-3 h-3 text-emerald-400" />
              <Copy v-else class="w-3 h-3" />
              Copy WS URL
            </button>

            <label class="inline-flex items-center gap-1.5 text-[11px] font-mono text-muted-foreground cursor-pointer">
              <span>Auto 3s</span>
              <Switch v-model="autoRefresh" />
            </label>

            <Button
              type="button"
              size="sm"
              variant="outline"
              data-testid="sockudo-refresh-btn"
              class="h-7 px-2.5 text-xs font-mono border-border cursor-pointer"
              @click="fetchSnapshot"
            >
              <RefreshCw :class="['w-3.5 h-3.5 mr-1', loadingSnapshot && 'animate-spin']" />
              Refresh
            </Button>
          </div>
        </CardHeader>

        <CardContent class="p-4 grid grid-cols-2 lg:grid-cols-4 gap-3 bg-[#060A14]/40">
          <div class="rounded-lg bg-[#060A14] border border-border p-3">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Active Connections</div>
            <div data-testid="sockudo-stat-connections" class="text-lg font-bold font-mono text-primary mt-0.5 tabular-nums">
              {{ snapshot ? Math.round(snapshot.active_connections) : 0 }}
            </div>
          </div>
          <div class="rounded-lg bg-[#060A14] border border-border p-3">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Active Channels</div>
            <div data-testid="sockudo-stat-channels" class="text-lg font-bold font-mono text-foreground mt-0.5 tabular-nums">
              {{ channelsList.length }}
            </div>
          </div>
          <div class="rounded-lg bg-[#060A14] border border-border p-3">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">WS Messages / HTTP</div>
            <div class="text-lg font-bold font-mono text-foreground mt-0.5 tabular-nums">
              {{ snapshot ? `${Math.round(snapshot.total_messages)} / ${Math.round(snapshot.total_http_requests)}` : "0 / 0" }}
            </div>
          </div>
          <div class="rounded-lg bg-[#060A14] border border-border p-3">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Memory RSS</div>
            <div class="text-lg font-bold font-mono text-emerald-400 mt-0.5 tabular-nums">
              {{ snapshot && snapshot.memory_mb > 0 ? `${snapshot.memory_mb.toFixed(1)} MB` : "—" }}
            </div>
          </div>
        </CardContent>
      </Card>

      <!-- Multi-App CRUD Manager -->
      <SockudoAppsManager
        :apps="appsList"
        :selected-app-id="resolvedAppID"
        :http-port="httpPort"
        :busy="savingApp"
        @select="handleSelectApp"
        @create="handleCreateApp"
        @update="handleUpdateApp"
        @delete="handleDeleteApp"
      />

      <!-- Main Split: Channels + Event Tester | Live WebSocket Inspector -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
        <!-- Left Column: Channels & Trigger Event -->
        <div class="lg:col-span-5 space-y-4">
          <!-- Active Channels -->
          <Card data-testid="sockudo-channels-card" class="bg-card border-border overflow-hidden py-0 gap-0">
            <CardHeader class="px-4 py-3 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-2">
              <CardTitle class="text-xs font-bold flex items-center gap-2 uppercase tracking-wider">
                <Users class="w-3.5 h-3.5 text-primary" />
                Active Channels ({{ channelsList.length }})
              </CardTitle>
              <span class="font-mono text-[10px] text-muted-foreground">Click to select</span>
            </CardHeader>

            <CardContent class="p-3 space-y-2">
              <div
                v-if="channelsList.length === 0"
                class="rounded-lg bg-[#060A14] border border-border/80 px-3 py-4 text-center font-mono text-xs text-muted-foreground"
              >
                No occupied channels yet. Connect &amp; subscribe on the right panel.
              </div>

              <button
                v-for="ch in channelsList"
                :key="ch.name"
                type="button"
                :data-testid="`sockudo-channel-${ch.name}`"
                class="w-full px-3 py-2 rounded-lg bg-[#060A14] border border-border hover:border-primary/50 flex items-center justify-between gap-2 text-left cursor-pointer transition-colors"
                @click="selectChannel(ch.name)"
              >
                <div class="flex items-center gap-2 min-w-0">
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 shrink-0"></span>
                  <span class="font-mono text-xs text-foreground truncate">{{ ch.name }}</span>
                </div>
                <div class="flex items-center gap-1.5 shrink-0 font-mono text-[10px]">
                  <Badge v-if="ch.subscription_count" variant="outline" class="border-border text-primary px-1.5 py-0">
                    {{ ch.subscription_count }} subs
                  </Badge>
                  <Badge v-if="ch.user_count" variant="outline" class="border-emerald-500/30 text-emerald-400 px-1.5 py-0">
                    {{ ch.user_count }} users
                  </Badge>
                </div>
              </button>

              <!-- Terminate User Connections -->
              <form class="pt-2 border-t border-border/60 flex items-center gap-2" @submit.prevent="handleTerminateUser">
                <input
                  v-model="terminateUserId"
                  data-testid="sockudo-terminate-user-input"
                  type="text"
                  placeholder="user_id to disconnect..."
                  class="flex-1 h-7 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                />
                <Button
                  type="submit"
                  size="sm"
                  variant="outline"
                  :disabled="terminating || !terminateUserId.trim()"
                  class="h-7 px-2.5 text-[11px] font-mono border-rose-500/30 text-rose-400 hover:bg-rose-500/10 cursor-pointer disabled:opacity-50"
                >
                  <UserX class="w-3 h-3 mr-1" />
                  Kick
                </Button>
              </form>
            </CardContent>
          </Card>

          <!-- Trigger Test Event -->
          <Card data-testid="sockudo-trigger-card" class="bg-card border-border overflow-hidden py-0 gap-0">
            <CardHeader class="px-4 py-3 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-2">
              <CardTitle class="text-xs font-bold flex items-center gap-2 uppercase tracking-wider">
                <Send class="w-3.5 h-3.5 text-primary" />
                Event Tester (POST /apps/{{ resolvedAppID }}/events)
              </CardTitle>
              <Badge
                v-if="lastTriggerResult"
                data-testid="sockudo-trigger-status"
                variant="outline"
                class="font-mono text-[10px] border-emerald-500/40 bg-emerald-500/10 text-emerald-400"
              >
                {{ lastTriggerResult.status_code }} OK • {{ lastTriggerResult.duration_ms }}ms
              </Badge>
            </CardHeader>

            <CardContent class="p-4 space-y-3">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground block">Channel</label>
                  <input
                    v-model="triggerChannel"
                    data-testid="sockudo-trigger-channel"
                    type="text"
                    placeholder="devtool-test"
                    class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                  />
                </div>
                <div class="space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground block">Event Name</label>
                  <input
                    v-model="triggerEvent"
                    data-testid="sockudo-trigger-event"
                    type="text"
                    placeholder="test.message"
                    class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                  />
                </div>
              </div>

              <div class="space-y-1">
                <label class="text-[11px] font-mono text-muted-foreground block">JSON Data Payload</label>
                <textarea
                  v-model="triggerData"
                  data-testid="sockudo-trigger-data"
                  rows="4"
                  class="w-full p-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50 resize-y"
                ></textarea>
              </div>

              <div class="flex items-center justify-between gap-2">
                <input
                  v-model="triggerSocketId"
                  type="text"
                  placeholder="Optional exclude socket_id"
                  class="flex-1 h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                />
                <Button
                  type="button"
                  size="sm"
                  data-testid="sockudo-trigger-btn"
                  :disabled="triggering"
                  class="h-8 px-3 bg-primary text-primary-foreground hover:bg-primary/90 text-xs font-semibold cursor-pointer disabled:opacity-50"
                  @click="handleTriggerEvent"
                >
                  <Send class="w-3.5 h-3.5 mr-1.5" />
                  {{ triggering ? "Sending..." : "Send Event" }}
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>

        <!-- Right Column: Live WebSocket Event Inspector -->
        <div class="lg:col-span-7 flex flex-col">
          <Card data-testid="sockudo-ws-inspector" class="bg-card border-border overflow-hidden py-0 gap-0 flex-1 flex flex-col min-h-[380px]">
            <CardHeader class="px-4 py-3 border-b border-border/80 bg-[#0B1120]/70 flex flex-row flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <Activity class="w-3.5 h-3.5 text-primary shrink-0" />
                <CardTitle class="text-xs font-bold uppercase tracking-wider">Live WebSocket Inspector</CardTitle>
                <Badge
                  variant="outline"
                  :class="[
                    'font-mono text-[10px]',
                    wsState === 'connected'
                      ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-400'
                      : wsState === 'connecting'
                        ? 'border-amber-500/40 text-amber-400'
                        : 'border-border text-muted-foreground'
                  ]"
                >
                  {{ wsState }}{{ wsSocketId ? ` • ${wsSocketId}` : "" }}
                </Badge>
              </div>

              <div class="flex items-center gap-2 shrink-0">
                <Button
                  v-if="wsState === 'connected'"
                  type="button"
                  size="sm"
                  variant="outline"
                  class="h-7 px-2.5 text-xs font-mono border-rose-500/40 text-rose-400 hover:bg-rose-500/10 cursor-pointer"
                  @click="disconnectWS"
                >
                  <Unplug class="w-3.5 h-3.5 mr-1" />
                  Disconnect
                </Button>
                <Button
                  v-else
                  type="button"
                  size="sm"
                  variant="outline"
                  data-testid="sockudo-ws-connect-btn"
                  class="h-7 px-2.5 text-xs font-mono border-emerald-500/40 text-emerald-400 hover:bg-emerald-500/10 cursor-pointer"
                  @click="connectWS()"
                >
                  <Plug class="w-3.5 h-3.5 mr-1" />
                  Connect
                </Button>
                <button
                  type="button"
                  class="h-7 px-2 rounded border border-border text-[11px] font-mono text-muted-foreground hover:text-foreground cursor-pointer flex items-center gap-1"
                  @click="liveEvents = []"
                >
                  <Trash2 class="w-3 h-3" />
                  Clear
                </button>
              </div>
            </CardHeader>

            <!-- Subscribe Channel Bar -->
            <div class="px-4 py-2 bg-[#060A14]/70 border-b border-border/70 flex flex-wrap items-center gap-2">
              <form class="flex items-center gap-1.5 flex-1 min-w-[200px]" @submit.prevent="handleSubscribeSubmit">
                <input
                  v-model="subscribeInput"
                  data-testid="sockudo-ws-subscribe-input"
                  type="text"
                  placeholder="Channel name to subscribe..."
                  class="flex-1 h-7 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                />
                <Button
                  type="submit"
                  size="sm"
                  variant="outline"
                  class="h-7 px-2.5 text-[11px] font-mono border-primary/40 text-primary hover:bg-primary/10 cursor-pointer"
                >
                  <Plus class="w-3 h-3 mr-1" />
                  Subscribe
                </Button>
              </form>

              <div v-if="subscribedChannels.length > 0" class="flex flex-wrap items-center gap-1">
                <button
                  v-for="sub in subscribedChannels"
                  :key="sub"
                  type="button"
                  class="px-2 py-0.5 rounded bg-primary/15 border border-primary/30 font-mono text-[10px] text-primary hover:bg-rose-500/15 hover:border-rose-500/30 hover:text-rose-400 cursor-pointer"
                  title="Click to unsubscribe"
                  @click="unsubscribeChannel(sub)"
                >
                  #{{ sub }} ×
                </button>
              </div>
            </div>

            <!-- Live Event Feed -->
            <div class="flex-1 overflow-y-auto p-3 space-y-2 bg-[#060A14] font-mono text-xs max-h-[340px]">
              <div v-if="liveEvents.length === 0" class="text-muted-foreground text-center py-8">
                Connect &amp; subscribe to a channel to inspect incoming WebSocket events in real time.
              </div>

              <div
                v-for="ev in liveEvents"
                :key="ev.id"
                class="rounded-lg border border-border/80 bg-[#0B1120]/70 p-2.5 space-y-1"
              >
                <div class="flex items-center justify-between gap-2 text-[11px]">
                  <div class="flex items-center gap-2 min-w-0">
                    <span class="text-muted-foreground shrink-0">{{ ev.timestamp }}</span>
                    <span
                      :class="[
                        'font-bold truncate',
                        ev.kind === 'error'
                          ? 'text-rose-400'
                          : ev.kind === 'system'
                            ? 'text-amber-400'
                            : 'text-emerald-400'
                      ]"
                    >
                      {{ ev.event }}
                    </span>
                  </div>
                  <Badge variant="outline" class="border-border text-primary text-[10px] px-1.5 py-0 shrink-0">
                    {{ ev.channel }}
                  </Badge>
                </div>
                <pre class="text-[11px] text-slate-300 whitespace-pre-wrap break-all select-text">{{ ev.payload }}</pre>
              </div>
            </div>
          </Card>
        </div>
      </div>

      <!-- Collapsible Prometheus Metrics Explorer -->
      <Card class="bg-card border-border overflow-hidden py-0 gap-0">
        <button
          type="button"
          class="w-full px-5 py-3 bg-[#0B1120]/70 flex items-center justify-between text-left cursor-pointer hover:bg-[#0B1120]"
          @click="showMetricsTable = !showMetricsTable"
        >
          <span class="text-xs font-bold font-mono flex items-center gap-2 text-foreground">
            <Activity class="w-3.5 h-3.5 text-primary" />
            Prometheus Metrics (:{{ metricsPort }}/metrics • {{ metricsList.length }} samples)
          </span>
          <ChevronUp v-if="showMetricsTable" class="w-4 h-4 text-muted-foreground" />
          <ChevronDown v-else class="w-4 h-4 text-muted-foreground" />
        </button>

        <div v-if="showMetricsTable" class="max-h-60 overflow-y-auto border-t border-border/80 bg-[#060A14]">
          <div v-if="metricsList.length === 0" class="px-5 py-4 text-xs font-mono text-muted-foreground">
            No metrics scraped yet.
          </div>
          <table v-else class="w-full text-left font-mono text-[11px]">
            <tbody>
              <tr
                v-for="(m, idx) in metricsList"
                :key="idx"
                class="border-b border-border/40 last:border-b-0"
              >
                <td class="px-4 py-1.5 text-foreground">{{ m.name }}</td>
                <td class="px-3 py-1.5 text-muted-foreground truncate max-w-xs">{{ m.labels || "-" }}</td>
                <td class="px-4 py-1.5 text-right text-primary tabular-nums">{{ m.value }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </Card>
    </div>
  </div>
</template>
