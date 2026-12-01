<script setup lang="ts">
import { ref } from "vue";
import { Copy, Check, Database, Eye, EyeOff } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const { activeProject } = useWorkspaceStore();
const revealedIds = ref<Record<string, boolean>>({});
const copiedId = ref<string | null>(null);

function maskDsn(raw: string): string {
  return raw.replace(/:\/\/([^:]+):([^@]+)@/, "://$1:••••••••@");
}

function toggleReveal(id: string) {
  revealedIds.value = { ...revealedIds.value, [id]: !revealedIds.value[id] };
}

async function copyDsn(id: string, name: string, raw: string) {
  try {
    await navigator.clipboard.writeText(raw);
    copiedId.value = id;
    toast.success(`Copied DSN: ${name}`);
    setTimeout(() => {
      if (copiedId.value === id) copiedId.value = null;
    }, 2000);
  } catch {
    toast.error("Failed to copy DSN");
  }
}
</script>

<template>
  <div data-testid="project-dsn-view" class="max-w-6xl mx-auto w-full space-y-4">
    <Card class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70">
        <CardTitle class="text-base flex items-center gap-2">
          <Database class="w-4 h-4 text-primary" />
          DB &amp; DSN Vault — {{ activeProject.name }}
        </CardTitle>
        <CardDescription class="text-xs">
          Isolated connection strings scoped to {{ activeProject.name }} ({{ activeProject.branch }})
        </CardDescription>
      </CardHeader>

      <CardContent class="p-5 space-y-3">
        <div
          v-if="activeProject.dsns.length === 0"
          class="p-6 rounded-xl bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
        >
          No DSN records configured for {{ activeProject.name }}.
        </div>

        <div
          v-for="rec in activeProject.dsns"
          :key="rec.id"
          class="p-4 rounded-xl bg-[#060A14]/75 border border-border hover:border-primary/30 transition-colors flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <div class="space-y-1 min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-foreground">{{ rec.name }}</span>
              <Badge variant="outline" class="font-mono text-[10px] border-primary/40 text-primary">
                {{ rec.serviceType }}
              </Badge>
              <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground">
                {{ rec.environment }}
              </Badge>
            </div>
            <div class="font-mono text-xs text-slate-300 truncate select-text">
              {{ revealedIds[rec.id] ? rec.rawDsn : maskDsn(rec.rawDsn) }}
            </div>
            <p class="text-[11px] text-muted-foreground">{{ rec.notes }}</p>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="h-8 px-2.5 text-xs font-mono border-border cursor-pointer"
              @click="toggleReveal(rec.id)"
            >
              <EyeOff v-if="revealedIds[rec.id]" class="w-3.5 h-3.5 mr-1" />
              <Eye v-else class="w-3.5 h-3.5 mr-1" />
              {{ revealedIds[rec.id] ? "Hide" : "Reveal" }}
            </Button>
            <Button
              type="button"
              size="sm"
              class="h-8 px-3 text-xs font-mono bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
              @click="copyDsn(rec.id, rec.name, rec.rawDsn)"
            >
              <Check v-if="copiedId === rec.id" class="w-3.5 h-3.5 mr-1" />
              <Copy v-else class="w-3.5 h-3.5 mr-1" />
              {{ copiedId === rec.id ? "Copied" : "Copy DSN" }}
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
