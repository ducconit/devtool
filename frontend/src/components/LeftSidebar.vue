<script setup lang="ts">
import { ref, computed, type Component } from "vue";
import {
  LayoutDashboard,
  Search,
  PanelLeftClose,
  PanelLeftOpen,
} from "lucide-vue-next";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export interface NavItem {
  id: string;
  label: string;
  icon: Component;
  group: "workspace" | "infra" | "system";
  badge?: string;
}

const props = defineProps<{
  activeId: string;
  collapsed: boolean;
}>();

const emit = defineEmits<{
  (e: "select", item: NavItem): void;
  (e: "toggle-collapse"): void;
  (e: "open-search"): void;
}>();

const searchQuery = ref("");

const allItems: NavItem[] = [
  { id: "dashboard", label: "Dashboard", icon: LayoutDashboard, group: "workspace" },
];

const filteredItems = computed(() => {
  if (!searchQuery.value.trim()) return allItems;
  const q = searchQuery.value.toLowerCase();
  return allItems.filter(
    (item) => item.label.toLowerCase().includes(q) || item.id.toLowerCase().includes(q)
  );
});

const navSections = computed(() => [
  { title: "Workstation", items: filteredItems.value.filter((i) => i.group === "workspace") },
  { title: "Networking & Infra", items: filteredItems.value.filter((i) => i.group === "infra") },
  { title: "System", items: filteredItems.value.filter((i) => i.group === "system") },
].filter((s) => s.items.length > 0));

// Application Version & Build Information
const appVersion = typeof __APP_VERSION__ !== "undefined" ? __APP_VERSION__ : "v0.1.0";
const buildDate = typeof __BUILD_DATE__ !== "undefined" ? __BUILD_DATE__ : "2026.11.05";
const buildHash = typeof __BUILD_HASH__ !== "undefined" ? __BUILD_HASH__ : "dev";
const buildDisplay = `${appVersion} - ${buildDate} / ${buildHash}`;
</script>

<template>
  <aside
    :class="[
      'h-screen flex flex-col border-r border-border/80 bg-card/60 backdrop-blur-md transition-all duration-300 ease-in-out shrink-0 select-none overflow-hidden',
      props.collapsed ? 'w-16' : 'w-64'
    ]"
  >
    <!-- Top Left Sidebar: Brand & Logo -->
    <div
      :class="[
        'h-11 border-b border-border/70 px-3 flex items-center shrink-0',
        props.collapsed ? 'justify-center' : 'justify-start'
      ]"
    >
      <div v-if="!props.collapsed" class="flex items-center gap-2.5 min-w-0">
        <img
          src="/favicon-64.png"
          alt="DevTool Logo"
          class="w-7 h-7 rounded-lg shrink-0 object-contain"
        />
        <div class="truncate">
          <span class="font-bold tracking-tight text-sm text-foreground">DevTool</span>
        </div>
      </div>
      <div v-else>
        <img
          src="/favicon-64.png"
          alt="DevTool Logo"
          class="w-7 h-7 rounded-lg shrink-0 object-contain"
        />
      </div>
    </div>

    <!-- Body Sidebar: Global Search & Navigation Groups -->
    <div class="flex-1 overflow-y-auto p-2 space-y-4">
      <!-- Global Search Trigger (shown when expanded) -->
      <div v-if="!props.collapsed" class="px-1 pt-1">
        <button
          type="button"
          class="w-full h-8 px-2.5 rounded-lg bg-muted/30 hover:bg-muted/50 border border-border/50 text-xs text-muted-foreground hover:text-foreground flex items-center justify-between transition-colors text-left group cursor-pointer"
          title="Search items & commands (Ctrl+K)"
          @click="emit('open-search')"
        >
          <div class="flex items-center gap-2 min-w-0">
            <Search class="w-3.5 h-3.5 text-muted-foreground group-hover:text-primary transition-colors shrink-0" />
            <span class="truncate text-muted-foreground/80 group-hover:text-foreground">Search items...</span>
          </div>
          <kbd class="px-1.5 py-0.5 rounded bg-background/80 border border-border/60 text-[10px] font-mono text-muted-foreground shrink-0 shadow-2xs">Ctrl K</kbd>
        </button>
      </div>
      <!-- Global Search Trigger (shown when collapsed) -->
      <div v-else class="flex justify-center px-1 pt-1">
        <button
          type="button"
          class="w-8 h-8 rounded-lg hover:bg-muted/50 flex items-center justify-center text-muted-foreground hover:text-primary transition-colors cursor-pointer"
          title="Global Search (Ctrl+K)"
          @click="emit('open-search')"
        >
          <Search class="w-4 h-4" />
        </button>
      </div>

      <!-- Navigation Sections (Deduplicated with v-for) -->
      <div v-for="section in navSections" :key="section.title" class="space-y-1">
        <div v-if="!props.collapsed" class="px-2 text-[10px] font-mono uppercase tracking-wider text-muted-foreground/70 font-semibold">
          {{ section.title }}
        </div>
        <button
          v-for="item in section.items"
          :key="item.id"
          type="button"
          :class="[
            'w-full flex items-center gap-2.5 px-2.5 py-1.5 rounded-lg text-xs font-medium transition-all group cursor-pointer',
            props.activeId === item.id
              ? 'bg-primary/15 text-primary font-semibold border border-primary/25 shadow-sm'
              : 'text-muted-foreground hover:text-foreground hover:bg-muted/40'
          ]"
          :title="props.collapsed ? item.label : undefined"
          @click="emit('select', item)"
        >
          <component
            :is="item.icon"
            :class="[
              'w-4 h-4 shrink-0 transition-colors',
              props.activeId === item.id ? 'text-primary' : 'text-muted-foreground group-hover:text-foreground'
            ]"
          />
          <span v-if="!props.collapsed" class="truncate flex-1 text-left">{{ item.label }}</span>
          <span
            v-if="!props.collapsed && item.badge"
            class="text-[9px] font-mono font-normal px-1.5 py-0.5 rounded bg-muted/60 text-muted-foreground/80 border border-border/50 group-hover:text-foreground"
          >
            {{ item.badge }}
          </span>
        </button>
      </div>
    </div>

    <!-- Bottom Sidebar: Version & Build Info & Toggle Collapse Button (Ctrl+B) -->
    <div
      :class="[
        'h-10 border-t border-border/60 px-2.5 flex items-center text-[11px] font-mono text-muted-foreground shrink-0 bg-card/40',
        props.collapsed ? 'justify-center' : 'justify-between'
      ]"
    >
      <div
        v-if="!props.collapsed"
        class="flex items-center gap-1.5 min-w-0 pr-1 select-none"
        :title="`DevTool ${appVersion} • Built on ${buildDate} • Commit ${buildHash}`"
      >
        <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse shrink-0"></span>
        <span class="truncate text-[10px] text-muted-foreground/85 tracking-tight font-mono">
          {{ buildDisplay }}
        </span>
      </div>

      <!-- Toggle Left Sidebar Button -->
      <Button
        size="sm"
        variant="ghost"
        class="h-7 w-7 p-0 text-muted-foreground hover:text-foreground hover:bg-muted/50 rounded-md shrink-0 cursor-pointer"
        @click="emit('toggle-collapse')"
        :title="props.collapsed ? 'Expand sidebar (Ctrl+B)' : 'Collapse sidebar (Ctrl+B)'"
      >
        <PanelLeftOpen v-if="props.collapsed" class="w-4 h-4" />
        <PanelLeftClose v-else class="w-4 h-4" />
      </Button>
    </div>
  </aside>
</template>
