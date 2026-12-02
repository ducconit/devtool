<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from "vue";
import {
  GitBranch,
  Search,
  Settings,
  Minus,
  Square,
  X,
  PanelLeftOpen,
  PanelRight,
  Lock,
  Trash2,
  Download,
} from "lucide-vue-next";
import { Toaster, toast } from "vue-sonner";
import { Window, Events } from "@wailsio/runtime";
import { Button } from "@/components/ui/button";
import {
  useWorkspaceStore,
  type AddProjectInput,
  type ProjectWorkspace,
  type WorkspaceToolTab,
} from "@/composables/useWorkspaceStore";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import ProjectRail from "./components/workspace/ProjectRail.vue";
import AddProjectDialog from "./components/workspace/AddProjectDialog.vue";
import WorkspaceOverviewPane from "./components/workspace/WorkspaceOverviewPane.vue";
import ProjectServicesView from "./components/workspace/ProjectServicesView.vue";
import GlobalServiceDetailView from "./components/workspace/GlobalServiceDetailView.vue";
import DatabaseStudioView from "./components/database/DatabaseStudioView.vue";
import DatabaseConnectionDialog from "./components/database/DatabaseConnectionDialog.vue";
import ProjectDsnView from "./components/workspace/ProjectDsnView.vue";
import ProjectVpsView from "./components/workspace/ProjectVpsView.vue";
import ProjectLogsView from "./components/workspace/ProjectLogsView.vue";
import RightSidebar from "./components/RightSidebar.vue";
import StatusBarSystemMenu from "./components/workspace/StatusBarSystemMenu.vue";
import GlobalSearchDialog from "./components/GlobalSearchDialog.vue";
import SettingsView from "./components/SettingsView.vue";
import type { SettingsTabId } from "./components/settings/types";
import NotificationBellPopover from "./components/NotificationBellPopover.vue";
import { GetUpdateStatus } from "../bindings/devtool/internal/bridge/devtoolservice";
import type { DatabaseConnection, UpdateStatus } from "../bindings/devtool/internal/domain/models";

const appVersion = typeof __APP_VERSION__ !== "undefined" ? __APP_VERSION__ : "v0.1.0";
const buildDate = typeof __BUILD_DATE__ !== "undefined" ? __BUILD_DATE__ : "2026.12.01";
const buildHash = typeof __BUILD_HASH__ !== "undefined" ? __BUILD_HASH__ : "dev";

const {
  projects,
  activeProjectId,
  activeProject,
  activeToolTab,
  sidebarOpen,
  sidebarWidth,
  globalServices,
  activeGlobalServiceId,
  databaseConnections,
  activeDatabaseId,
  systemStats,
  selectProject,
  togglePinProject,
  setToolTab,
  toggleSidebar,
  setSidebarWidth,
  resetSidebarWidth,
  openGlobalService,
  toggleGlobalService,
  addProject,
  updateProject,
  deleteProject,
  hydrateSystemStats,
  hydrateManagedServices,
  hydrateDatabaseConnections,
  openDatabaseConnection,
  deleteDatabaseConnection,
  recordAuditLog,
} = useWorkspaceStore();

const rightOpen = ref(false);
const searchOpen = ref(false);
const addProjectOpen = ref(false);
const editingProject = ref<ProjectWorkspace | null>(null);
const deletingProject = ref<ProjectWorkspace | null>(null);
const dbDialogOpen = ref(false);
const editingDbConn = ref<DatabaseConnection | null>(null);

const notifBellRef = ref<InstanceType<typeof NotificationBellPopover> | null>(null);
const updateStatus = ref<UpdateStatus | null>(null);
const settingsInitialTab = ref<SettingsTabId | undefined>(undefined);
let unwatchNotifEvent: (() => void) | null = null;
let unwatchUpdateEvent: (() => void) | null = null;

function handleUpdateStatusChanged(next: UpdateStatus) {
  updateStatus.value = next;
}

function openSettingsTab(tab?: SettingsTabId) {
  settingsInitialTab.value = tab;
  setToolTab("settings");
}

