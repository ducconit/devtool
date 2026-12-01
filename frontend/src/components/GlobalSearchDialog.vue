<script setup lang="ts">
import { ref, computed, watch, nextTick } from "vue";
import {
  Search,
  Terminal,
  Layers,
  Database,
  Server,
  ScrollText,
  FolderGit2,
  Plus,
  PanelLeft,
  PanelRight,
  Activity,
  Settings,
  Flame,
  ExternalLink,
  CornerDownLeft,
} from "lucide-vue-next";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";
import { openExternalUrl } from "@/lib/externalUrl";

export interface SearchItem {
  id: string;
  label: string;
  category: "Projects" | "Tool Views" | "Quick Actions" | "Observability";
  description: string;
  icon: any;
  badge?: string;
  projectId?: string;
  targetTab?: string;
  actionId?: string;
  url?: string;
  keywords?: string[];
}

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  (e: "update:open", value: boolean): void;
  (e: "navigate", tabId: string): void;
  (e: "select-project", projectId: string): void;
  (e: "action", actionId: string): void;
}>();

const { projects } = useWorkspaceStore();

const query = ref("");
const selectedIndex = ref(0);
const inputRef = ref<HTMLInputElement | null>(null);

const staticSearchItems: SearchItem[] = [
  {
    id: "nav-workspace",
    label: "Workspace",
    category: "Tool Views",
    description: "Project AI agents, persistent tmux terminals, local stack & linked VPS",
    icon: Terminal,
    badge: "Ctrl+1",
    targetTab: "workspace",
    keywords: ["home", "workspace", "agents", "tmux", "cli", "overview"],
  },
  {
    id: "nav-services",
    label: "Services",
    category: "Tool Views",
    description: "Manage project runtimes, databases, caches, and local *.test TLS routes",
    icon: Layers,
    badge: "Ctrl+2",
    targetTab: "services",
    keywords: ["services", "env", "lerd", "docker", "postgres", "redis", "tls"],
  },
  {
    id: "nav-dsn",
    label: "DB / DSN",
    category: "Tool Views",
    description: "View masked connection strings and 1-click copy project DSNs",
    icon: Database,
    badge: "Ctrl+3",
    targetTab: "dsn",
    keywords: ["db", "dsn", "vault", "postgres", "mysql", "redis"],
  },
  {
    id: "nav-vps",
    label: "VPS / SSH",
    category: "Tool Views",
    description: "Connect to linked SSH hosts and toggle port-forwarding tunnels",
    icon: Server,
    badge: "Ctrl+4",
    targetTab: "vps",
    keywords: ["vps", "ssh", "tunnel", "server", "remote"],
  },
  {
    id: "nav-logs",
    label: "Logs",
    category: "Tool Views",
    description: "Filter project logs and inject diagnostics straight into an AI agent",
    icon: ScrollText,
    badge: "Ctrl+5",
    targetTab: "logs",
    keywords: ["logs", "stream", "errors", "warnings"],
  },
  {
    id: "nav-settings",
    label: "Cài Đặt Hệ Thống (Settings)",
    category: "Tool Views",
    description: "Tùy biến giao diện (Midnight Ice, font), engine ảo hoá và telemetry",
    icon: Settings,
    badge: "Ctrl+,",
    targetTab: "settings",
    keywords: ["settings", "cai dat", "font", "theme", "midnight ice", "podman", "docker", "telemetry"],
  },
  {
    id: "act-add-project",
    label: "New Isolated Project Workspace",
    category: "Quick Actions",
    description: "Create a new isolated workspace with its own stack, domain, and agent panes",
    icon: Plus,
    actionId: "add-project",
    keywords: ["new", "project", "workspace", "create", "add"],
  },
  {
    id: "act-toggle-sidebar",
    label: "Toggle Left Sidebar",
    category: "Quick Actions",
    description: "Expand or collapse the left workspaces sidebar",
    icon: PanelLeft,
    badge: "Ctrl+B",
    actionId: "toggle-sidebar",
    keywords: ["sidebar", "left", "rail", "collapse", "expand", "workspaces"],
  },
  {
    id: "act-toggle-inspector",
    label: "Toggle Right Inspector",
    category: "Quick Actions",
    description: "Show or hide the hardware metrics drawer",
    icon: PanelRight,
    actionId: "toggle-inspector",
    keywords: ["inspector", "sidebar", "right", "panel", "telemetry"],
  },
  {
    id: "obs-jaeger",
    label: "Open Jaeger Tracing UI",
    category: "Observability",
    description: "View distributed trace waterfalls at http://localhost:16686",
    icon: Activity,
    badge: "16686",
    url: "http://localhost:16686",
    keywords: ["jaeger", "trace", "tracing", "latency", "telemetry"],
  },
  {
    id: "obs-pyroscope",
    label: "Open Pyroscope Profiler UI",
    category: "Observability",
    description: "Inspect continuous CPU & memory flamegraphs at http://localhost:4040",
    icon: Flame,
    badge: "4040",
    url: "http://localhost:4040",
    keywords: ["pyroscope", "flamegraph", "cpu", "profiling", "memory"],
  },
];

