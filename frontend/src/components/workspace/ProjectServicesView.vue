<script setup lang="ts">
import { ExternalLink, Globe, ShieldCheck, ServerCog } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const { activeProject, globalServices, toggleService, toggleGlobalService } = useWorkspaceStore();

async function copyDomainUrl() {
  try {
    await navigator.clipboard.writeText(activeProject.value.domain);
    toast.success(`Copied ${activeProject.value.domain}`);
  } catch {
    toast.info(activeProject.value.domain);
  }
}

async function handleToggleGlobalService(serviceId: string) {
  try {
    const svc = await toggleGlobalService(serviceId);
    if (svc) {
      toast.info(`${svc.name} (${svc.endpoint}) is now ${svc.enabled ? "ON" : "OFF"}`);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to toggle service container");
  }
}
</script>

<template>
  <div data-testid="project-services-view" class="max-w-6xl mx-auto w-full space-y-4">
    <Card class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-4">
        <div>
          <CardTitle class="text-base flex items-center gap-2">
            <Globe class="w-4 h-4 text-primary" />
            Local Environment &amp; Services — {{ activeProject.name }}
          </CardTitle>
          <CardDescription class="text-xs font-mono">
            {{ activeProject.path }} • {{ activeProject.runtime }}
          </CardDescription>
        </div>

        <div class="flex items-center gap-2">
          <Badge variant="outline" class="font-mono text-xs border-emerald-500/30 bg-emerald-500/10 text-emerald-400">
            <ShieldCheck class="w-3.5 h-3.5 mr-1" />
            Local TLS Active
          </Badge>
          <Button
            type="button"
            size="sm"
            variant="outline"
            class="h-8 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
            @click="copyDomainUrl"
          >
            {{ activeProject.domain }}
            <ExternalLink class="w-3.5 h-3.5 ml-1.5" />
          </Button>
        </div>
      </CardHeader>

      <CardContent class="p-5 space-y-2.5">
        <div
          v-for="svc in activeProject.services"
          :key="svc.id"
          class="flex items-center justify-between gap-4 px-4 py-3 rounded-xl bg-[#060A14]/75 border border-border hover:border-primary/30 transition-colors"
        >
          <div class="flex items-center gap-3 min-w-0">
            <span
              :class="[
                'w-2.5 h-2.5 rounded-full shrink-0',
                svc.enabled ? 'bg-emerald-400' : 'bg-slate-500'
              ]"
            ></span>
            <div>
              <div class="text-sm font-semibold text-foreground">{{ svc.name }}</div>
              <div class="text-xs font-mono text-muted-foreground">
                type={{ svc.kind }} • version={{ svc.version }}
              </div>
            </div>
          </div>

          <div class="flex items-center gap-4 shrink-0">
            <Badge variant="outline" class="font-mono text-xs border-border text-primary">
              {{ svc.endpoint }}
            </Badge>
            <Switch
              :model-value="svc.enabled"
              @update:model-value="toggleService(activeProject.id, svc.id)"
            />
          </div>
        </div>
      </CardContent>
    </Card>

    <Card data-testid="global-services-card" class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-4">
        <div>
          <CardTitle class="text-base flex items-center gap-2">
            <ServerCog class="w-4 h-4 text-primary" />
            Workstation Global Services
          </CardTitle>
          <CardDescription class="text-xs font-mono">
            Shared local infrastructure synced with the sidebar Services group
          </CardDescription>
        </div>
        <Badge variant="outline" class="font-mono text-xs border-border text-muted-foreground">
          {{ globalServices.filter((s) => s.enabled).length }}/{{ globalServices.length }} running
        </Badge>
      </CardHeader>

      <CardContent class="p-5 space-y-2.5">
        <div
          v-for="svc in globalServices"
          :key="svc.id"
          :data-testid="`global-service-card-row-${svc.id}`"
          class="flex items-center justify-between gap-4 px-4 py-3 rounded-xl bg-[#060A14]/75 border border-border hover:border-primary/30 transition-colors"
        >
          <div class="flex items-center gap-3 min-w-0">
            <span
              :class="[
                'w-2.5 h-2.5 rounded-full shrink-0',
                svc.enabled ? 'bg-emerald-400' : 'bg-slate-500'
              ]"
            ></span>
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <span class="text-sm font-semibold text-foreground">{{ svc.name }}</span>
                <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground uppercase">
                  {{ svc.category }}
                </Badge>
              </div>
              <div class="text-xs font-mono text-muted-foreground truncate">
                v{{ svc.version }} • {{ svc.description }}
              </div>
            </div>
          </div>

          <div class="flex items-center gap-4 shrink-0">
            <Badge variant="outline" class="font-mono text-xs border-border text-primary">
              {{ svc.endpoint }}
            </Badge>
            <Switch
              :model-value="svc.enabled"
              @update:model-value="handleToggleGlobalService(svc.id)"
            />
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