async function hydrateUpdateStatus() {
  try {
    const st = await GetUpdateStatus();
    if (st && typeof st.state === "string") {
      updateStatus.value = st;
    }
  } catch {
    // Safe fallback outside Wails runtime / dev bridge
  }
}

const toolTabs: { id: Exclude<WorkspaceToolTab, "settings" | "service-detail" | "database-studio" | "services" | "dsn">; label: string }[] = [
  { id: "workspace", label: "Workspace" },
  { id: "vps", label: "VPS / SSH" },
  { id: "logs", label: "Activity Log" },
];

const headerService = computed(() =>
  globalServices.value.find((s) => s.id === activeGlobalServiceId.value),
);
const headerDatabase = computed(() =>
  databaseConnections.value.find((d) => d.id === activeDatabaseId.value),
);

const activeViewComponent = computed(() => {
  switch (activeToolTab.value) {
    case "services":
      return ProjectServicesView;
    case "service-detail":
      return GlobalServiceDetailView;
    case "database-studio":
      return DatabaseStudioView;
    case "dsn":
      return ProjectDsnView;
    case "vps":
      return ProjectVpsView;
    case "logs":
      return ProjectLogsView;
    case "settings":
      return SettingsView;
    case "workspace":
    default:
      return WorkspaceOverviewPane;
  }
});

function handleNavigateTab(tabId: string) {
  if (
    tabId === "workspace" ||
    tabId === "services" ||
    tabId === "dsn" ||
    tabId === "vps" ||
    tabId === "logs" ||
    tabId === "settings"
  ) {
    setToolTab(tabId);
  } else {
    setToolTab("workspace");
  }
}

function handleSearchAction(actionId: string) {
  switch (actionId) {
    case "toggle-sidebar":
      toggleSidebar();
      break;
    case "toggle-inspector":
      rightOpen.value = !rightOpen.value;
      break;
    case "add-project":
      handleOpenAddProject();
      break;
    case "open-settings":
      openSettingsTab();
      break;
  }
}

function handleOpenAddProject() {
  editingProject.value = null;
  addProjectOpen.value = true;
}

function handleEditProject(proj: ProjectWorkspace) {
  editingProject.value = proj;
  addProjectOpen.value = true;
}

function handleCreateProject(payload: AddProjectInput) {
  const created = addProject(payload);
  toast.success(`Đã tạo dự án "${created.name}"`);
}

function handleUpdateProject(payload: { id: string; patch: Partial<Omit<ProjectWorkspace, "id">> }) {
  const updated = updateProject(payload.id, payload.patch);
  if (updated) {
    toast.success(`Đã cập nhật dự án "${updated.name}"`);
  }
}

function handleRequestDeleteProject(proj: ProjectWorkspace) {
  deletingProject.value = proj;
}

function handleConfirmDeleteProject() {
  if (!deletingProject.value) return;
  const target = deletingProject.value;
  deletingProject.value = null;
  deleteProject(target.id);
  toast.success(`Đã xóa dự án "${target.name}"`);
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

function handleSelectGlobalService(serviceId: string) {
  openGlobalService(serviceId, "ui");
}

function handleConfigureGlobalService(serviceId: string) {
  openGlobalService(serviceId, "config");
}

function handleOpenAddDatabase() {
  editingDbConn.value = null;
  dbDialogOpen.value = true;
}

function handleEditDatabase(conn: DatabaseConnection) {
  editingDbConn.value = conn;
  dbDialogOpen.value = true;
}

async function handleDeleteDatabase(connId: string) {
  try {
    await deleteDatabaseConnection(connId);
    toast.success("Database connection deleted");
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to delete database connection");
  }
}

function handleGlobalKeyDown(e: KeyboardEvent) {
  const isCtrlOrCmd = e.ctrlKey || e.metaKey;
  if (!isCtrlOrCmd) return;

  const key = e.key.toLowerCase();
  if (key === "k") {
    e.preventDefault();
    searchOpen.value = !searchOpen.value;
  } else if (key === "b") {
    e.preventDefault();
    toggleSidebar();
  } else if (key === "i") {
    e.preventDefault();
    rightOpen.value = !rightOpen.value;
  } else if (e.key === "," || e.key === "<") {
    e.preventDefault();
    openSettingsTab();
  } else if (key >= "1" && key <= String(toolTabs.length)) {
    e.preventDefault();
    const target = toolTabs[Number(key) - 1];
    if (target) setToolTab(target.id);
  }
}

onMounted(() => {
  window.addEventListener("keydown", handleGlobalKeyDown);
  void hydrateSystemStats();
  void hydrateManagedServices();
  void hydrateDatabaseConnections();
  void hydrateUpdateStatus();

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
          recordAuditLog({
            id: notif.id ? `notif-${notif.id}` : undefined,
            timestamp: typeof notif.created_at === "string" && notif.created_at ? notif.created_at : undefined,
            category: notif.category === "server" ? "vps" : "system",
            severity:
              notif.level === "error"
                ? "error"
                : notif.level === "warning"
                  ? "warn"
                  : notif.level === "success"
                    ? "success"
                    : "info",
            action: `system.${notif.category || "notification"}`,
            target: notif.title || "System",
            summary: notif.message || notif.title || "System event",
          });
        }
      });
      unwatchUpdateEvent = Events.On("update:status", (ev: any) => {
        if (ev?.data && typeof ev.data.state === "string") {
          updateStatus.value = ev.data as UpdateStatus;
        }
      });
    }
  } catch (err) {
    console.warn("Wails Events.On listeners not available:", err);
  }
});

