<script setup lang="ts">
import { ref, computed } from "vue";
import { ScrollText, Send } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const { activeProject, injectLogsToComposer } = useWorkspaceStore();
const levelFilter = ref<"ALL" | "INFO" | "WARN" | "ERROR">("ALL");

const filteredLogs = computed(() => {
  if (levelFilter.value === "ALL") return activeProject.value.logs;
  return activeProject.value.logs.filter((l) => l.level === levelFilter.value);
});

function handleSendFiltered() {
  const snippet = filteredLogs.value
    .slice(0, 3)
    .map((l) => `[${l.timestamp} ${l.level}] ${l.source}: ${l.message}`)
    .join(" | ");
  injectLogsToComposer(activeProject.value.id, snippet || undefined);
  toast.success("Attached filtered logs to Workspace agent composer");
}
</script>

<template>
  <div data-testid="project-logs-view" class="max-w-6xl mx-auto w-full space-y-4">
    <Card class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <CardTitle class="text-base flex items-center gap-2">
            <ScrollText class="w-4 h-4 text-primary" />
            Runtime &amp; Agent Logs — {{ activeProject.name }}
          </CardTitle>
          <CardDescription class="text-xs">
            Real-time isolated log stream for containers, proxy routes, SSH probes, and agents
          </CardDescription>
        </div>

        <div class="flex flex-wrap items-center gap-2">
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
            class="h-8 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
            @click="handleSendFiltered"
          >
            <Send class="w-3.5 h-3.5 mr-1.5" />
            Send to Agent
          </Button>
        </div>
      </CardHeader>

      <CardContent class="p-5">
        <div class="rounded-xl bg-[#060A14] border border-border p-4 font-mono text-xs space-y-1.5 max-h-[460px] overflow-y-auto select-text">
          <div v-if="filteredLogs.length === 0" class="text-muted-foreground py-4 text-center">
            No log entries matching {{ levelFilter }}.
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
            <span class="text-emerald-400 shrink-0">{{ entry.source }}</span>
            <span class="text-slate-200">{{ entry.message }}</span>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