const allSearchItems = computed<SearchItem[]>(() => {
  const projectItems: SearchItem[] = projects.value.map((p) => ({
    id: `proj-${p.id}`,
    label: p.name,
    category: "Projects",
    description: `${p.branch} • ${p.domain} • ${p.runtime}`,
    icon: FolderGit2,
    badge: p.code,
    projectId: p.id,
    keywords: ["project", "switch", p.name, p.code, p.branch, p.domain],
  }));
  return [...projectItems, ...staticSearchItems];
});

const filteredItems = computed(() => {
  const q = query.value.trim().toLowerCase();
  if (!q) return allSearchItems.value;
  return allSearchItems.value.filter((item) => {
    return (
      item.label.toLowerCase().includes(q) ||
      item.description.toLowerCase().includes(q) ||
      item.category.toLowerCase().includes(q) ||
      (item.keywords && item.keywords.some((k) => k.toLowerCase().includes(q)))
    );
  });
});

interface IndexedSearchItem {
  item: SearchItem;
  flatIndex: number;
}

const groupedItems = computed(() => {
  const groups: Record<string, IndexedSearchItem[]> = {};
  filteredItems.value.forEach((item, flatIndex) => {
    if (!groups[item.category]) {
      groups[item.category] = [];
    }
    groups[item.category].push({ item, flatIndex });
  });
  return groups;
});

watch(
  () => props.open,
  (val) => {
    if (val) {
      query.value = "";
      selectedIndex.value = 0;
      nextTick(() => {
        inputRef.value?.focus();
      });
    }
  },
);

watch(filteredItems, (items) => {
  if (selectedIndex.value >= items.length) {
    selectedIndex.value = Math.max(0, items.length - 1);
  }
});

function handleKeyDown(e: KeyboardEvent) {
  if (filteredItems.value.length === 0) return;

  if (e.key === "ArrowDown") {
    e.preventDefault();
    selectedIndex.value = (selectedIndex.value + 1) % filteredItems.value.length;
    scrollSelectedIntoView();
  } else if (e.key === "ArrowUp") {
    e.preventDefault();
    selectedIndex.value =
      (selectedIndex.value - 1 + filteredItems.value.length) % filteredItems.value.length;
    scrollSelectedIntoView();
  } else if (e.key === "Enter") {
    e.preventDefault();
    const item = filteredItems.value[selectedIndex.value];
    if (item) {
      selectItem(item);
    }
  }
}

function scrollSelectedIntoView() {
  nextTick(() => {
    const el = document.querySelector(`[data-search-idx="${selectedIndex.value}"]`);
    if (el) {
      el.scrollIntoView({ block: "nearest" });
    }
  });
}

function selectItem(item: SearchItem) {
  emit("update:open", false);
  if (item.projectId) {
    emit("select-project", item.projectId);
  } else if (item.targetTab) {
    emit("navigate", item.targetTab);
  } else if (item.actionId) {
    emit("action", item.actionId);
  } else if (item.url) {
    void openExternalUrl(item.url);
  }
}
</script>

