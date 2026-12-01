<script setup lang="ts">
import { ref, computed, markRaw, onMounted, onUnmounted, type Component } from "vue";
import {
  LayoutDashboard,
  Settings,
  Plus,
  X,
  Minus,
  Square,
} from "lucide-vue-next";
import { Toaster, toast } from "vue-sonner";
import { Window, Events } from "@wailsio/runtime";
import LeftSidebar, { type NavItem } from "./components/LeftSidebar.vue";
import RightSidebar from "./components/RightSidebar.vue";
import GlobalSearchDialog from "./components/GlobalSearchDialog.vue";
import DashboardView from "./components/DashboardView.vue";
import SettingsView from "./components/SettingsView.vue";
import NotificationBellPopover from "./components/NotificationBellPopover.vue";

export interface OpenTab {
  id: string;
  label: string;
  icon: Component;
  component: Component;
  closable: boolean;
}

// Sidebar & Search States
const leftCollapsed = ref(false);
const rightOpen = ref(false);
const searchOpen = ref(false);

// Notification Bell Ref
const notifBellRef = ref<InstanceType<typeof NotificationBellPopover> | null>(null);
let unwatchNotifEvent: (() => void) | null = null;

// Global Keyboard Shortcuts: Ctrl+K / Cmd+K (Search), Ctrl+B / Cmd+B (Toggle Left Sidebar), Ctrl+, / Cmd+, (Settings)
function handleGlobalKeyDown(e: KeyboardEvent) {
  const isCtrlOrCmd = e.ctrlKey || e.metaKey;
  if (!isCtrlOrCmd) return;

  if (e.key.toLowerCase() === "k") {
    e.preventDefault();
    searchOpen.value = !searchOpen.value;
  } else if (e.key.toLowerCase() === "b") {
    e.preventDefault();
    leftCollapsed.value = !leftCollapsed.value;
  } else if (e.key === "," || e.key === "<") {
    e.preventDefault();
    openOrSwitchTab("settings");
  }
}

onMounted(() => {
  window.addEventListener("keydown", handleGlobalKeyDown);

  // Subscribe to backend Wails notification events
  try {
    if (typeof Events?.On === "function") {
      unwatchNotifEvent = Events.On("notification:new", (ev: any) => {
        const notif = ev?.data;
        if (notif) {
          switch (notif.level) {
            case "error":
              toast.error(notif.title, { description: notif.message });
              break;
            case "warning":
              toast.warning(notif.title, { description: notif.message });
              break;
            case "success":
              toast.success(notif.title, { description: notif.message });
              break;
            default:
              toast.info(notif.title, { description: notif.message });
              break;
          }
          notifBellRef.value?.fetchUnreadCount();
        }
      });
    }
  } catch (err) {
    console.warn("Wails Events.On notification:new listener not available:", err);
  }
});

onUnmounted(() => {
  window.removeEventListener("keydown", handleGlobalKeyDown);
  if (unwatchNotifEvent) {
    unwatchNotifEvent();
  }
});

function handleSearchAction(actionId: string) {
  switch (actionId) {
    case "toggle-inspector":
      rightOpen.value = !rightOpen.value;
      break;
    case "toggle-sidebar":
      leftCollapsed.value = !leftCollapsed.value;
      break;
    case "open-settings":
      openOrSwitchTab("settings");
      break;
  }
}

// Available Views Registry (incrementally expanded as features are built)
const viewRegistry: Record<string, { label: string; icon: Component; component: Component }> = {
  dashboard: { label: "Dashboard", icon: markRaw(LayoutDashboard), component: markRaw(DashboardView) },
  settings: { label: "Cài Đặt", icon: markRaw(Settings), component: markRaw(SettingsView) },
};

// Browser-style Tabs State (Defaults to 1 Dashboard tab)
const openTabs = ref<OpenTab[]>([
  {
    id: "dashboard",
    label: "Dashboard",
    icon: markRaw(LayoutDashboard),
    component: markRaw(DashboardView),
    closable: false,
  },
]);

