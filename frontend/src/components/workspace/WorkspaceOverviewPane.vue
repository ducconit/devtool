<script setup lang="ts">
import { ref, computed } from "vue";
import {
  Terminal,
  CornerDownLeft,
  Layers,
  Server,
  Pause,
  Play,
  Send,
  ArrowUpRight,
  Lock,
  Globe,
  Cpu,
  Maximize2,
  Minimize2,
  Database,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const {
  activeProject,
  activeAgent,
  databaseConnections,
  globalServices,
  composerDraft,
  composerTags,
  selectAgent,
  toggleService,
  toggleVpsTunnel,
  toggleComposerTag,
  injectLogsToComposer,
  sendPromptToAgent,
  toggleAgentRunState,
  runProjectCliCommand,
  openDatabaseConnection,
  openGlobalService,
} = useWorkspaceStore();

const cliInput = ref("");
const cliExpanded = ref(false);
const contextChips = ["@file", "@logs", "@dsn", "@vps"];

const linkedDatabases = computed(() =>
  (activeProject.value.linkedDatabaseIds ?? [])
    .map((id) => databaseConnections.value.find((db) => db.id === id))
    .filter((db): db is NonNullable<typeof db> => Boolean(db)),
);

const linkedGlobalServices = computed(() =>
  (activeProject.value.linkedServiceIds ?? [])
    .map((id) => globalServices.value.find((svc) => svc.id === id))
    .filter((svc): svc is NonNullable<typeof svc> => Boolean(svc)),
);

const enabledServicesCount = computed(
  () => activeProject.value.services.filter((s) => s.enabled).length,
);
const runningAgentsCount = computed(
  () => activeProject.value.agents.filter((a) => a.status === "running").length,
);
const onlineVpsCount = computed(
  () => activeProject.value.vpsNodes.filter((v) => v.status === "online").length,
);
const activeTunnelsCount = computed(
  () => activeProject.value.vpsNodes.filter((v) => v.tunnelActive).length,
);

function handleSendPrompt() {
  if (!activeAgent.value || !composerDraft.value.trim()) return;
  sendPromptToAgent(activeProject.value.id, activeAgent.value.id, composerDraft.value);
  toast.success(`Dispatched prompt to ${activeAgent.value.name}`);
}

function handleCliSubmit() {
  if (!cliInput.value.trim()) return;
  runProjectCliCommand(activeProject.value.id, cliInput.value);
  cliInput.value = "";
}

function handleToggleService(serviceId: string) {
  const svc = toggleService(activeProject.value.id, serviceId);
  if (svc) {
    toast.info(`${svc.name} is now ${svc.enabled ? "ON" : "OFF"}`);
  }
}

async function handleCopyDomain() {
  try {
    await navigator.clipboard.writeText(activeProject.value.domain);
    toast.success(`Copied ${activeProject.value.domain}`);
  } catch {
    toast.info(activeProject.value.domain);
  }
}

async function handleCopySsh(hostSpec: string) {
  const cmd = `ssh ${hostSpec}`;
  try {
    await navigator.clipboard.writeText(cmd);
    toast.success(`Copied SSH command: ${cmd}`);
  } catch {
    toast.info(cmd);
  }
}

function handleToggleTunnel(vpsId: string) {
  const node = toggleVpsTunnel(activeProject.value.id, vpsId);
  if (node) {
    toast.success(`${node.name} tunnel ${node.tunnelActive ? "connected" : "closed"} (${node.tunnelSpec})`);
  }
}

function handleSendLogs() {
  injectLogsToComposer(activeProject.value.id);
  toast.info("Attached recent stack logs to agent prompt composer");
}
</script>

<template>
  <div class="w-full h-full min-h-0 flex flex-col gap-3.5">
    <!-- Top Compact Telemetry Ribbon -->
    <div
      data-testid="workspace-telemetry-ribbon"
      class="grid grid-cols-2 xl:grid-cols-4 gap-2.5 shrink-0"
    >
      <div class="bg-[#0B1120] border border-border/80 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0">
        <div class="min-w-0">
          <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Local Stack</div>
          <div class="text-xs font-semibold text-foreground truncate mt-0.5">{{ activeProject.runtime }}</div>
        </div>
        <div class="flex items-center gap-1.5 font-mono text-xs tabular-nums text-emerald-400 shrink-0">
          <Layers class="w-3.5 h-3.5 text-primary" />
          <span>{{ enabledServicesCount }}/{{ activeProject.services.length }}</span>
        </div>
      </div>

      <div class="bg-[#0B1120] border border-border/80 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0">
        <div class="min-w-0">
          <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">AI Agents</div>
          <div class="text-xs font-semibold text-foreground truncate mt-0.5">
            {{ activeAgent?.name || "No active agent" }}
          </div>
        </div>
        <div class="flex items-center gap-1.5 font-mono text-xs tabular-nums text-primary shrink-0">
          <Cpu class="w-3.5 h-3.5" />
          <span>{{ runningAgentsCount }}/{{ activeProject.agents.length }}</span>
        </div>
      </div>

      <div class="bg-[#0B1120] border border-border/80 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0">
        <div class="min-w-0">
          <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Linked VPS</div>
          <div class="text-xs font-semibold text-foreground truncate mt-0.5">
            {{ activeTunnelsCount }} active {{ activeTunnelsCount === 1 ? "tunnel" : "tunnels" }}
          </div>
        </div>
        <div class="flex items-center gap-1.5 font-mono text-xs tabular-nums text-emerald-400 shrink-0">
          <Server class="w-3.5 h-3.5 text-primary" />
          <span>{{ onlineVpsCount }}/{{ activeProject.vpsNodes.length }}</span>
        </div>
      </div>

      <button
        type="button"
        class="bg-[#0B1120] border border-border/80 hover:border-primary/40 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0 text-left transition-colors cursor-pointer"
        title="Click to copy local TLS route"
        @click="handleCopyDomain"
      >
        <div class="min-w-0">
          <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Local Route</div>
          <div class="text-xs font-mono text-emerald-400 truncate mt-0.5">{{ activeProject.domain }}</div>
        </div>
        <div class="flex items-center gap-1.5 shrink-0">
          <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
          <Globe class="w-3.5 h-3.5 text-muted-foreground" />
        </div>
      </button>
    </div>

    <!-- Main Split Cockpit -->
    <div class="flex-1 min-h-0 grid grid-cols-1 lg:grid-cols-12 gap-3.5">
      <!-- LEFT 8 COLS: Primary AI Agents + devtool-cli + Composer -->
      <section
        data-testid="workspace-agents-column"
        class="lg:col-span-8 flex flex-col gap-3 min-h-0 min-w-0"
      >
        <!-- Pane 1: Unified Active AI Agent Console -->
        <div
          v-if="activeAgent"
          data-testid="active-agent-pane"
          class="flex-1 min-h-[190px] flex flex-col rounded-xl border border-border bg-[#060A14] overflow-hidden"
        >
          <div class="px-3 py-2 border-b border-border/80 bg-[#0B1120] flex flex-wrap items-center justify-between gap-2 shrink-0">
            <div class="flex items-center gap-1.5 flex-wrap">
              <button
                v-for="agent in activeProject.agents"
                :key="agent.id"
                type="button"
                :data-testid="`agent-pill-${agent.id}`"
                :class="[
                  'px-2.5 py-1 rounded-md text-xs font-mono transition-colors cursor-pointer border flex items-center gap-1.5',
                  activeAgent.id === agent.id
                    ? 'bg-primary/15 text-primary border-primary/40 font-semibold'
                    : 'bg-[#060A14] text-muted-foreground border-border hover:text-foreground'
                ]"
                @click="selectAgent(agent.id)"
              >
                <span
                  :class="[
                    'w-1.5 h-1.5 rounded-full',
                    agent.status === 'running' ? 'bg-emerald-400 animate-pulse' : 'bg-amber-400'
                  ]"
                ></span>
                <span>{{ agent.name }}</span>
              </button>
            </div>

            <div class="flex items-center gap-2 font-mono text-xs">
              <Badge variant="outline" class="font-mono text-[10px] border-border bg-[#060A14] text-muted-foreground">
                tmux
              </Badge>
              <span class="hidden sm:inline text-[11px] text-muted-foreground">{{ activeAgent.branch }}</span>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                class="h-6 px-2 text-[11px] font-mono text-muted-foreground hover:text-foreground cursor-pointer"
                @click="toggleAgentRunState(activeProject.id, activeAgent.id)"
              >
                <Pause v-if="activeAgent.status === 'running'" class="w-3 h-3 mr-1" />
                <Play v-else class="w-3 h-3 mr-1" />
                {{ activeAgent.status === 'running' ? "Pause" : "Resume" }}
              </Button>
            </div>
          </div>

          <div class="flex-1 overflow-y-auto p-3.5 font-mono text-xs leading-relaxed space-y-1 select-text">
            <div
              v-for="(line, idx) in activeAgent.lines"
              :key="idx"
              :class="[
                'rounded-r py-0.5',
                line.kind === 'diff-add' && 'text-emerald-400 bg-emerald-500/8 border-l-2 border-emerald-400 pl-2 -ml-2',
                line.kind === 'diff-del' && 'text-rose-400 bg-rose-500/8 border-l-2 border-rose-400 pl-2 -ml-2',
                line.kind === 'success' && 'text-emerald-400 font-semibold',
                line.kind === 'prompt' && 'text-primary font-semibold bg-primary/10 border-l-2 border-primary pl-2 -ml-2',
                line.kind === 'cmd' && 'text-primary',
                line.kind === 'info' && 'text-slate-300'
              ]"
            >
              {{ line.text }}
            </div>
          </div>
        </div>

        <!-- Pane 2: Project devtool-cli Shell -->
        <div
          data-testid="project-cli-pane"
          class="shrink-0 flex flex-col rounded-xl border border-border bg-[#060A14] overflow-hidden"
        >
          <div class="px-3 py-1.5 border-b border-border/80 bg-[#0B1120] flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 font-mono text-xs">
              <span class="text-primary font-bold">&gt;_</span>
              <span class="font-semibold text-foreground">devtool-cli</span>
              <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
            </div>
            <div class="flex items-center gap-2">
              <span class="font-mono text-[10px] text-muted-foreground hidden sm:inline">{{ activeProject.path }}</span>
              <button
                type="button"
                class="w-6 h-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-card transition-colors cursor-pointer"
                :title="cliExpanded ? 'Compact CLI height' : 'Expand CLI height'"
                @click="cliExpanded = !cliExpanded"
              >
                <Minimize2 v-if="cliExpanded" class="w-3 h-3" />
                <Maximize2 v-else class="w-3 h-3" />
              </button>
            </div>
          </div>

          <div
            :class="[
              'p-3 font-mono text-xs leading-relaxed text-slate-300 space-y-0.5 overflow-y-auto select-text transition-[max-height] duration-200',
              cliExpanded ? 'max-h-56' : 'max-h-32'
            ]"
          >
            <div
              v-for="(line, idx) in activeProject.cliHistory"
              :key="idx"
              :class="line.startsWith('$') ? 'text-primary font-semibold' : 'text-slate-300'"
            >
              {{ line }}
            </div>
          </div>

          <form
            class="px-3 py-2 border-t border-border/80 bg-[#0B1120]/40 flex items-center gap-2 font-mono text-xs"
            @submit.prevent="handleCliSubmit"
          >
            <span class="text-primary font-bold">$</span>
            <input
              v-model="cliInput"
              data-testid="project-cli-input"
              type="text"
              placeholder="devtool status | help | clear"
              class="flex-1 bg-transparent text-foreground placeholder:text-muted-foreground/60 outline-none"
            />
          </form>
        </div>

        <!-- Pane 3: Docked Prompt Composer -->
        <form
          data-testid="agent-prompt-composer"
          class="shrink-0 rounded-xl bg-card border border-primary/45 focus-within:border-primary focus-within:shadow-[0_0_24px_rgba(147,197,253,0.16)] transition-all p-3 space-y-2"
          @submit.prevent="handleSendPrompt"
        >
          <textarea
            v-model="composerDraft"
            data-testid="agent-prompt-input"
            rows="2"
            :placeholder="`Prompt ${activeAgent?.name || 'agent'} in ${activeProject.name} (${activeProject.branch})...`"
            class="w-full resize-none bg-transparent text-xs text-foreground placeholder:text-muted-foreground/70 outline-none font-mono leading-relaxed"
            @keydown.meta.enter.prevent="handleSendPrompt"
            @keydown.ctrl.enter.prevent="handleSendPrompt"
          ></textarea>

          <div class="flex flex-wrap items-center justify-between gap-2 pt-1.5 border-t border-border/60">
            <div class="flex flex-wrap items-center gap-1.5">
              <button
                v-for="chip in contextChips"
                :key="chip"
                type="button"
                :data-testid="`composer-chip-${chip.slice(1)}`"
                :class="[
                  'px-2 py-0.5 rounded-md font-mono text-[11px] border transition-colors cursor-pointer',
                  composerTags.includes(chip)
                    ? 'bg-primary/20 text-primary border-primary/50 font-semibold'
                    : 'bg-[#060A14] text-muted-foreground border-border hover:text-foreground'
                ]"
                @click="toggleComposerTag(chip)"
              >
                {{ chip }}
              </button>
            </div>

            <Button
              type="submit"
              size="sm"
              data-testid="agent-send-btn"
              class="h-7 px-3 bg-primary text-primary-foreground hover:bg-primary/90 font-semibold text-xs cursor-pointer"
            >
              Send
              <CornerDownLeft class="w-3.5 h-3.5 ml-1" />
            </Button>
          </div>
        </form>
      </section>

      <!-- RIGHT 4 COLS: Operations Dock (Local Stack & Linked VPS) -->
      <section class="lg:col-span-4 flex flex-col gap-3.5 min-h-0 min-w-0 lg:overflow-y-auto pr-0.5">
        <!-- Project Local Stack -->
        <Card data-testid="local-stack-card" class="bg-card border-border overflow-hidden py-0 gap-0 shrink-0">
          <CardHeader class="px-3.5 py-2.5 border-b border-border/80 bg-[#0B1120] flex flex-row items-center justify-between">
            <CardTitle class="text-xs font-bold uppercase tracking-wider flex items-center gap-2">
              <Layers class="w-3.5 h-3.5 text-primary" />
              Project Local Stack
            </CardTitle>
            <span class="font-mono text-[10px] text-muted-foreground truncate max-w-[140px]">
              {{ activeProject.runtime }}
            </span>
          </CardHeader>

          <CardContent class="p-3 space-y-2">
            <div
              v-for="svc in activeProject.services"
              :key="svc.id"
              :data-testid="`stack-service-${svc.id}`"
              class="flex items-center justify-between gap-2 px-3 py-2 rounded-lg bg-[#060A14]/75 border border-border/80 hover:border-primary/30 transition-colors"
            >
              <div class="flex items-center gap-2 min-w-0">
                <span
                  :class="[
                    'w-2 h-2 rounded-full shrink-0',
                    svc.enabled ? 'bg-emerald-400' : 'bg-amber-400'
                  ]"
                ></span>
                <span class="text-xs font-semibold text-foreground truncate">{{ svc.name }}</span>
              </div>

              <div class="flex items-center gap-2.5 shrink-0">
                <span class="font-mono text-[11px] tabular-nums text-muted-foreground">{{ svc.endpoint }}</span>
                <Switch
                  :data-testid="`stack-toggle-${svc.id}`"
                  :model-value="svc.enabled"
                  @update:model-value="handleToggleService(svc.id)"
                />
              </div>
            </div>

            <Button
              type="button"
              variant="outline"
              size="sm"
              data-testid="send-logs-to-agent-btn"
              class="w-full mt-1 border-primary/40 text-primary hover:bg-primary/15 hover:text-primary font-semibold text-xs cursor-pointer"
              @click="handleSendLogs"
            >
              <Send class="w-3.5 h-3.5 mr-1.5" />
              Send Logs to Agent
            </Button>
          </CardContent>
        </Card>

        <!-- Linked Databases & Global Services -->
        <Card
          v-if="linkedDatabases.length > 0 || linkedGlobalServices.length > 0"
          data-testid="workspace-linked-resources"
          class="bg-card border-border overflow-hidden py-0 gap-0 shrink-0"
        >
          <CardHeader class="px-3.5 py-2.5 border-b border-border/80 bg-[#0B1120] flex flex-row items-center justify-between">
            <CardTitle class="text-xs font-bold uppercase tracking-wider flex items-center gap-2">
              <Database class="w-3.5 h-3.5 text-primary" />
              Linked Databases &amp; Services
            </CardTitle>
            <span v-if="activeProject.configSource" class="font-mono text-[10px] text-emerald-400">
              {{ activeProject.configSource }}
            </span>
          </CardHeader>

          <CardContent class="p-3 flex flex-wrap gap-1.5">
            <button
              v-for="db in linkedDatabases"
              :key="db.id"
              type="button"
              :data-testid="`linked-db-chip-${db.id}`"
              class="px-2.5 py-1 rounded-md border border-primary/40 bg-primary/10 hover:bg-primary/20 text-[11px] font-mono text-primary flex items-center gap-1.5 cursor-pointer"
              @click="openDatabaseConnection(db.id)"
            >
              <Database class="w-3 h-3" />
              <span>{{ db.name }}</span>
            </button>

            <button
              v-for="gSvc in linkedGlobalServices"
              :key="gSvc.id"
              type="button"
              :data-testid="`linked-svc-chip-${gSvc.id}`"
              class="px-2.5 py-1 rounded-md border border-emerald-500/40 bg-emerald-500/10 hover:bg-emerald-500/20 text-[11px] font-mono text-emerald-300 flex items-center gap-1.5 cursor-pointer"
              @click="openGlobalService(gSvc.id, 'ui')"
            >
              <span>{{ gSvc.name }}</span>
              <span class="opacity-70">{{ gSvc.endpoint }}</span>
            </button>
          </CardContent>
        </Card>

        <!-- Linked VPS & Deploy -->
        <Card data-testid="linked-vps-card" class="bg-card border-border overflow-hidden py-0 gap-0 shrink-0">
          <CardHeader class="px-3.5 py-2.5 border-b border-border/80 bg-[#0B1120] flex flex-row items-center justify-between">
            <CardTitle class="text-xs font-bold uppercase tracking-wider flex items-center gap-2">
              <Server class="w-3.5 h-3.5 text-primary" />
              Linked VPS &amp; Deploy
            </CardTitle>
            <span class="font-mono text-[10px] tabular-nums text-muted-foreground">
              {{ activeProject.vpsNodes.length }} nodes
            </span>
          </CardHeader>

          <CardContent class="p-3 space-y-2">
            <div
              v-if="activeProject.vpsNodes.length === 0"
              class="px-3 py-4 rounded-lg bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
            >
              No VPS linked to {{ activeProject.name }} yet.
            </div>

            <div
              v-for="node in activeProject.vpsNodes"
              :key="node.id"
              :data-testid="`vps-row-${node.id}`"
              class="p-2.5 rounded-lg bg-[#060A14]/75 border border-border/80 hover:border-primary/30 transition-colors space-y-2"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <span
                    :class="[
                      'w-2 h-2 rounded-full shrink-0',
                      node.status === 'online' ? 'bg-emerald-400' : 'bg-amber-400'
                    ]"
                  ></span>
                  <span class="text-xs font-semibold text-foreground truncate">{{ node.name }}</span>
                </div>
                <span class="font-mono text-[10px] tabular-nums text-primary shrink-0">{{ node.latencyMs }}ms</span>
              </div>

              <div class="flex items-center justify-between gap-2">
                <div class="font-mono text-[11px] text-muted-foreground truncate">
                  {{ node.os }} • {{ node.host }}
                </div>

                <div class="flex items-center gap-1.5 shrink-0">
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    class="h-6 px-2 text-[10px] font-mono border-border hover:border-primary/50 hover:text-primary cursor-pointer"
                    @click="handleCopySsh(`${node.user}@${node.host}`)"
                  >
                    SSH
                    <ArrowUpRight class="w-3 h-3 ml-0.5" />
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    :variant="node.tunnelActive ? 'default' : 'outline'"
                    :class="[
                      'h-6 px-2 text-[10px] font-mono cursor-pointer',
                      node.tunnelActive
                        ? 'bg-primary text-primary-foreground hover:bg-primary/90'
                        : 'border-border hover:border-primary/50'
                    ]"
                    @click="handleToggleTunnel(node.id)"
                  >
                    <Lock class="w-2.5 h-2.5 mr-1" />
                    {{ node.tunnelActive ? "Tunnel ON" : "Tunnel" }}
                  </Button>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>
      </section>
    </div>
  </div>
</template>