<template>
  <Dialog :open="props.open" @update:open="(val) => emit('update:open', val)">
    <DialogContent
      class="sm:max-w-2xl p-0 gap-0 overflow-hidden bg-card/95 backdrop-blur-xl border border-border/80 shadow-2xl rounded-xl text-foreground"
    >
      <DialogHeader class="sr-only">
        <DialogTitle>Global Search &amp; Command Palette</DialogTitle>
      </DialogHeader>

      <div class="flex items-center px-4 py-3 border-b border-border/60 bg-muted/20">
        <Search class="w-4 h-4 text-primary mr-3 shrink-0" />
        <input
          ref="inputRef"
          v-model="query"
          placeholder="Search projects, views, SSH, or actions... (Esc to close)"
          class="flex-1 bg-transparent text-sm text-foreground placeholder:text-muted-foreground/60 outline-none"
          @keydown="handleKeyDown"
        />
        <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
          <kbd class="px-1.5 py-0.5 rounded bg-muted/60 border border-border/60 font-mono text-[10px]">Esc</kbd>
        </div>
      </div>

      <div class="max-h-[400px] overflow-y-auto p-2 space-y-3">
        <div v-if="filteredItems.length === 0" class="py-12 text-center text-muted-foreground">
          <Search class="w-8 h-8 mx-auto mb-2 opacity-30" />
          <p class="text-sm font-medium">No results found for "{{ query }}"</p>
          <p class="text-xs text-muted-foreground/70 mt-1">Try searching for "workspace", "shop-api", "vps", or "settings"</p>
        </div>

        <template v-else>
          <div v-for="(items, category) in groupedItems" :key="category" class="space-y-1">
            <div class="px-2 pt-1.5 text-[10px] font-mono uppercase tracking-wider text-muted-foreground/70 font-semibold">
              {{ category }}
            </div>
            <button
              v-for="{ item, flatIndex } in items"
              :key="item.id"
              :data-search-idx="flatIndex"
              type="button"
              :class="[
                'w-full flex items-center justify-between gap-3 px-3 py-2 rounded-lg text-left transition-all cursor-pointer group',
                flatIndex === selectedIndex
                  ? 'bg-primary/15 text-primary border border-primary/30 shadow-xs'
                  : 'hover:bg-muted/40 text-muted-foreground hover:text-foreground'
              ]"
              @click="selectItem(item)"
              @mouseenter="selectedIndex = flatIndex"
            >
              <div class="flex items-center gap-3 min-w-0">
                <div
                  :class="[
                    'w-7 h-7 rounded-md flex items-center justify-center shrink-0 transition-colors',
                    flatIndex === selectedIndex
                      ? 'bg-primary/20 text-primary'
                      : 'bg-muted/50 text-muted-foreground group-hover:text-foreground'
                  ]"
                >
                  <component :is="item.icon" class="w-4 h-4" />
                </div>
                <div class="min-w-0">
                  <div class="text-xs font-semibold truncate flex items-center gap-2">
                    <span :class="flatIndex === selectedIndex ? 'text-primary' : 'text-foreground'">
                      {{ item.label }}
                    </span>
                    <Badge
                      v-if="item.badge"
                      variant="outline"
                      class="text-[9px] px-1.5 py-0 h-4 font-mono border-primary/30 text-primary/80"
                    >
                      {{ item.badge }}
                    </Badge>
                  </div>
                  <div class="text-[11px] text-muted-foreground/80 truncate">
                    {{ item.description }}
                  </div>
                </div>
              </div>

              <div class="shrink-0 flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                <ExternalLink v-if="item.url" class="w-3.5 h-3.5 text-muted-foreground" />
                <CornerDownLeft v-else class="w-3.5 h-3.5 text-muted-foreground" />
              </div>
            </button>
          </div>
        </template>
      </div>

      <div
        class="px-4 py-2.5 bg-muted/30 border-t border-border/50 flex items-center justify-between text-[11px] text-muted-foreground font-mono"
      >
        <div class="flex items-center gap-3">
          <span class="flex items-center gap-1">
            <kbd class="px-1 py-0.5 bg-muted/80 rounded border border-border/60 text-[10px]">↑</kbd>
            <kbd class="px-1 py-0.5 bg-muted/80 rounded border border-border/60 text-[10px]">↓</kbd>
            Navigate
          </span>
          <span class="flex items-center gap-1">
            <kbd class="px-1 py-0.5 bg-muted/80 rounded border border-border/60 text-[10px]">↵</kbd>
            Select
          </span>
          <span class="flex items-center gap-1">
            <kbd class="px-1 py-0.5 bg-muted/80 rounded border border-border/60 text-[10px]">Esc</kbd>
            Close
          </span>
        </div>
        <div class="text-[10px] text-primary/70 font-semibold tracking-wide">
          DevTool Control Center
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