const activeTabId = ref<string>("dashboard");

// Memoized active tab component to avoid searching openTabs array on each reactivity tick
const activeTabComponent = computed(() => {
  return openTabs.value.find((t) => t.id === activeTabId.value)?.component || DashboardView;
});

// Open or switch to a tab
function openOrSwitchTab(tabId: string) {
  const existing = openTabs.value.find((t) => t.id === tabId);
  if (existing) {
    activeTabId.value = existing.id;
    return;
  }

  const meta = viewRegistry[tabId];
  if (!meta) return;

  openTabs.value.push({
    id: tabId,
    label: meta.label,
    icon: meta.icon,
    component: meta.component,
    closable: tabId !== "dashboard",
  });
  activeTabId.value = tabId;
}

// Close a tab
function closeTab(tabId: string, event?: MouseEvent) {
  if (event) event.stopPropagation();

  const index = openTabs.value.findIndex((t) => t.id === tabId);
  if (index === -1) return;

  const wasActive = activeTabId.value === tabId;
  openTabs.value.splice(index, 1);

  if (openTabs.value.length === 0) {
    // If all closed, reopen dashboard
    openTabs.value.push({
      id: "dashboard",
      label: "Dashboard",
      icon: markRaw(LayoutDashboard),
      component: markRaw(DashboardView),
      closable: false,
    });
    activeTabId.value = "dashboard";
    return;
  }

  if (wasActive) {
    const nextIndex = Math.max(0, index - 1);
    activeTabId.value = openTabs.value[nextIndex].id;
  }
}

// Window Frameless Controls
function handleMinimize() {
  try {
    Window.Minimise();
  } catch (err) {
    console.log("Window minimise:", err);
  }
}

function handleToggleMaximize() {
  try {
    Window.ToggleMaximise();
  } catch (err) {
    console.log("Window toggle maximise:", err);
  }
}

function handleClose() {
  try {
    Window.Close();
  } catch (err) {
    console.log("Window close:", err);
  }
}
</script>

