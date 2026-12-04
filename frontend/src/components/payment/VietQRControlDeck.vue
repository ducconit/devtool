<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { Events } from "@wailsio/runtime";
import {
  QrCode,
  Play,
  Square,
  Copy,
  Check,
  SlidersHorizontal,
  FolderKey,
  ReceiptText,
  BookOpen,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import VietQRTransactionsTab from "./VietQRTransactionsTab.vue";
import VietQRProjectsTab from "./VietQRProjectsTab.vue";
import VietQRApiGuideTab from "./VietQRApiGuideTab.vue";
import { useWorkspaceStore, type GlobalServiceItem } from "@/composables/useWorkspaceStore";
import {
  GetVietQRServerStatus,
  StartVietQRServer,
  StopVietQRServer,
  UpdateVietQRServerConfig,
  ListVietQRProjects,
  ListSupportedVietQRBanks,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  VietQRBankInfo,
  VietQRProject,
  VietQRServerStatus,
  VietQRTransactionStats,
} from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  service: GlobalServiceItem;
}>();

const { syncVietQRServiceStatus, recordAuditLog } = useWorkspaceStore();

const activeTab = ref<"transactions" | "projects" | "guide">("transactions");
const serverStatus = ref<VietQRServerStatus>({
  running: props.service.enabled,
  bind_host: "127.0.0.1",
  port: 18765,
  base_url: "http://127.0.0.1:18765",
  auto_start: false,
  started_at: "",
  last_error: "",
});
const configPopoverOpen = ref(false);
const draftBindHost = ref("127.0.0.1");
const draftPort = ref(18765);
const draftAutoStart = ref(false);
const toggling = ref(false);
const savingConfig = ref(false);
const copiedBase = ref(false);

const projects = ref<VietQRProject[]>([]);
const banks = ref<VietQRBankInfo[]>([]);
const stats = ref<VietQRTransactionStats>({
  total_count: 0,
  pending_count: 0,
  paid_count: 0,
  failed_callback_count: 0,
  total_paid_amount: 0,
});
const refreshSignal = ref(0);

let unwatchTx: (() => void) | null = null;

function formatVND(val: number): string {
  return new Intl.NumberFormat("vi-VN").format(val || 0) + " ₫";
}

function applyServerStatus(st: VietQRServerStatus) {
  serverStatus.value = st;
  draftBindHost.value = st.bind_host || "127.0.0.1";
  draftPort.value = st.port || 18765;
  draftAutoStart.value = Boolean(st.auto_start);
  syncVietQRServiceStatus(st);
}

async function loadInitial() {
  try {
    const [st, prjs, supportedBanks] = await Promise.all([
      GetVietQRServerStatus(),
      ListVietQRProjects(),
      ListSupportedVietQRBanks(),
    ]);
    if (st) applyServerStatus(st);
    projects.value = Array.isArray(prjs) ? prjs : [];
    banks.value = Array.isArray(supportedBanks) ? supportedBanks : [];
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Không tải được cấu hình VietQR");
  }
}

async function reloadProjects() {
  try {
    const list = await ListVietQRProjects();
    projects.value = Array.isArray(list) ? list : [];
    refreshSignal.value++;
  } catch {
    // ignore
  }
}

