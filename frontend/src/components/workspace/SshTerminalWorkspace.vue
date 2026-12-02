<script setup lang="ts">
import { ref, computed } from "vue";
import {
  TerminalSquare,
  Plus,
  Columns2,
  Rows2,
  Maximize2,
  Minimize2,
  X,
  Server,
  Zap,
} from "lucide-vue-next";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import {
  useSshTerminalStore,
  countLayoutPanes,
  collectPaneIds,
} from "@/composables/useSshTerminalStore";
import SshTerminalSplitNode from "./SshTerminalSplitNode.vue";
import SshSnippetsPanel from "./SshSnippetsPanel.vue";
import type { ServerItem } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  servers: ServerItem[];
}>();

const store = useSshTerminalStore();
const newTabPopoverOpen = ref(false);
const splitHostPopoverOpen = ref(false);

const activeTab = computed(() => store.activeTab.value);
const focusedPaneId = computed(() => activeTab.value?.focusedPaneId ?? "");
const activeTabPaneCount = computed(() => (activeTab.value ? countLayoutPanes(activeTab.value.root) : 0));
const hasConnectedPane = computed(() => {
  if (!activeTab.value) return false;
  return collectPaneIds(activeTab.value.root).some(
    (pid) => store.panes.value[pid]?.status === "connected",
  );
});

async function launchNewTab(srv: ServerItem) {
  newTabPopoverOpen.value = false;
  await store.openServerInNewTab(srv);
}

async function splitActiveWithServer(srv: ServerItem) {
  splitHostPopoverOpen.value = false;
  if (!focusedPaneId.value) {
    await store.openServerInNewTab(srv);
    return;
  }
  await store.splitPane(focusedPaneId.value, "horizontal", srv);
}
</script>

