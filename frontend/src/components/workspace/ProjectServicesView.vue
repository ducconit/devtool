<script setup lang="ts">
import { computed } from "vue";
import { ExternalLink, Globe, ShieldCheck, ServerCog, Plus, Unlink, Layers } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const {
  activeProject,
  globalServices,
  serviceActionLoading,
  toggleGlobalService,
  toggleProjectLinkedService,
  openGlobalService,
} = useWorkspaceStore();

const linkedGlobalServices = computed(() => {
  const proj = activeProject.value;
  if (!proj) return [];
  const linked = new Set(proj.linkedServiceIds ?? []);
  return globalServices.value.filter((s) => linked.has(s.id));
});

function isLinked(serviceId: string): boolean {
  return Boolean(activeProject.value?.linkedServiceIds.includes(serviceId));
}

async function copyDomainUrl() {
  const domain = activeProject.value?.domain;
  if (!domain) return;
  try {
    await navigator.clipboard.writeText(domain);
    toast.success(`Copied ${domain}`);
  } catch {
    toast.info(domain);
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
    <Card v-if="activeProject" class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-4">
        <div>
          <CardTitle class="text-base flex items-center gap-2">
            <Globe class="w-4 h-4 text-primary" />
            Linked Project Services — {{ activeProject.name }}
          </CardTitle>
          <CardDescription class="text-xs font-mono">
            {{ activeProject.path }} • {{ activeProject.runtime }}
          </CardDescription>
        </div>

        <div class="flex items-center gap-2">
          <Badge
            variant="outline"
            :class="[
              'font-mono text-xs',
              activeProject.useHttps
                ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-400'
                : 'border-border text-muted-foreground'
            ]"
          >
            <ShieldCheck v-if="activeProject.useHttps" class="w-3.5 h-3.5 mr-1" />
            {{ activeProject.useHttps ? "HTTPS Enabled" : "HTTP (No TLS)" }}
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
          v-if="linkedGlobalServices.length === 0"
          class="p-5 rounded-xl bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono space-y-1"
        >
          <Layers class="w-5 h-5 mx-auto text-muted-foreground/70" />
          <div>No services linked to {{ activeProject.name }} yet.</div>
          <div class="text-[11px]">Use "Link to Project" on any Workstation Global Service below.</div>
        </div>

        <div
          v-for="svc in linkedGlobalServices"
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
                v{{ svc.version }} • {{ svc.containerName }} • {{ svc.endpoint }}
              </div>
            </div>
          </div>

          <div class="flex items-center gap-3 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="h-7 px-2.5 text-xs font-mono border-border hover:border-primary/40 cursor-pointer"
              @click="openGlobalService(svc.id, 'ui')"
            >
              Open
              <ExternalLink class="w-3 h-3 ml-1" />
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              class="h-7 px-2 text-xs font-mono text-muted-foreground hover:text-rose-300 cursor-pointer"
              @click="toggleProjectLinkedService(activeProject.id, svc.id)"
            >
              <Unlink class="w-3.5 h-3.5 mr-1" />
              Unlink
            </Button>
            <Switch
              :disabled="Boolean(serviceActionLoading[svc.id])"
              :model-value="svc.enabled"
              @update:model-value="handleToggleGlobalService(svc.id)"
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
            Shared local infrastructure containers synced with the sidebar Services group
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

          <div class="flex items-center gap-3 shrink-0">
            <Badge variant="outline" class="font-mono text-xs border-border text-primary">
              {{ svc.endpoint }}
            </Badge>
            <Button
              v-if="activeProject"
              type="button"
              size="sm"
              variant="outline"
              :class="[
                'h-7 px-2.5 text-[11px] font-mono cursor-pointer',
                isLinked(svc.id)
                  ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-300'
                  : 'border-border text-muted-foreground hover:border-primary/40 hover:text-primary'
              ]"
              @click="toggleProjectLinkedService(activeProject.id, svc.id)"
            >
              <Plus v-if="!isLinked(svc.id)" class="w-3 h-3 mr-1" />
              {{ isLinked(svc.id) ? "Linked" : "Link" }}
            </Button>
            <Switch
              :disabled="Boolean(serviceActionLoading[svc.id])"
              :model-value="svc.enabled"
              @update:model-value="handleToggleGlobalService(svc.id)"
            />
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