onUnmounted(() => {
  window.removeEventListener("keydown", handleGlobalKeyDown);
  if (unwatchNotifEvent) {
    unwatchNotifEvent();
  }
  if (unwatchUpdateEvent) {
    unwatchUpdateEvent();
  }
});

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
  <div class="flex flex-col h-screen w-screen overflow-hidden bg-background text-foreground antialiased select-none">
    <!-- UPPER SHELL: Resizable Sidebar + Main Workspace Container -->
    <div class="flex-1 flex min-h-0 w-full overflow-hidden">
      <!-- 1. COLLAPSIBLE & RESIZABLE LEFT SIDEBAR (200px–360px <-> 0px) -->
      <ProjectRail
        :projects="projects"
        :active-project-id="activeProjectId"
        :active-tool-tab="activeToolTab"
        :global-services="globalServices"
        :active-global-service-id="activeGlobalServiceId"
        :databases="databaseConnections"
        :active-database-id="activeDatabaseId"
        :open="sidebarOpen"
        :width="sidebarWidth"
        @select-project="selectProject"
        @toggle-pin="togglePinProject"
        @open-add-project="handleOpenAddProject"
        @edit-project="handleEditProject"
        @delete-project="handleRequestDeleteProject"
        @toggle-sidebar="toggleSidebar"
        @resize-width="setSidebarWidth"
        @reset-width="resetSidebarWidth"
        @toggle-global-service="handleToggleGlobalService"
        @select-global-service="handleSelectGlobalService"
        @configure-global-service="handleConfigureGlobalService"
        @select-database="openDatabaseConnection"
        @open-add-database="handleOpenAddDatabase"
        @edit-database="handleEditDatabase"
        @delete-database="handleDeleteDatabase"
      />

      <!-- 2. MAIN ISOLATED WORKSPACE CONTAINER -->
      <div class="flex-1 h-full flex flex-col min-w-0 overflow-hidden bg-background">
        <!-- Project Context Header (44px flush with ProjectRail header) -->
        <header
          class="h-11 border-b border-border bg-[#0B1120] flex items-center justify-between gap-3 px-3 shrink-0"
          style="--wails-draggable: drag;"
        >
          <!-- Left: Sidebar Toggle (only when collapsed), Brand (when collapsed), Active Project Identity -->
          <div class="flex items-center gap-2 min-w-0 flex-1" style="--wails-draggable: no-drag;">
            <template v-if="!sidebarOpen">
              <button
                type="button"
                data-testid="toggle-left-sidebar-btn"
                title="Open Sidebar (Ctrl+B)"
                class="h-7 w-7 rounded-md flex items-center justify-center border border-primary/40 bg-primary/15 text-primary hover:bg-primary/25 transition-colors cursor-pointer shrink-0"
                @click="toggleSidebar"
              >
                <PanelLeftOpen class="w-3.5 h-3.5" />
              </button>

              <img
                src="/favicon-64.png"
                alt="DevTool Logo"
                class="w-5 h-5 rounded object-contain shrink-0"
              />

              <div class="h-4 w-px bg-border/80 hidden sm:block shrink-0"></div>
            </template>

            <template v-if="activeToolTab === 'service-detail'">
              <span
                data-testid="header-context-badge"
                class="hidden sm:inline-flex items-center px-1.5 py-0.5 rounded bg-primary/15 border border-primary/30 font-mono text-[10px] uppercase tracking-wider text-primary shrink-0"
              >
                Service
              </span>
              <span
                data-testid="header-service-name"
                class="text-sm font-bold tracking-tight text-foreground truncate"
              >
                {{ headerService?.name || "Service" }}
              </span>
              <span
                v-if="headerService?.endpoint"
                class="hidden sm:inline-flex items-center gap-1.5 px-2 py-0.5 rounded-md bg-secondary/70 border border-border font-mono text-[11px] text-foreground shrink-0"
              >
                <span
                  :class="[
                    'w-1.5 h-1.5 rounded-full',
                    headerService.enabled ? 'bg-emerald-400' : 'bg-slate-500',
                  ]"
                ></span>
                {{ headerService.endpoint }}
              </span>
            </template>

            <template v-else-if="activeToolTab === 'database-studio'">
              <span
                data-testid="header-context-badge"
                class="hidden sm:inline-flex items-center px-1.5 py-0.5 rounded bg-primary/15 border border-primary/30 font-mono text-[10px] uppercase tracking-wider text-primary shrink-0"
              >
                Database
              </span>
              <span
                data-testid="header-database-name"
                class="text-sm font-bold tracking-tight text-foreground truncate"
              >
                {{ headerDatabase?.name || "Database Studio" }}
              </span>
              <span
                v-if="headerDatabase?.driver"
                class="hidden sm:inline-flex items-center px-2 py-0.5 rounded-md bg-secondary/70 border border-border font-mono text-[10px] uppercase text-muted-foreground shrink-0"
              >
                {{ headerDatabase.driver }}
              </span>
              <span
                v-if="headerDatabase?.ssh_enabled"
                class="hidden md:inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-amber-500/10 border border-amber-500/30 font-mono text-[10px] text-amber-300 shrink-0"
              >
                <Lock class="w-2.5 h-2.5" />
                SSH
              </span>
            </template>

            <template v-else-if="activeToolTab === 'settings'">
              <Settings class="w-3.5 h-3.5 text-primary shrink-0" />
              <span
                data-testid="header-settings-title"
                class="text-sm font-bold tracking-tight text-foreground truncate"
              >
                System Settings
              </span>
            </template>

            <template v-else>
              <span
                data-testid="active-project-name"
                :title="activeProject?.name || 'No Project Selected'"
                class="text-sm font-bold tracking-tight text-foreground truncate"
              >
                {{ activeProject?.name || "No Project Selected" }}
              </span>

              <span
                v-if="activeProject?.hasGit && activeProject?.branch"
                data-testid="active-project-branch"
                :title="activeProject.branch"
                class="hidden sm:inline-flex items-center gap-1 max-w-[120px] px-2 py-0.5 rounded-md bg-secondary/70 border border-border font-mono text-[11px] text-primary shrink-0"
              >
                <GitBranch class="w-3 h-3 shrink-0" />
                <span class="truncate">{{ activeProject.branch }}</span>
              </span>
            </template>
          </div>

          <!-- Center: Recessed Segmented Project Tool Mode Tabs -->
          <nav
            data-testid="tool-mode-tabs"
            class="flex items-center gap-0.5 p-0.5 rounded-lg bg-[#060A14] border border-border/80 shrink-0"
            style="--wails-draggable: no-drag;"
          >
            <button
              v-for="tab in toolTabs"
              :key="tab.id"
              type="button"
              :data-testid="`tool-tab-${tab.id}`"
              :class="[
                'px-2.5 py-1 rounded-md text-xs font-medium transition-all cursor-pointer shrink-0',
                activeToolTab === tab.id
                  ? 'bg-primary text-primary-foreground font-semibold shadow-xs'
                  : 'text-muted-foreground hover:text-foreground hover:bg-secondary/50'
              ]"
              @click="setToolTab(tab.id)"
            >
              <span>{{ tab.label }}</span>
            </button>
          </nav>

          <!-- Right: Command Search, Inspector Toggle, Notifications, Settings & Window Controls -->
          <div class="flex items-center gap-1.5 shrink-0" style="--wails-draggable: no-drag;">
            <button
              type="button"
              data-testid="header-search-btn"
              class="h-7 px-2 rounded-md border border-border bg-[#060A14] hover:border-primary/50 text-muted-foreground hover:text-primary flex items-center gap-1.5 text-[11px] font-mono transition-colors cursor-pointer"
              title="Search projects, views & commands (Ctrl+K)"
              @click="searchOpen = true"
            >
              <Search class="w-3.5 h-3.5" />
              <span class="hidden md:inline">⌘K</span>
            </button>

            <button
              type="button"
              data-testid="toggle-right-sidebar-btn"
              title="Toggle Right Inspector (Ctrl+I)"
              :class="[
                'h-7 w-7 rounded-md flex items-center justify-center border transition-colors cursor-pointer',
                rightOpen
                  ? 'bg-primary/20 text-primary border-primary/40 shadow-2xs'
                  : 'border-border text-muted-foreground hover:text-foreground hover:bg-secondary/60'
              ]"
              @click="rightOpen = !rightOpen"
            >
              <PanelRight class="w-3.5 h-3.5" />
            </button>

            <NotificationBellPopover ref="notifBellRef" @navigate-tab="handleNavigateTab" />

            <button
              type="button"
              data-testid="header-settings-btn"
              :class="[
                'h-7 w-7 rounded-md flex items-center justify-center border transition-colors cursor-pointer',
                activeToolTab === 'settings'
                  ? 'bg-primary/20 text-primary border-primary/40 shadow-2xs'
                  : 'border-border text-muted-foreground hover:text-foreground hover:bg-secondary/60'
              ]"
              @click="openSettingsTab()"
              title="Cài Đặt Hệ Thống (Ctrl+,)"
            >
              <Settings class="w-3.5 h-3.5" />
            </button>

            <div class="flex items-center ml-1 border-l border-border pl-1.5 gap-1">
              <button
                type="button"
                class="h-6 w-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-secondary transition-colors cursor-pointer"
                @click="handleMinimize"
                title="Minimize"
              >
                <Minus class="w-3 h-3" />
              </button>
              <button
                type="button"
                class="h-6 w-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-secondary transition-colors cursor-pointer"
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

        <!-- Main Body: Active Project View + Optional Right Inspector -->
        <div class="flex-1 flex min-h-0 overflow-hidden">
          <main
            :class="[
              'flex-1 min-w-0 h-full w-full',
              activeToolTab === 'service-detail' || activeToolTab === 'database-studio'
                ? 'p-0 overflow-hidden flex flex-col'
                : activeToolTab === 'settings'
                  ? 'p-4 overflow-hidden flex flex-col'
                  : activeToolTab === 'workspace'
                    ? 'p-4 overflow-y-auto lg:overflow-hidden flex flex-col'
                    : 'p-4 overflow-y-auto'
            ]"
          >
            <component
              :is="activeViewComponent"
              :key="activeToolTab === 'service-detail' ? `svc:${activeGlobalServiceId}` : activeToolTab === 'database-studio' ? `db:${activeDatabaseId}` : `${activeProjectId}:${activeToolTab}`"
              :initial-sub-tab="activeToolTab === 'settings' ? settingsInitialTab : undefined"
              @edit-connection="handleEditDatabase"
              @open-add-project="handleOpenAddProject"
              @edit-project="handleEditProject"
              @delete-project="handleRequestDeleteProject"
              @open-add-database="handleOpenAddDatabase"
              @update-status-changed="handleUpdateStatusChanged"
            />
          </main>

          <RightSidebar
            v-if="rightOpen"
            :open="rightOpen"
            @close="rightOpen = false"
          />
        </div>
      </div>
    </div>

    <!-- Full-Width Bottom Workstation Status Bar (28px) -->
    <footer
      data-testid="workspace-status-bar"
      class="h-7 w-full border-t border-border/80 bg-[#060A14] px-3.5 flex items-center justify-between gap-3 text-[11px] font-mono tabular-nums text-muted-foreground shrink-0"
    >
      <StatusBarSystemMenu
        :stats="systemStats"
        @refresh="hydrateSystemStats"
        @open-inspector="rightOpen = true"
      />

      <div class="flex items-center gap-2.5 shrink-0">
        <button
          v-if="updateStatus?.latest?.update_available || updateStatus?.state === 'applied'"
          type="button"
          data-testid="status-bar-update-badge"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-emerald-500/15 border border-emerald-500/35 text-emerald-300 hover:bg-emerald-500/25 text-[10px] font-mono transition-colors cursor-pointer"
          :title="updateStatus?.message || 'Cập nhật ứng dụng'"
          @click="openSettingsTab('updates')"
        >
          <Download class="w-2.5 h-2.5" />
          <span v-if="updateStatus?.state === 'applied'">Khởi động lại</span>
          <span v-else>Cập nhật v{{ updateStatus?.latest?.latest_version }}</span>
        </button>

        <span data-testid="status-bar-build-info" class="flex items-center gap-1.5 shrink-0">
          <span class="text-primary font-semibold">{{ appVersion }}</span>
          <span>•</span>
          <span>{{ buildDate }}</span>
          <span>•</span>
          <span>{{ buildHash }}</span>
        </span>
      </div>
    </footer>

    <!-- Modals & Notifications -->
    <AddProjectDialog
      :open="addProjectOpen"
      :editing-project="editingProject"
      :databases="databaseConnections"
      :global-services="globalServices"
      @update:open="(v) => { addProjectOpen = v; if (!v) editingProject = null; }"
      @create="handleCreateProject"
      @update="handleUpdateProject"
    />

    <AlertDialog :open="Boolean(deletingProject)" @update:open="(v) => { if (!v) deletingProject = null; }">
      <AlertDialogContent
        data-testid="delete-project-confirm-dialog"
        class="bg-card border-border text-foreground sm:max-w-[440px]"
      >
        <AlertDialogHeader>
          <AlertDialogTitle class="flex items-center gap-2 text-base text-foreground">
            <Trash2 class="w-4 h-4 text-rose-400 shrink-0" />
            <span>Xóa dự án khỏi DevTool?</span>
          </AlertDialogTitle>
          <AlertDialogDescription class="text-xs text-muted-foreground space-y-2 pt-1 text-left">
            <p>
              Bạn có chắc muốn xóa dự án
              <span class="font-semibold text-foreground">{{ deletingProject?.name }}</span>?
            </p>
            <div
              v-if="deletingProject?.path"
              class="px-2.5 py-1.5 rounded-md bg-[#060A14] border border-border/80 font-mono text-[11px] text-slate-300 truncate"
            >
              {{ deletingProject.path }}
            </div>
            <p>
              Thao tác này chỉ xóa dự án khỏi danh sách quản lý của DevTool và không xóa thư mục mã nguồn trên ổ đĩa.
            </p>
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel
            data-testid="delete-project-cancel-btn"
            class="bg-transparent border-border text-muted-foreground hover:text-foreground hover:bg-secondary/60 cursor-pointer"
          >
            Hủy
          </AlertDialogCancel>
          <Button
            type="button"
            data-testid="delete-project-confirm-btn"
            class="bg-rose-600 text-white hover:bg-rose-500 border border-rose-500/60 cursor-pointer"
            @click="handleConfirmDeleteProject"
          >
            Xóa dự án
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>

    <DatabaseConnectionDialog
      v-model:open="dbDialogOpen"
      :editing-connection="editingDbConn"
      @saved="openDatabaseConnection($event.id)"
    />

    <GlobalSearchDialog
      v-model:open="searchOpen"
      @navigate="handleNavigateTab"
      @select-project="selectProject"
      @action="handleSearchAction"
    />

    <Toaster position="bottom-right" richColors theme="dark" />
  </div>
</template>