<template>
  <div
    data-testid="ssh-terminal-workspace"
    :class="[
      'rounded-xl border border-border bg-[#060A14] flex flex-col overflow-hidden',
      store.maximized.value ? 'fixed inset-3 z-50 shadow-2xl' : 'h-[580px]'
    ]"
  >
    <!-- Termius / UniTerm-style Tab & Action Bar -->
    <div
      data-testid="ssh-terminal-tabbar"
      class="h-10 px-2 border-b border-border bg-[#0B1120] flex items-center justify-between gap-2 shrink-0"
    >
      <!-- Open Tabs -->
      <div class="flex items-center gap-1 min-w-0 overflow-x-auto no-scrollbar">
        <div
          v-for="tab in store.tabs.value"
          :key="tab.id"
          :data-testid="`ssh-terminal-tab-${tab.id}`"
          :class="[
            'group h-7 px-2.5 rounded-md border flex items-center gap-1.5 text-xs font-mono shrink-0 cursor-pointer transition-colors',
            tab.id === activeTab?.id
              ? 'border-primary/50 bg-primary/15 text-foreground'
              : 'border-transparent bg-card/30 text-muted-foreground hover:text-foreground hover:border-border'
          ]"
          @click="store.selectTab(tab.id)"
        >
          <TerminalSquare class="w-3.5 h-3.5 text-primary shrink-0" />
          <span class="truncate max-w-[140px]">{{ tab.title }}</span>
          <Badge
            v-if="countLayoutPanes(tab.root) > 1"
            :data-testid="`ssh-terminal-tab-panecount-${tab.id}`"
            variant="outline"
            class="h-4 px-1 font-mono text-[9px] border-primary/40 text-primary"
          >
            {{ countLayoutPanes(tab.root) }} panes
          </Badge>
          <button
            type="button"
            :data-testid="`ssh-terminal-close-tab-${tab.id}`"
            title="Close Tab"
            class="ml-0.5 w-4 h-4 rounded inline-flex items-center justify-center text-muted-foreground hover:text-rose-300 hover:bg-white/10 cursor-pointer"
            @click.stop="store.closeTab(tab.id)"
          >
            <X class="w-3 h-3" />
          </button>
        </div>

        <!-- + New Tab Server Picker -->
        <Popover v-model:open="newTabPopoverOpen">
          <PopoverTrigger as-child>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              data-testid="ssh-terminal-new-tab-btn"
              class="h-7 px-2 text-xs font-mono text-primary hover:bg-primary/10 shrink-0 cursor-pointer"
            >
              <Plus class="w-3.5 h-3.5 mr-1" />
              New Tab
            </Button>
          </PopoverTrigger>
          <PopoverContent align="start" class="w-64 p-1.5 bg-[#0B1120] border-border">
            <div class="px-2 py-1 text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
              Chọn VPS để mở Tab SSH
            </div>
            <div v-if="props.servers.length === 0" class="p-2 text-xs font-mono text-muted-foreground">
              Chưa có VPS nào được lưu.
            </div>
            <button
              v-for="srv in props.servers"
              :key="srv.id"
              type="button"
              :data-testid="`terminal-new-tab-server-${srv.id}`"
              class="w-full text-left px-2 py-1.5 rounded hover:bg-primary/10 flex items-center justify-between gap-2 text-xs cursor-pointer"
              @click="launchNewTab(srv)"
            >
              <div class="flex items-center gap-1.5 min-w-0">
                <Server class="w-3 h-3 text-primary shrink-0" />
                <span class="font-medium truncate">{{ srv.name }}</span>
              </div>
              <span class="font-mono text-[10px] text-muted-foreground truncate">
                {{ srv.user }}@{{ srv.host }}
              </span>
            </button>
          </PopoverContent>
        </Popover>
      </div>

      <!-- Active Pane Split & Window Controls -->
      <div class="flex items-center gap-1 shrink-0">
        <Button
          type="button"
          size="sm"
          variant="outline"
          data-testid="ssh-terminal-toolbar-split-h"
          :disabled="!focusedPaneId"
          title="Split Right"
          class="h-7 px-2 text-[11px] font-mono border-border cursor-pointer"
          @click="focusedPaneId && store.splitPane(focusedPaneId, 'horizontal')"
        >
          <Columns2 class="w-3.5 h-3.5 mr-1 text-primary" />
          Split R
        </Button>
        <Button
          type="button"
          size="sm"
          variant="outline"
          data-testid="ssh-terminal-toolbar-split-v"
          :disabled="!focusedPaneId"
          title="Split Down"
          class="h-7 px-2 text-[11px] font-mono border-border cursor-pointer"
          @click="focusedPaneId && store.splitPane(focusedPaneId, 'vertical')"
        >
          <Rows2 class="w-3.5 h-3.5 mr-1 text-primary" />
          Split D
        </Button>

        <Popover v-model:open="splitHostPopoverOpen">
          <PopoverTrigger as-child>
            <Button
              type="button"
              size="sm"
              variant="outline"
              :disabled="!focusedPaneId || props.servers.length === 0"
              class="h-7 px-2 text-[11px] font-mono border-border cursor-pointer hidden md:inline-flex"
            >
              Split Host
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-64 p-1.5 bg-[#0B1120] border-border">
            <div class="px-2 py-1 text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
              Chia cửa sổ với VPS khác
            </div>
            <button
              v-for="srv in props.servers"
              :key="srv.id"
              type="button"
              class="w-full text-left px-2 py-1.5 rounded hover:bg-primary/10 flex items-center justify-between gap-2 text-xs cursor-pointer"
              @click="splitActiveWithServer(srv)"
            >
              <span class="font-medium truncate">{{ srv.name }}</span>
              <span class="font-mono text-[10px] text-muted-foreground truncate">{{ srv.host }}</span>
            </button>
          </PopoverContent>
        </Popover>

        <Button
          type="button"
          size="sm"
          :variant="store.snippetsOpen.value ? 'default' : 'outline'"
          data-testid="ssh-terminal-snippets-toggle"
          title="Quick SSH & Performance Snippets"
          :class="[
            'h-7 px-2.5 text-[11px] font-mono cursor-pointer',
            store.snippetsOpen.value
              ? 'bg-primary text-primary-foreground font-semibold'
              : 'border-primary/40 text-primary hover:bg-primary/10'
          ]"
          @click="store.toggleSnippets()"
        >
          <Zap class="w-3.5 h-3.5 mr-1" />
          Snippets
        </Button>

        <Button
          type="button"
          size="sm"
          variant="ghost"
          data-testid="ssh-terminal-maximize-btn"
          :title="store.maximized.value ? 'Restore' : 'Maximize'"
          class="h-7 w-7 p-0 text-muted-foreground hover:text-foreground cursor-pointer"
          @click="store.toggleMaximized"
        >
          <Minimize2 v-if="store.maximized.value" class="w-3.5 h-3.5" />
          <Maximize2 v-else class="w-3.5 h-3.5" />
        </Button>
      </div>
    </div>

    <!-- Split Layout Body + Optional Right Snippets Drawer -->
    <div class="flex-1 min-h-0 flex overflow-hidden bg-[#060A14]">
      <div class="flex-1 min-w-0 min-h-0 p-2">
        <SshTerminalSplitNode
          v-if="activeTab"
          :node="activeTab.root"
          :tab-id="activeTab.id"
          :focused-pane-id="activeTab.focusedPaneId"
          :panes="store.panes.value"
        />

        <div
          v-else
          data-testid="ssh-terminal-empty"
          class="w-full h-full flex flex-col items-center justify-center gap-4 text-center p-6"
        >
          <div class="w-11 h-11 rounded-xl bg-primary/10 border border-primary/30 flex items-center justify-center">
            <TerminalSquare class="w-5 h-5 text-primary" />
          </div>
          <div class="space-y-1 max-w-md">
            <h3 class="text-sm font-semibold text-foreground">Multi-Tab &amp; Split SSH Terminal</h3>
            <p class="text-xs text-muted-foreground">
              Chọn nhanh một SSH host bên dưới hoặc nhấn <strong>New Tab</strong> để mở phiên terminal và chia cửa sổ ngang/dọc.
            </p>
          </div>

          <div v-if="props.servers.length > 0" class="flex flex-wrap justify-center gap-2 max-w-xl">
            <Button
              v-for="srv in props.servers.slice(0, 6)"
              :key="srv.id"
              type="button"
              size="sm"
              variant="outline"
              :data-testid="`terminal-quick-connect-${srv.id}`"
              class="h-8 px-3 text-xs font-mono border-primary/40 text-primary hover:bg-primary/10 cursor-pointer"
              @click="store.openServerInNewTab(srv)"
            >
              <TerminalSquare class="w-3.5 h-3.5 mr-1.5" />
              {{ srv.name }} ({{ srv.user }}@{{ srv.host }})
            </Button>
          </div>
        </div>
      </div>

      <SshSnippetsPanel
        v-if="store.snippetsOpen.value"
        :focused-pane-id="focusedPaneId"
        :has-multiple-panes="activeTabPaneCount > 1"
        :has-connected-pane="hasConnectedPane"
        @close="store.setSnippetsOpen(false)"
      />
    </div>
  </div>
</template>