<template>
  <div class="flex h-screen w-screen overflow-hidden bg-background text-foreground antialiased select-none">
    <!-- 1. LEFT SIDEBAR (Height 100vh) -->
    <LeftSidebar
      :active-id="activeTabId"
      :collapsed="leftCollapsed"
      @select="(item: NavItem) => openOrSwitchTab(item.id)"
      @toggle-collapse="leftCollapsed = !leftCollapsed"
      @open-search="searchOpen = true"
    />

    <!-- 2. MAIN WORKSPACE (Header Tabs + Body with Content & Right Sidebar) -->
    <div class="flex-1 h-screen flex flex-col min-w-0 overflow-hidden bg-background">
      <!-- Container Header: Browser-style Tabs & Titlebar drag region (Full width across screen) -->
      <header
        class="h-11 border-b border-border/70 bg-card/60 flex items-center justify-between pl-2 pr-3 shrink-0"
        style="--wails-draggable: drag;"
      >
        <!-- Browser Tabs Strip (Flush with bottom border) -->
        <div class="h-full flex items-end gap-1 overflow-x-auto no-scrollbar" style="--wails-draggable: no-drag;">
          <div
            v-for="tab in openTabs"
            :key="tab.id"
            :class="[
              'group relative flex items-center gap-2 px-3 h-8 rounded-t-md text-xs font-medium cursor-pointer transition-all select-none shrink-0 -mb-px',
              activeTabId === tab.id
                ? 'bg-background text-foreground border-t border-x border-border/70 border-b-2 border-b-primary shadow-sm z-10'
                : 'text-muted-foreground hover:text-foreground hover:bg-muted/40 border-t border-x border-transparent border-b border-b-transparent'
            ]"
            @click="activeTabId = tab.id"
          >
            <component :is="tab.icon" class="w-3.5 h-3.5 shrink-0" />
            <span class="max-w-[130px] truncate">{{ tab.label }}</span>

            <!-- Close Tab Button -->
            <button
              v-if="tab.closable"
              type="button"
              class="w-4 h-4 rounded-full flex items-center justify-center opacity-60 group-hover:opacity-100 hover:bg-muted text-muted-foreground hover:text-foreground transition-all ml-1 cursor-pointer"
              @click.stop="closeTab(tab.id, $event)"
              title="Close tab"
            >
              <X class="w-3 h-3" />
            </button>
          </div>

          <!-- Add Tab Button -->
          <button
            type="button"
            class="h-7 w-7 rounded-md flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-muted/50 transition-colors ml-0.5 mb-1 cursor-pointer"
            @click="openOrSwitchTab('dashboard')"
            title="Dashboard"
          >
            <Plus class="w-3.5 h-3.5" />
          </button>
        </div>

        <!-- Right Header: Notifications, Settings & Frameless Window Controls -->
        <div class="flex items-center gap-1.5 shrink-0" style="--wails-draggable: no-drag;">
          <!-- Notification Bell Popover -->
          <NotificationBellPopover ref="notifBellRef" @navigate-tab="openOrSwitchTab" />

          <!-- Settings Icon Button (Ctrl+,) -->
          <button
            type="button"
            data-testid="header-settings-btn"
            :class="[
              'h-7 w-7 rounded-md flex items-center justify-center border transition-colors cursor-pointer',
              activeTabId === 'settings'
                ? 'bg-primary/20 text-primary border-primary/30 shadow-2xs'
                : 'border-border/40 text-muted-foreground hover:text-foreground hover:bg-muted/50'
            ]"
            @click="openOrSwitchTab('settings')"
            title="Cài Đặt Hệ Thống (Ctrl+,)"
          >
            <Settings class="w-3.5 h-3.5" />
          </button>

          <!-- Frameless Window Buttons -->
          <div class="flex items-center ml-2 border-l border-border/50 pl-2 gap-1">
            <button
              type="button"
              class="h-6 w-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-muted transition-colors cursor-pointer"
              @click="handleMinimize"
              title="Minimize"
            >
              <Minus class="w-3 h-3" />
            </button>
            <button
              type="button"
              class="h-6 w-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-muted transition-colors cursor-pointer"
              @click="handleToggleMaximize"
              title="Maximize"
            >
              <Square class="w-2.5 h-2.5" />
            </button>
            <button
              type="button"
              class="h-6 w-6 rounded flex items-center justify-center text-muted-foreground hover:text-destructive hover:bg-destructive/10 transition-colors cursor-pointer"
              @click="handleClose"
              title="Close Window"
            >
              <X class="w-3 h-3" />
            </button>
          </div>
        </div>
      </header>

      <!-- Container Body: Active Tab View Content + Right Sidebar below header -->
      <div class="flex-1 flex min-h-0 overflow-hidden">
        <!-- Main Content Area: 100% Full Screen Width -->
        <main
          :class="[
            'flex-1 min-w-0 h-full w-full p-6',
            activeTabId === 'settings' ? 'overflow-hidden flex flex-col' : 'overflow-y-auto'
          ]"
        >
          <KeepAlive>
            <component
              :is="activeTabComponent"
              :key="activeTabId"
              @open-tab="openOrSwitchTab"
            />
          </KeepAlive>
        </main>

        <!-- 3. RIGHT SIDEBAR (Positioned below header, temporarily hidden) -->
        <RightSidebar
          v-if="rightOpen"
          :open="rightOpen"
          @close="rightOpen = false"
        />
      </div>
    </div>

    <!-- 4. GLOBAL SEARCH & COMMAND PALETTE MODAL -->
    <GlobalSearchDialog
      v-model:open="searchOpen"
      @navigate="openOrSwitchTab"
      @action="handleSearchAction"
    />

    <!-- Toast Notifications: vue-sonner at bottom-right -->
    <Toaster position="bottom-right" richColors theme="dark" />
  </div>
</template>

<style scoped>
/* Hide scrollbar for browser tabs strip */
.no-scrollbar::-webkit-scrollbar {
  display: none;
}
.no-scrollbar {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