async function handleToggleServer() {
  toggling.value = true;
  try {
    const st = serverStatus.value.running ? await StopVietQRServer() : await StartVietQRServer();
    if (st) {
      applyServerStatus(st);
      toast.success(st.running ? `VietQR local server đã chạy tại ${st.base_url}` : "Đã dừng VietQR local server");
      recordAuditLog({
        category: "service",
        severity: st.running ? "success" : "info",
        action: st.running ? "vietqr.server_start" : "vietqr.server_stop",
        target: "VietQR",
        summary: st.running ? `Started VietQR emulator at ${st.base_url}` : "Stopped VietQR emulator",
      });
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Không thể thay đổi trạng thái VietQR server");
  } finally {
    toggling.value = false;
  }
}

async function handleSaveServerConfig() {
  savingConfig.value = true;
  try {
    const st = await UpdateVietQRServerConfig({
      bind_host: draftBindHost.value,
      port: Number(draftPort.value) || 18765,
      auto_start: draftAutoStart.value,
    });
    if (st) {
      applyServerStatus(st);
      toast.success(`Đã cập nhật server (${st.base_url})`);
    }
    configPopoverOpen.value = false;
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Lưu cấu hình thất bại");
  } finally {
    savingConfig.value = false;
  }
}

async function copyBaseUrl() {
  try {
    await navigator.clipboard.writeText(serverStatus.value.base_url);
    copiedBase.value = true;
    setTimeout(() => {
      copiedBase.value = false;
    }, 1400);
    toast.success(`Đã copy ${serverStatus.value.base_url}`);
  } catch {
    toast.error("Không thể copy URL");
  }
}

onMounted(() => {
  void loadInitial();
  try {
    unwatchTx = Events.On("vietqr:tx_updated", () => {
      refreshSignal.value++;
    });
  } catch {
    // fallback in browser preview mode
  }
});

onUnmounted(() => {
  if (unwatchTx) {
    unwatchTx();
    unwatchTx = null;
  }
});
</script>

<template>
  <div data-testid="vietqr-control-deck" class="w-full h-full min-h-0 flex flex-col overflow-hidden bg-background">
    <!-- Top Header & Tabs -->
    <header class="bg-[#0B1120] border-b border-border shrink-0">
      <div class="px-5 py-3 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5 min-w-0">
          <div class="w-8 h-8 rounded-lg bg-primary/15 border border-primary/30 flex items-center justify-center shrink-0">
            <QrCode class="w-4 h-4 text-primary" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h1 class="text-base font-bold tracking-tight text-foreground">Payment • VietQR Local Emulator</h1>
              <span
                data-testid="vietqr-server-status-badge"
                :class="[
                  'inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full font-mono text-[11px] border',
                  serverStatus.running
                    ? 'bg-emerald-500/10 border-emerald-500/30 text-emerald-400'
                    : 'bg-secondary/70 border-border text-muted-foreground'
                ]"
              >
                <span :class="['w-1.5 h-1.5 rounded-full', serverStatus.running ? 'bg-emerald-400' : 'bg-slate-500']"></span>
                {{ serverStatus.running ? "Running" : "Stopped" }}
              </span>
            </div>
            <div class="flex items-center gap-2 font-mono text-[11px] text-muted-foreground mt-0.5">
              <span>Base URL:</span>
              <code data-testid="vietqr-base-url" class="text-primary">{{ serverStatus.base_url }}</code>
              <button
                type="button"
                class="text-muted-foreground hover:text-primary cursor-pointer"
                title="Copy Base URL"
                @click="copyBaseUrl"
              >
                <Check v-if="copiedBase" class="w-3 h-3 text-emerald-400" />
                <Copy v-else class="w-3 h-3" />
              </button>
            </div>
          </div>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <Popover v-model:open="configPopoverOpen">
            <PopoverTrigger as-child>
              <Button
                type="button"
                size="sm"
                variant="outline"
                data-testid="vietqr-server-config-btn"
                class="h-8 px-2.5 text-xs font-mono border-border cursor-pointer"
              >
                <SlidersHorizontal class="w-3.5 h-3.5 mr-1.5" />
                :{{ serverStatus.port }}
              </Button>
            </PopoverTrigger>
            <PopoverContent align="end" class="w-72 p-3.5 bg-[#0B1120] border-border text-foreground space-y-3">
              <div class="text-xs font-bold">Cấu hình HTTP Server</div>
              <div class="space-y-2 text-xs">
                <div class="space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground">Bind Host</label>
                  <select
                    v-model="draftBindHost"
                    class="w-full h-8 px-2 rounded-md bg-[#060A14] border border-border font-mono text-xs"
                  >
                    <option value="127.0.0.1">127.0.0.1 (Localhost)</option>
                    <option value="0.0.0.0">0.0.0.0 (LAN / Containers)</option>
                  </select>
                </div>
                <div class="space-y-1">
                  <label class="text-[11px] font-mono text-muted-foreground">Port</label>
                  <input
                    v-model.number="draftPort"
                    type="number"
                    min="1024"
                    max="65535"
                    class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs"
                  />
                </div>
                <div class="flex items-center justify-between pt-1">
                  <span class="text-[11px] font-mono text-muted-foreground">Auto-start khi mở DevTool</span>
                  <Switch v-model="draftAutoStart" />
                </div>
              </div>
              <div class="flex justify-end gap-2 pt-1">
                <Button type="button" size="sm" variant="ghost" @click="configPopoverOpen = false">Huỷ</Button>
                <Button type="button" size="sm" :disabled="savingConfig" @click="handleSaveServerConfig">
                  {{ savingConfig ? "Đang lưu..." : "Áp dụng" }}
                </Button>
              </div>
            </PopoverContent>
          </Popover>

          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="vietqr-server-toggle-btn"
            :disabled="toggling"
            :class="[
              'h-8 px-3 text-xs font-mono cursor-pointer',
              serverStatus.running
                ? 'border-rose-500/40 text-rose-400 hover:bg-rose-500/10'
                : 'border-emerald-500/40 text-emerald-400 hover:bg-emerald-500/10'
            ]"
            @click="handleToggleServer"
          >
            <Square v-if="serverStatus.running" class="w-3 h-3 mr-1.5" />
            <Play v-else class="w-3 h-3 mr-1.5" />
            {{ toggling ? "Working..." : serverStatus.running ? "Stop Server" : "Start Server" }}
          </Button>
        </div>
      </div>

      <!-- KPI Summary Strip -->
      <div class="px-5 py-2 border-t border-border/60 bg-[#060A14]/70 grid grid-cols-2 sm:grid-cols-5 gap-2 text-xs font-mono">
        <div class="px-2.5 py-1.5 rounded-lg bg-[#0B1120] border border-border/80 flex items-center justify-between">
          <span class="text-muted-foreground">Projects</span>
          <Badge variant="outline" class="border-border text-foreground">{{ projects.length }}</Badge>
        </div>
        <div class="px-2.5 py-1.5 rounded-lg bg-[#0B1120] border border-border/80 flex items-center justify-between">
          <span class="text-muted-foreground">Pending TX</span>
          <Badge variant="outline" class="border-amber-500/40 text-amber-300">{{ stats.pending_count }}</Badge>
        </div>
        <div class="px-2.5 py-1.5 rounded-lg bg-[#0B1120] border border-border/80 flex items-center justify-between">
          <span class="text-muted-foreground">Paid TX</span>
          <Badge variant="outline" class="border-emerald-500/40 text-emerald-400">{{ stats.paid_count }}</Badge>
        </div>
        <div class="px-2.5 py-1.5 rounded-lg bg-[#0B1120] border border-border/80 flex items-center justify-between">
          <span class="text-muted-foreground">CB Failed</span>
          <Badge variant="outline" :class="stats.failed_callback_count > 0 ? 'border-rose-500/40 text-rose-300' : 'border-border text-muted-foreground'">
            {{ stats.failed_callback_count }}
          </Badge>
        </div>
        <div class="px-2.5 py-1.5 rounded-lg bg-[#0B1120] border border-border/80 flex items-center justify-between col-span-2 sm:col-span-1">
          <span class="text-muted-foreground">Paid Volume</span>
          <span class="text-primary font-semibold truncate ml-2">{{ formatVND(stats.total_paid_amount) }}</span>
        </div>
      </div>

      <!-- Navigation Tabs -->
      <nav class="px-5 flex items-center gap-5 border-t border-border/60">
        <button
          type="button"
          data-testid="vietqr-tab-transactions"
          :class="[
            'py-2 text-xs font-medium border-b-2 inline-flex items-center gap-1.5 transition-colors cursor-pointer -mb-px',
            activeTab === 'transactions'
              ? 'border-primary text-primary font-semibold'
              : 'border-transparent text-muted-foreground hover:text-foreground'
          ]"
          @click="activeTab = 'transactions'"
        >
          <ReceiptText class="w-3.5 h-3.5" />
          Transactions
        </button>
        <button
          type="button"
          data-testid="vietqr-tab-projects"
          :class="[
            'py-2 text-xs font-medium border-b-2 inline-flex items-center gap-1.5 transition-colors cursor-pointer -mb-px',
            activeTab === 'projects'
              ? 'border-primary text-primary font-semibold'
              : 'border-transparent text-muted-foreground hover:text-foreground'
          ]"
          @click="activeTab = 'projects'"
        >
          <FolderKey class="w-3.5 h-3.5" />
          Projects &amp; Credentials
        </button>
        <button
          type="button"
          data-testid="vietqr-tab-guide"
          :class="[
            'py-2 text-xs font-medium border-b-2 inline-flex items-center gap-1.5 transition-colors cursor-pointer -mb-px',
            activeTab === 'guide'
              ? 'border-primary text-primary font-semibold'
              : 'border-transparent text-muted-foreground hover:text-foreground'
          ]"
          @click="activeTab = 'guide'"
        >
          <BookOpen class="w-3.5 h-3.5" />
          API Guide
        </button>
      </nav>
    </header>

    <!-- Tab Body -->
    <div class="flex-1 min-h-0 p-4 flex flex-col overflow-hidden">
      <VietQRTransactionsTab
        v-if="activeTab === 'transactions'"
        :projects="projects"
        :banks="banks"
        :refresh-signal="refreshSignal"
        @stats-updated="(s) => (stats = s)"
      />
      <VietQRProjectsTab
        v-else-if="activeTab === 'projects'"
        :projects="projects"
        :banks="banks"
        :server-base-url="serverStatus.base_url"
        @changed="reloadProjects"
      />
      <VietQRApiGuideTab
        v-else
        :projects="projects"
        :server-base-url="serverStatus.base_url"
      />
    </div>
  </div>
</template>
