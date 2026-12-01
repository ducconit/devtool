<script setup lang="ts">
import { ref, computed, watch } from "vue";
import {
  Cpu,
  MemoryStick,
  ChevronUp,
  RefreshCw,
  PanelRight,
  Database,
  Container,
  Laptop,
  Activity,
} from "lucide-vue-next";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { GetContainerEngineInfo } from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type { ContainerEngineInfo, SystemStats } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  stats: SystemStats | null;
}>();

const emit = defineEmits<{
  (e: "refresh"): void;
  (e: "open-inspector"): void;
}>();

const open = ref(false);
const refreshing = ref(false);
const engineInfo = ref<ContainerEngineInfo | null>(null);

const displayCores = computed<number>(() => {
  if (props.stats?.num_cpu && props.stats.num_cpu > 0) {
    return props.stats.num_cpu;
  }
  if (typeof navigator !== "undefined" && typeof navigator.hardwareConcurrency === "number" && navigator.hardwareConcurrency > 0) {
    return navigator.hardwareConcurrency;
  }
  return 4;
});

const displayRamShort = computed<string>(() => {
  if (props.stats && (props.stats.memory_alloc_mb > 0 || props.stats.memory_total_mb > 0)) {
    return `${props.stats.memory_alloc_mb} / ${props.stats.memory_total_mb} MB`;
  }
  if (typeof navigator !== "undefined") {
    const devMem = (navigator as Navigator & { deviceMemory?: number }).deviceMemory;
    if (typeof devMem === "number" && devMem > 0) {
      return `${devMem} GB RAM`;
    }
  }
  return "Local RAM";
});

const memoryPercent = computed<number>(() => {
  if (props.stats && props.stats.memory_total_mb > 0) {
    const pct = Math.round((props.stats.memory_alloc_mb / props.stats.memory_total_mb) * 100);
    return Math.min(100, Math.max(8, pct));
  }
  return 32;
});

const displayHostname = computed<string>(() => props.stats?.hostname || "local-workstation");

const displayOsArch = computed<string>(() => {
  if (props.stats?.os) {
    return `${props.stats.os} (${props.stats.arch})`;
  }
  if (typeof navigator !== "undefined" && navigator.platform) {
    return navigator.platform;
  }
  return "Desktop";
});

const displayGoVersion = computed<string>(() =>
  props.stats?.go_version ? `v${props.stats.go_version}` : "v1.27",
);

const engineLabel = computed<string>(() => {
  const info = engineInfo.value;
  if (!info) return "Local Auto";
  if (info.active_engine === "docker") {
    return info.docker_version ? `Docker (${info.docker_version})` : "Docker";
  }
  if (info.active_engine === "podman") {
    return info.podman_version ? `Podman (${info.podman_version})` : "Podman";
  }
  if (info.docker_found) return "Docker Ready";
  if (info.podman_found) return "Podman Ready";
  return "Local Auto";
});

async function handleRefresh() {
  refreshing.value = true;
  emit("refresh");
  try {
    engineInfo.value = await GetContainerEngineInfo();
  } catch {
    // Safe fallback in standalone browser preview without Wails dev bridge
  } finally {
    refreshing.value = false;
  }
}

function handleOpenInspector() {
  open.value = false;
  emit("open-inspector");
}

