<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { ScrollText, RefreshCw, Copy, Layers } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const { activeProject, globalServices, refreshGlobalServiceLogs } = useWorkspaceStore();

const levelFilter = ref<"ALL" | "INFO" | "WARN" | "ERROR">("ALL");
const serviceFilter = ref<string>("__all__");
const refreshing = ref(false);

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

const filteredLogs = computed<CombinedLogRow[]>(() => {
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
  refreshing.value = true;
  try {
    await Promise.all(linkedServices.value.map((s) => refreshGlobalServiceLogs(s.id, 100)));
  } finally {
    refreshing.value = false;
  }
}

async function copyLogs() {
  if (filteredLogs.value.length === 0) return;
  const text = filteredLogs.value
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
    void refreshLinkedLogs();
  },
  { immediate: true },
);
</script>

<template>
  <div data-testid="project-logs-view" class="max-w-6xl mx-auto w-full space-y-4">
    <Card class="bg-card border-border overflow-hidden py-0 gap-0">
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
            :disabled="refreshing || linkedServices.length === 0"
            class="h-8 text-xs font-mono border-border cursor-pointer"
            @click="refreshLinkedLogs"
          >
            <RefreshCw :class="['w-3.5 h-3.5 mr-1.5', refreshing && 'animate-spin']" />
            Refresh
          </Button>

          <Button
            type="button"
            size="sm"
            variant="outline"
            :disabled="filteredLogs.length === 0"
            class="h-8 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
            @click="copyLogs"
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
            <div class="text-[11px]">Link services in the Services or Workspace tab to inspect live container logs.</div>
          </div>

          <div v-else-if="filteredLogs.length === 0" class="text-muted-foreground py-6 text-center">
            No container log lines matching {{ levelFilter }}.
          </div>

          <div
            v-for="entry in filteredLogs"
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
