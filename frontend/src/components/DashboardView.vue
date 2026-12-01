<script setup lang="ts">
import { ref, onMounted } from "vue";
import {
  LayoutDashboard,
  Terminal,
  Layers,
  Globe,
  Database,
  HardDrive,
  Laptop,
  ShieldCheck,
  Activity,
  ArrowRight,
  Sparkles,
} from "lucide-vue-next";
import { Button } from "@/components/ui/button";
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { GetSystemStats } from "../../bindings/devtool/internal/bridge/devtoolservice";
import type { SystemStats } from "../../bindings/devtool/internal/domain/models";

const systemStats = ref<SystemStats | null>(null);
const loading = ref(false);

const plannedModules = [
  {
    id: "agents",
    title: "Terminal AI Agents",
    description: "Launch, monitor, and configure autonomous CLI assistants (Antigravity, Claude Code, Aider, OpenHands).",
    icon: Terminal,
    status: "Next up",
    badgeColor: "bg-primary/20 text-primary border-primary/30",
  },
  {
    id: "devops",
    title: "DevOps Services",
    description: "Manage local Docker stacks, Cloudflare/ngrok tunnels, mock APIs, and port mappings.",
    icon: Layers,
    status: "Planned",
    badgeColor: "bg-muted text-muted-foreground border-border/50",
  },
  {
    id: "domains",
    title: "Domains & Local DNS",
    description: "Map custom test domains (*.devtool.test) to localhost development ports.",
    icon: Globe,
    status: "Planned",
    badgeColor: "bg-muted text-muted-foreground border-border/50",
  },
  {
    id: "dsn",
    title: "DSN Secrets Vault",
    description: "Store PostgreSQL, Redis, MySQL, and S3 credentials locally with masked viewing and 1-click copy.",
    icon: Database,
    status: "Planned",
    badgeColor: "bg-muted text-muted-foreground border-border/50",
  },
  {
    id: "servers",
    title: "VPS & Remote Servers",
    description: "Keep track of remote SSH servers with automated TCP reachability pings.",
    icon: HardDrive,
    status: "Planned",
    badgeColor: "bg-muted text-muted-foreground border-border/50",
  },
];

async function loadSystemStats() {
  loading.value = true;
  try {
    const stats = await GetSystemStats();
    systemStats.value = stats;
  } catch (err) {
    console.error("Failed to load system stats:", err);
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  loadSystemStats();
});
</script>

<template>
  <div class="w-full space-y-6">
    <!-- Hero Banner -->
    <div class="relative overflow-hidden rounded-xl bg-gradient-to-br from-card via-card/80 to-muted/30 border border-border/80 p-6 shadow-sm">
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
        <div class="space-y-2">
          <div class="inline-flex items-center gap-2 px-2.5 py-0.5 rounded-full bg-primary/10 border border-primary/20 text-primary text-xs font-mono">
            <Sparkles class="w-3.5 h-3.5" />
            <span>100% Localhost • Zero-Cloud Architecture</span>
          </div>
          <h1 class="text-2xl font-bold tracking-tight text-foreground">
            Welcome to DevTool
          </h1>
          <p class="text-sm text-muted-foreground leading-relaxed">
            Your personal workstation command center for autonomous terminal AI agents, local DevOps microservices, DNS routes, DSN secrets, and remote infrastructure.
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <Badge variant="outline" class="px-3 py-1 font-mono text-xs border-primary/30 text-primary bg-primary/5">
            <ShieldCheck class="w-3.5 h-3.5 mr-1.5" />
            100% Offline Privacy
          </Badge>
          <Badge variant="outline" class="px-3 py-1 font-mono text-xs border-border/60 text-muted-foreground">
            <Activity class="w-3.5 h-3.5 mr-1.5 text-green-400" />
            SQLite WAL Active
          </Badge>
        </div>
      </div>
    </div>

    <!-- Machine Overview Stats -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <Card class="bg-card/70 border-border/70 shadow-xs">
        <CardHeader class="pb-2">
          <CardDescription class="text-xs uppercase font-mono tracking-wider">Host OS & Architecture</CardDescription>
          <CardTitle class="text-lg font-bold font-mono text-foreground flex items-center justify-between">
            <span>{{ systemStats?.os || "linux" }} / {{ systemStats?.arch || "amd64" }}</span>
            <Laptop class="w-4 h-4 text-primary" />
          </CardTitle>
        </CardHeader>
        <CardContent class="pt-0">
          <p class="text-xs text-muted-foreground">Local development workstation</p>
        </CardContent>
      </Card>

      <Card class="bg-card/70 border-border/70 shadow-xs">
        <CardHeader class="pb-2">
          <CardDescription class="text-xs uppercase font-mono tracking-wider">CPU Cores</CardDescription>
          <CardTitle class="text-lg font-bold font-mono text-foreground flex items-center justify-between">
            <span>{{ systemStats?.num_cpu || "--" }} Logical Cores</span>
            <Activity class="w-4 h-4 text-green-400" />
          </CardTitle>
        </CardHeader>
        <CardContent class="pt-0">
          <p class="text-xs text-muted-foreground">Multi-threaded execution engine</p>
        </CardContent>
      </Card>

      <Card class="bg-card/70 border-border/70 shadow-xs">
        <CardHeader class="pb-2">
          <CardDescription class="text-xs uppercase font-mono tracking-wider">Memory Allocation</CardDescription>
          <CardTitle class="text-lg font-bold font-mono text-foreground flex items-center justify-between">
            <span>{{ systemStats?.memory_alloc_mb || "--" }} MB</span>
            <ShieldCheck class="w-4 h-4 text-purple-400" />
          </CardTitle>
        </CardHeader>
        <CardContent class="pt-0">
          <p class="text-xs text-muted-foreground">Ultra-lean Go backend footprint</p>
        </CardContent>
      </Card>
    </div>

    <!-- Step-by-Step Implementation Roadmap -->
    <div class="space-y-4 pt-2">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-base font-bold text-foreground tracking-tight">Feature Implementation Roadmap</h2>
          <p class="text-xs text-muted-foreground">Các phân hệ sẽ được triển khai lần lượt từng bước độc lập, sạch sẽ và kỹ lưỡng.</p>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-4">
        <Card
          v-for="item in plannedModules"
          :key="item.id"
          class="bg-card/60 border-border/60 hover:border-primary/40 transition-all duration-200 shadow-xs flex flex-col justify-between"
        >
          <CardHeader class="pb-2">
            <div class="flex items-center justify-between gap-2">
              <div class="w-8 h-8 rounded-lg bg-primary/10 border border-primary/20 flex items-center justify-center text-primary">
                <component :is="item.icon" class="w-4 h-4" />
              </div>
              <Badge variant="outline" :class="['text-[10px] font-mono px-2 py-0.5', item.badgeColor]">
                {{ item.status }}
              </Badge>
            </div>
            <CardTitle class="text-sm font-semibold text-foreground pt-2">
              {{ item.title }}
            </CardTitle>
            <CardDescription class="text-xs text-muted-foreground leading-normal line-clamp-3">
              {{ item.description }}
            </CardDescription>
          </CardHeader>
          <CardContent class="pt-0">
            <div class="pt-2 border-t border-border/40 flex items-center justify-between text-xs text-muted-foreground font-mono">
              <span>devtool/{{ item.id }}</span>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  </div>
</template>