watch(open, (isOpen) => {
  if (isOpen) {
    void handleRefresh();
  }
});
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <button
        type="button"
        data-testid="status-bar-system-trigger"
        title="View device & runtime status"
        class="h-6 px-2 -ml-1 rounded hover:bg-card/90 text-muted-foreground hover:text-foreground transition-colors flex items-center gap-2 cursor-pointer"
      >
        <span class="inline-flex items-center gap-1.5">
          <Cpu class="w-3 h-3 text-primary shrink-0" />
          <span class="text-slate-300">{{ displayCores }} Cores</span>
        </span>
        <span class="text-border">•</span>
        <span class="inline-flex items-center gap-1.5">
          <MemoryStick class="w-3 h-3 text-emerald-400 shrink-0" />
          <span class="text-slate-300">{{ displayRamShort }}</span>
        </span>
        <ChevronUp :class="['w-3 h-3 opacity-70 transition-transform', open && 'rotate-180']" />
      </button>
    </PopoverTrigger>

    <PopoverContent
      data-testid="status-bar-system-popover"
      side="top"
      align="start"
      :side-offset="8"
      class="w-80 p-0 overflow-hidden bg-card border-border text-foreground shadow-2xl rounded-xl"
    >
      <!-- Header -->
      <div class="px-3.5 py-2.5 border-b border-border/80 bg-[#0B1120] flex items-center justify-between gap-2">
        <div class="flex items-center gap-2 min-w-0">
          <Activity class="w-3.5 h-3.5 text-primary shrink-0" />
          <span class="text-xs font-bold tracking-tight text-foreground truncate">
            Device &amp; Runtime Status
          </span>
          <span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-emerald-500/10 border border-emerald-500/25 font-mono text-[10px] text-emerald-400 shrink-0">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
            Healthy
          </span>
        </div>

        <button
          type="button"
          data-testid="status-bar-system-refresh"
          title="Refresh system telemetry"
          class="w-6 h-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-secondary/60 transition-colors cursor-pointer shrink-0"
          @click="handleRefresh"
        >
          <RefreshCw :class="['w-3.5 h-3.5', refreshing && 'animate-spin']" />
        </button>
      </div>

      <!-- Body -->
      <div class="p-3.5 space-y-3">
        <!-- Hardware Summary Cards -->
        <div class="grid grid-cols-2 gap-2">
          <div class="p-2.5 rounded-lg bg-[#060A14]/80 border border-border/80 space-y-1">
            <div class="flex items-center justify-between text-[11px] text-muted-foreground">
              <span>CPU Cores</span>
              <Cpu class="w-3.5 h-3.5 text-primary" />
            </div>
            <div class="text-sm font-bold font-mono tabular-nums text-foreground">
              {{ displayCores }} Cores
            </div>
            <div class="font-mono text-[10px] text-muted-foreground truncate">
              {{ props.stats?.arch || "x86_64" }}
            </div>
          </div>

          <div class="p-2.5 rounded-lg bg-[#060A14]/80 border border-border/80 space-y-1.5">
            <div class="flex items-center justify-between text-[11px] text-muted-foreground">
              <span>Memory</span>
              <MemoryStick class="w-3.5 h-3.5 text-emerald-400" />
            </div>
            <div class="text-sm font-bold font-mono tabular-nums text-foreground truncate">
              {{ displayRamShort }}
            </div>
            <div class="h-1 w-full rounded-full bg-[#0F172A] overflow-hidden">
              <div
                class="h-full rounded-full bg-primary transition-all duration-300"
                :style="{ width: `${memoryPercent}%` }"
              ></div>
            </div>
          </div>
        </div>

        <!-- Detailed System Rows -->
        <div class="rounded-lg bg-[#060A14]/80 border border-border/80 p-2.5 space-y-1.5 font-mono text-[11px]">
          <div class="flex items-center justify-between gap-2">
            <span class="text-muted-foreground flex items-center gap-1.5">
              <Laptop class="w-3 h-3 shrink-0" />
              Hostname
            </span>
            <span class="text-foreground truncate">{{ displayHostname }}</span>
          </div>

          <div class="flex items-center justify-between gap-2">
            <span class="text-muted-foreground">OS / Arch</span>
            <span class="text-foreground truncate">{{ displayOsArch }}</span>
          </div>

          <div class="flex items-center justify-between gap-2">
            <span class="text-muted-foreground flex items-center gap-1.5">
              <Container class="w-3 h-3 shrink-0" />
              Container Engine
            </span>
            <span class="text-primary truncate">{{ engineLabel }}</span>
          </div>

          <div class="flex items-center justify-between gap-2">
            <span class="text-muted-foreground flex items-center gap-1.5">
              <Database class="w-3 h-3 shrink-0" />
              Storage
            </span>
            <span class="text-emerald-400 inline-flex items-center gap-1">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
              SQLite WAL
            </span>
          </div>

          <div class="flex items-center justify-between gap-2">
            <span class="text-muted-foreground">Runtime</span>
            <span class="text-foreground">Go {{ displayGoVersion }} · Wails v3.1</span>
          </div>
        </div>
      </div>

      <!-- Footer Action -->
      <div class="px-3.5 py-2 border-t border-border/80 bg-[#0B1120]/60 flex items-center justify-end">
        <button
          type="button"
          data-testid="status-bar-open-inspector"
          class="h-7 px-2.5 rounded-md border border-primary/40 bg-primary/10 hover:bg-primary/20 text-primary text-[11px] font-mono font-semibold flex items-center gap-1.5 transition-colors cursor-pointer"
          @click="handleOpenInspector"
        >
          <PanelRight class="w-3.5 h-3.5" />
          Open Inspector
        </button>
      </div>
    </PopoverContent>
  </Popover>
</template>
