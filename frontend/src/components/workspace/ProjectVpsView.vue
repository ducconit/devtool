<script setup lang="ts">
import { Copy, Lock, Server, Terminal } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const { activeProject, toggleVpsTunnel } = useWorkspaceStore();

async function copySshCommand(user: string, host: string, port: number) {
  const cmd = port === 22 ? `ssh ${user}@${host}` : `ssh -p ${port} ${user}@${host}`;
  try {
    await navigator.clipboard.writeText(cmd);
    toast.success(`Copied: ${cmd}`);
  } catch {
    toast.info(cmd);
  }
}
</script>

<template>
  <div data-testid="project-vps-view" class="max-w-6xl mx-auto w-full space-y-4">
    <Card class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70">
        <CardTitle class="text-base flex items-center gap-2">
          <Server class="w-4 h-4 text-primary" />
          Linked VPS &amp; SSH Hosts — {{ activeProject.name }}
        </CardTitle>
        <CardDescription class="text-xs">
          Manage SSH targets, latency telemetry, and local port-forwarding tunnels
        </CardDescription>
      </CardHeader>

      <CardContent class="p-5 space-y-3">
        <div
          v-if="activeProject.vpsNodes.length === 0"
          class="p-6 rounded-xl bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
        >
          No remote VPS nodes attached to {{ activeProject.name }}.
        </div>

        <div
          v-for="node in activeProject.vpsNodes"
          :key="node.id"
          class="p-4 rounded-xl bg-[#060A14]/75 border border-border hover:border-primary/30 transition-colors flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <span
                :class="[
                  'w-2.5 h-2.5 rounded-full',
                  node.status === 'online' ? 'bg-emerald-400' : 'bg-amber-400'
                ]"
              ></span>
              <span class="text-sm font-semibold text-foreground">{{ node.name }}</span>
              <Badge variant="outline" class="font-mono text-[10px] border-border text-primary">
                {{ node.latencyMs }}ms
              </Badge>
              <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground">
                {{ node.os }}
              </Badge>
            </div>
            <div class="font-mono text-xs text-muted-foreground pl-4">
              ssh {{ node.user }}@{{ node.host }}:{{ node.port }} • forward {{ node.tunnelSpec }}
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="h-8 px-3 text-xs font-mono border-border cursor-pointer"
              @click="copySshCommand(node.user, node.host, node.port)"
            >
              <Terminal class="w-3.5 h-3.5 mr-1.5 text-primary" />
              Copy SSH
              <Copy class="w-3 h-3 ml-1.5 text-muted-foreground" />
            </Button>

            <Button
              type="button"
              size="sm"
              :class="[
                'h-8 px-3 text-xs font-mono cursor-pointer',
                node.tunnelActive
                  ? 'bg-primary text-primary-foreground hover:bg-primary/90 font-semibold'
                  : 'bg-card border border-border text-foreground hover:border-primary/50'
              ]"
              @click="toggleVpsTunnel(activeProject.id, node.id)"
            >
              <Lock class="w-3.5 h-3.5 mr-1.5" />
              {{ node.tunnelActive ? "Tunnel Active" : "Open Tunnel" }}
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
