<script setup lang="ts">
import { ref, onMounted } from "vue";
import {
  PanelRightClose,
  Cpu,
  MemoryStick,
  Laptop,
  Shield,
  Zap,
  Activity,
  Copy,
  Check,
  RefreshCw,
} from "lucide-vue-next";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { toast } from "vue-sonner";
import { GetSystemStats } from "../../bindings/devtool/internal/bridge/devtoolservice";
import type { SystemStats } from "../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  (e: "close"): void;
  (e: "refresh-all"): void;
}>();

const stats = ref<SystemStats | null>(null);
const loading = ref(false);
const copiedKey = ref<string | null>(null);

async function loadStats() {
  loading.value = true;
  try {
    const res = await GetSystemStats();
    stats.value = res;
  } catch (err) {
    console.error("Failed to load right sidebar stats:", err);
  } finally {
    loading.value = false;
  }
}

async function copyQuick(key: string, text: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedKey.value = key;
    toast.success(`Copied: ${key}`);
    setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = null;
    }, 2000);
  } catch {
    toast.error("Failed to copy");
  }
}

onMounted(() => {
  loadStats();
});
</script>

<template>
  <aside
    :class="[
      'h-full flex flex-col border-l border-border/80 bg-card/70 backdrop-blur-md transition-all duration-300 ease-in-out shrink-0 select-none overflow-hidden',
      props.open ? 'w-80 opacity-100' : 'w-0 opacity-0 pointer-events-none border-l-0'
    ]"
  >
    <!-- Right Sidebar Header -->
    <div class="h-10 border-b border-border/70 px-4 flex items-center justify-between shrink-0">
      <div class="flex items-center gap-2">
        <Activity class="w-4 h-4 text-primary" />
        <span class="font-semibold text-xs tracking-wider uppercase text-foreground">Inspector & Monitor</span>
      </div>

      <div class="flex items-center gap-1">
        <Button size="sm" variant="ghost" class="h-7 w-7 p-0 text-muted-foreground hover:text-foreground cursor-pointer" @click="loadStats">
          <RefreshCw :class="['w-3.5 h-3.5', loading && 'animate-spin']" />
        </Button>
        <Button size="sm" variant="ghost" class="h-7 w-7 p-0 text-muted-foreground hover:text-foreground cursor-pointer" @click="emit('close')">
          <PanelRightClose class="w-4 h-4" />
        </Button>
      </div>
    </div>

    <!-- Right Sidebar Body -->
    <div class="flex-1 overflow-y-auto p-4 space-y-4">
      <!-- Live Metrics Mini-Cards -->
      <div class="space-y-2">
        <span class="text-[11px] font-mono uppercase text-muted-foreground tracking-wider block">Live Telemetry</span>

        <div v-if="stats" class="grid grid-cols-2 gap-2">
          <div class="p-3 rounded-lg bg-muted/40 border border-border/50">
            <div class="flex items-center justify-between text-xs text-muted-foreground mb-1">
              <span>CPU Cores</span>
              <Cpu class="w-3.5 h-3.5 text-emerald-400" />
            </div>
            <div class="text-lg font-bold font-mono text-foreground">{{ stats.num_cpu }} Cores</div>
          </div>

          <div class="p-3 rounded-lg bg-muted/40 border border-border/50">
            <div class="flex items-center justify-between text-xs text-muted-foreground mb-1">
              <span>RAM Alloc</span>
              <MemoryStick class="w-3.5 h-3.5 text-amber-400" />
            </div>
            <div class="text-lg font-bold font-mono text-foreground">{{ stats.memory_alloc_mb }} MB</div>
          </div>
        </div>

        <div v-if="stats" class="p-2.5 rounded-lg bg-muted/30 border border-border/40 text-xs font-mono space-y-1 text-muted-foreground">
          <div class="flex justify-between">
            <span>OS / Arch:</span>
            <span class="text-foreground capitalize">{{ stats.os }} ({{ stats.arch }})</span>
          </div>
          <div class="flex justify-between">
            <span>Go Runtime:</span>
            <span class="text-foreground">v{{ stats.go_version }}</span>
          </div>
          <div class="flex justify-between">
            <span>Desktop:</span>
            <span class="text-foreground">Wails v3.1</span>
          </div>
        </div>
      </div>

      <!-- Quick DSN Snippets -->
      <div class="space-y-2">
        <span class="text-[11px] font-mono uppercase text-muted-foreground tracking-wider block">Quick Connection Snippets</span>
        <div class="space-y-1.5">
          <button
            type="button"
            class="w-full text-left p-2.5 rounded-lg bg-muted/40 hover:bg-muted/70 border border-border/50 transition-colors flex items-center justify-between group text-xs font-mono"
            @click="copyQuick('Local Postgres', 'postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable')"
          >
            <div>
              <div class="font-semibold text-foreground">Local Postgres</div>
              <div class="text-[10px] text-muted-foreground">127.0.0.1:5432</div>
            </div>
            <Check v-if="copiedKey === 'Local Postgres'" class="w-3.5 h-3.5 text-emerald-400" />
            <Copy v-else class="w-3.5 h-3.5 text-muted-foreground group-hover:text-foreground" />
          </button>

          <button
            type="button"
            class="w-full text-left p-2.5 rounded-lg bg-muted/40 hover:bg-muted/70 border border-border/50 transition-colors flex items-center justify-between group text-xs font-mono"
            @click="copyQuick('Local Redis', 'redis://127.0.0.1:6379/0')"
          >
            <div>
              <div class="font-semibold text-foreground">Local Redis</div>
              <div class="text-[10px] text-muted-foreground">127.0.0.1:6379</div>
            </div>
            <Check v-if="copiedKey === 'Local Redis'" class="w-3.5 h-3.5 text-emerald-400" />
            <Copy v-else class="w-3.5 h-3.5 text-muted-foreground group-hover:text-foreground" />
          </button>
        </div>
      </div>

      <!-- Security Guarantee -->
      <div class="p-3.5 rounded-xl border border-emerald-500/20 bg-emerald-500/5 space-y-1.5">
        <div class="flex items-center gap-1.5 text-xs font-semibold text-emerald-400">
          <Shield class="w-3.5 h-3.5" />
          <span>Zero-Cloud Security</span>
        </div>
        <p class="text-[11px] text-muted-foreground leading-relaxed">
          DevTool stores all records in local SQLite with WAL mode. No credentials or telemetry ever leave your workstation.
        </p>
      </div>
    </div>
  </aside>
</template>
