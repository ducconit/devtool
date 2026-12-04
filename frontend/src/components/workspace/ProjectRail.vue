<script setup lang="ts">
import { ref, computed, onUnmounted } from "vue";
import {
  Plus,
  Search,
  PanelLeftClose,
  GitBranch,
  ListFilter,
  Pin,
  PinOff,
  ArrowDownUp,
  X,
  Check,
  Database,
  HardDrive,
  Activity,
  Radio,
  ChevronDown,
  ChevronRight,
  Power,
  Settings,
  Lock,
  Pencil,
  Trash2,
  CreditCard,
} from "lucide-vue-next";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import {
  SIDEBAR_DEFAULT_WIDTH,
  SIDEBAR_MAX_WIDTH,
  SIDEBAR_MIN_WIDTH,
  type ProjectWorkspace,
  type WorkspaceToolTab,
  type WorkspaceFilterMode,
  type WorkspaceSortMode,
  type GlobalServiceItem,
} from "@/composables/useWorkspaceStore";
import type { DatabaseConnection } from "../../../bindings/devtool/internal/domain/models";

const props = withDefaults(
  defineProps<{
    projects: ProjectWorkspace[];
    activeProjectId: string;
    activeToolTab: WorkspaceToolTab;
    globalServices: GlobalServiceItem[];
    activeGlobalServiceId?: string;
    databases?: DatabaseConnection[];
    activeDatabaseId?: string;
    open?: boolean;
    width?: number;
  }>(),
  {
    activeGlobalServiceId: "",
    databases: () => [],
    activeDatabaseId: "",
    open: true,
    width: SIDEBAR_DEFAULT_WIDTH,
  },
);

const emit = defineEmits<{
  (e: "select-project", projectId: string): void;
  (e: "toggle-pin", projectId: string): void;
  (e: "open-add-project"): void;
  (e: "edit-project", project: ProjectWorkspace): void;
  (e: "delete-project", project: ProjectWorkspace): void;
  (e: "toggle-sidebar"): void;
  (e: "resize-width", width: number): void;
  (e: "reset-width"): void;
  (e: "toggle-global-service", serviceId: string): void;
  (e: "select-global-service", serviceId: string): void;
  (e: "configure-global-service", serviceId: string): void;
  (e: "select-database", connId: string): void;
  (e: "open-add-database"): void;
  (e: "edit-database", conn: DatabaseConnection): void;
  (e: "delete-database", connId: string): void;
}>();

const isResizing = ref(false);
const dbExpanded = ref(true);
const obsExpanded = ref(true);
const paymentExpanded = ref(true);
const databasesGroupExpanded = ref(true);

function driverBadgeLabel(driver: string): string {
  switch (driver) {
    case "postgres":
      return "PG";
    case "mysql":
      return "MY";
    case "mariadb":
      return "MD";
    case "sqlite":
      return "SL";
    default:
      return "DB";
  }
}

function handleMouseMove(e: MouseEvent) {
  if (!isResizing.value) return;
  const clamped = Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, Math.round(e.clientX)));
  emit("resize-width", clamped);
}

function stopResize() {
  if (!isResizing.value) return;
  isResizing.value = false;
  window.removeEventListener("mousemove", handleMouseMove);
  window.removeEventListener("mouseup", stopResize);
}

function startResize(e: MouseEvent) {
  e.preventDefault();
  isResizing.value = true;
  window.addEventListener("mousemove", handleMouseMove);
  window.addEventListener("mouseup", stopResize);
}

onUnmounted(() => {
  stopResize();
});

const filterOpen = ref(false);
const searchQuery = ref("");
const filterMode = ref<WorkspaceFilterMode>("all");
const sortMode = ref<WorkspaceSortMode>("recent");

const filterOptions: { id: WorkspaceFilterMode; label: string }[] = [
  { id: "all", label: "All" },
  { id: "running", label: "Running" },
  { id: "pinned", label: "Pinned" },
];

const sortOptions: { id: WorkspaceSortMode; label: string }[] = [
  { id: "recent", label: "Recently updated" },
  { id: "name-asc", label: "Name (A → Z)" },
  { id: "name-desc", label: "Name (Z → A)" },
  { id: "services", label: "Active services" },
];

const hasActiveFilters = computed(
  () => searchQuery.value.trim() !== "" || filterMode.value !== "all" || sortMode.value !== "recent",
);

const activeSummaryLabel = computed(() => {
  const parts: string[] = [];
  if (filterMode.value !== "all") {
    parts.push(filterOptions.find((o) => o.id === filterMode.value)?.label ?? filterMode.value);
  }
  if (sortMode.value !== "recent") {
    parts.push(sortOptions.find((o) => o.id === sortMode.value)?.label ?? sortMode.value);
  }
  if (searchQuery.value.trim() !== "") {
    parts.push(`"${searchQuery.value.trim()}"`);
  }
  return parts.join(" • ");
});

function resetFilters() {
  searchQuery.value = "";
  filterMode.value = "all";
  sortMode.value = "recent";
}

function linkedRunningServiceCount(proj: ProjectWorkspace): number {
  const linked = proj.linkedServiceIds ?? [];
  return props.globalServices.filter((s) => s.enabled && linked.includes(s.id)).length;
}

function isProjectRunning(proj: ProjectWorkspace): boolean {
  return linkedRunningServiceCount(proj) > 0;
}

function isProjectSelected(projId: string): boolean {
  return (
    props.activeProjectId === projId &&
    props.activeToolTab !== "settings" &&
    props.activeToolTab !== "service-detail" &&
    props.activeToolTab !== "database-studio"
  );
}

const visibleProjects = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  const filtered = props.projects.filter((proj) => {
    if (filterMode.value === "running" && !isProjectRunning(proj)) return false;
    if (filterMode.value === "pinned" && !proj.pinned) return false;
    if (q) {
      const hay = `${proj.name} ${proj.code} ${proj.branch} ${proj.domain}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });

  return [...filtered].sort((a, b) => {
    if (Boolean(a.pinned) !== Boolean(b.pinned)) {
      return a.pinned ? -1 : 1;
    }
    switch (sortMode.value) {
      case "name-asc":
        return a.name.localeCompare(b.name);
      case "name-desc":
        return b.name.localeCompare(a.name);
      case "services": {
        const diff = linkedRunningServiceCount(b) - linkedRunningServiceCount(a);
        if (diff !== 0) return diff;
        return (b.updatedAt ?? 0) - (a.updatedAt ?? 0);
      }
      case "recent":
      default:
        return (b.updatedAt ?? 0) - (a.updatedAt ?? 0);
    }
  });
});

const databaseServices = computed(() =>
  props.globalServices.filter((s) => s.category === "database"),
);

const observabilityServices = computed(() =>
  props.globalServices.filter((s) => s.category === "observability"),
);

const paymentServices = computed(() =>
  props.globalServices.filter((s) => s.category === "payment"),
);

const standaloneServices = computed(() =>
  props.globalServices.filter(
    (s) => s.category !== "database" && s.category !== "observability" && s.category !== "payment",
  ),
);

const databaseEnabledCount = computed(
  () => databaseServices.value.filter((s) => s.enabled).length,
);

const observabilityEnabledCount = computed(
  () => observabilityServices.value.filter((s) => s.enabled).length,
);

const paymentEnabledCount = computed(
  () => paymentServices.value.filter((s) => s.enabled).length,
);

const totalServicesEnabledCount = computed(
  () => props.globalServices.filter((s) => s.enabled).length,
);

function standaloneServiceIcon(category: GlobalServiceItem["category"]) {
  switch (category) {
    case "storage":
      return HardDrive;
    case "search":
      return Search;
    case "realtime":
      return Radio;
    case "observability":
    default:
      return Activity;
  }
}
</script>

<template>
  <aside
    data-testid="project-rail"
    :aria-hidden="!props.open"
    :style="{ width: props.open ? `${props.width}px` : '0px' }"
    :class="[
      'relative h-full flex flex-col bg-[#060A14] shrink-0 select-none overflow-hidden',
      !isResizing && 'transition-[width,opacity] duration-200 ease-out',
      props.open
        ? 'opacity-100 border-r border-border'
        : 'opacity-0 border-r-0 pointer-events-none'
    ]"
  >
    <!-- Fixed-width inner frame prevents text reflow during width collapse -->
    <div :style="{ width: `${props.width}px` }" class="h-full flex flex-col">
      <!-- Top Brand Cell (44px flush with main context header) -->
      <div
        data-testid="project-rail-header"
        class="h-11 px-3 border-b border-border flex items-center justify-between gap-2 shrink-0"
      >
        <div class="flex items-center gap-2.5 min-w-0">
          <img
            src="/favicon-64.png"
            alt="DevTool Logo"
            class="w-6 h-6 rounded-md object-contain shrink-0"
          />
          <span class="text-sm font-bold tracking-tight text-foreground truncate">DevTool</span>
        </div>

        <button
          type="button"
          data-testid="sidebar-collapse-btn"
          title="Close Sidebar (Ctrl+B)"
          class="w-7 h-7 rounded-md flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-card transition-colors cursor-pointer shrink-0"
          @click="emit('toggle-sidebar')"
        >
          <PanelLeftClose class="w-4 h-4" />
        </button>
      </div>

      <!-- Sidebar Body: Top Scrollable Projects + Bottom Anchored Services -->
      <div class="flex-1 min-h-0 flex flex-col overflow-hidden">
        <!-- Group 1: Projects -->
        <div class="flex-1 min-h-0 overflow-y-auto py-3 px-2.5">
          <section data-testid="sidebar-projects-group" class="space-y-1.5">
          <div class="px-1.5 flex items-center justify-between gap-1">
            <div class="flex items-center gap-1.5 min-w-0">
              <span class="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
                Projects
              </span>
              <span
                class="px-1.5 py-0.2 rounded bg-card border border-border font-mono text-[10px] tabular-nums text-muted-foreground"
              >
                {{ visibleProjects.length }}
              </span>
            </div>

            <div class="flex items-center gap-1 shrink-0">
              <Popover v-model:open="filterOpen">
                <PopoverTrigger as-child>
                  <button
                    type="button"
                    data-testid="workspace-filter-btn"
                    title="Filter & Sort Projects"
                    :class="[
                      'relative w-6 h-6 rounded-md border flex items-center justify-center transition-colors cursor-pointer',
                      hasActiveFilters || filterOpen
                        ? 'border-primary/50 bg-primary/15 text-primary'
                        : 'border-border/80 bg-card/50 text-muted-foreground hover:text-primary hover:border-primary/40'
                    ]"
                  >
                    <ListFilter class="w-3.5 h-3.5" />
                    <span
                      v-if="hasActiveFilters"
                      class="absolute -top-0.5 -right-0.5 w-1.5 h-1.5 rounded-full bg-primary"
                    ></span>
                  </button>
                </PopoverTrigger>

                <PopoverContent
                  data-testid="workspace-filter-popover"
                  align="start"
                  side="right"
                  :side-offset="8"
                  class="w-60 p-3 bg-card border-border text-foreground shadow-xl space-y-3"
                >
                  <!-- Search -->
                  <div class="relative flex items-center">
                    <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 pointer-events-none" />
                    <input
                      v-model="searchQuery"
                      data-testid="workspace-filter-search"
                      type="text"
                      placeholder="Filter projects..."
                      class="w-full h-7 pl-7 pr-7 rounded-md bg-[#060A14] border border-border focus:border-primary/60 text-xs text-foreground placeholder:text-muted-foreground/60 outline-none"
                    />
                    <button
                      v-if="searchQuery"
                      type="button"
                      class="absolute right-1.5 text-muted-foreground hover:text-foreground cursor-pointer"
                      title="Clear search"
                      @click="searchQuery = ''"
                    >
                      <X class="w-3 h-3" />
                    </button>
                  </div>

                  <!-- Filter Pills -->
                  <div class="space-y-1.5">
                    <span class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground block">
                      Filter
                    </span>
                    <div class="grid grid-cols-3 gap-1 p-0.5 rounded-md bg-[#060A14] border border-border">
                      <button
                        v-for="opt in filterOptions"
                        :key="opt.id"
                        type="button"
                        :data-testid="`workspace-filter-${opt.id}`"
                        :class="[
                          'py-1 rounded text-[11px] font-medium transition-colors cursor-pointer',
                          filterMode === opt.id
                            ? 'bg-primary text-primary-foreground font-semibold'
                            : 'text-muted-foreground hover:text-foreground'
                        ]"
                        @click="filterMode = opt.id"
                      >
                        {{ opt.label }}
                      </button>
                    </div>
                  </div>

                  <!-- Sort Options -->
                  <div class="space-y-1">
                    <div class="flex items-center gap-1.5 text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
                      <ArrowDownUp class="w-3 h-3" />
                      <span>Sort by</span>
                    </div>
                    <div class="space-y-0.5">
                      <button
                        v-for="opt in sortOptions"
                        :key="opt.id"
                        type="button"
                        :data-testid="`workspace-sort-${opt.id}`"
                        :class="[
                          'w-full px-2 py-1.5 rounded-md text-xs flex items-center justify-between transition-colors cursor-pointer',
                          sortMode === opt.id
                            ? 'bg-primary/15 text-primary font-semibold'
                            : 'text-muted-foreground hover:bg-secondary/60 hover:text-foreground'
                        ]"
                        @click="sortMode = opt.id"
                      >
                        <span>{{ opt.label }}</span>
                        <Check v-if="sortMode === opt.id" class="w-3.5 h-3.5 shrink-0" />
                      </button>
                    </div>
                  </div>

                  <!-- Reset -->
                  <button
                    v-if="hasActiveFilters"
                    type="button"
                    data-testid="workspace-filter-reset"
                    class="w-full py-1 rounded-md border border-border bg-[#060A14] hover:border-primary/40 text-[11px] font-mono text-muted-foreground hover:text-primary transition-colors cursor-pointer"
                    @click="resetFilters"
                  >
                    Reset filters
                  </button>
                </PopoverContent>
              </Popover>

              <button
                type="button"
                data-testid="add-project-btn"
                title="New Isolated Project Workspace"
                class="w-6 h-6 rounded-md border border-dashed border-border hover:border-primary/60 text-muted-foreground hover:text-primary flex items-center justify-center transition-colors cursor-pointer"
                @click="emit('open-add-project')"
              >
                <Plus class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <!-- Active Filter Summary Bar -->
          <div
            v-if="hasActiveFilters"
            class="mx-1 px-2 py-1 rounded-md bg-primary/10 border border-primary/25 flex items-center justify-between gap-1.5 text-[10px] font-mono text-primary"
          >
            <span class="truncate">{{ activeSummaryLabel }}</span>
            <button
              type="button"
              title="Reset filters"
              class="shrink-0 hover:text-foreground cursor-pointer"
              @click="resetFilters"
            >
              <X class="w-3 h-3" />
            </button>
          </div>

          <div
            v-if="props.projects.length === 0"
            data-testid="empty-projects-rail"
            class="mx-1 p-3 rounded-lg bg-card/50 border border-dashed border-border text-center space-y-2"
          >
            <p class="text-[11px] font-mono text-muted-foreground">No projects yet.</p>
            <button
              type="button"
              data-testid="empty-add-project-btn"
              class="px-2.5 py-1 rounded border border-primary/40 bg-primary/10 text-[10px] font-mono text-primary hover:bg-primary/20 cursor-pointer"
              @click="emit('open-add-project')"
            >
              + Add Project
            </button>
          </div>

          <div
            v-else-if="visibleProjects.length === 0"
            class="mx-1 p-3 rounded-lg bg-card/50 border border-dashed border-border text-center space-y-2"
          >
            <p class="text-[11px] font-mono text-muted-foreground">No matching projects.</p>
            <button
              type="button"
              class="px-2 py-0.5 rounded border border-border text-[10px] font-mono text-primary hover:border-primary/50 cursor-pointer"
              @click="resetFilters"
            >
              Reset
            </button>
          </div>

          <div v-else data-testid="workspace-list" class="space-y-1">
            <div
              v-for="proj in visibleProjects"
              :key="proj.id"
              :data-testid="`project-row-${proj.id}`"
              :class="[
                'group relative flex items-center rounded-lg border transition-all',
                isProjectSelected(proj.id)
                  ? 'bg-primary/10 text-foreground border-primary/40 shadow-[0_0_16px_rgba(147,197,253,0.1)]'
                  : 'bg-transparent text-muted-foreground border-transparent hover:bg-card/80 hover:text-foreground hover:border-border/80'
              ]"
            >
              <span
                v-if="isProjectSelected(proj.id)"
                class="absolute left-0 top-2 bottom-2 w-0.5 rounded-r bg-primary"
              ></span>

              <button
                type="button"
                :data-testid="`project-pill-${proj.id}`"
                :title="proj.hasGit && proj.branch ? `${proj.name} (${proj.branch}) — ${proj.domain}` : `${proj.name} — ${proj.domain}`"
                :class="[
                  'flex-1 min-w-0 px-2 py-2 flex items-center gap-2.5 text-left cursor-pointer',
                  proj.pinned && 'pr-8'
                ]"
                @click="emit('select-project', proj.id)"
              >
                <div
                  :class="[
                    'relative w-7 h-7 rounded-md flex items-center justify-center font-mono text-[11px] font-bold border shrink-0',
                    isProjectSelected(proj.id)
                      ? 'bg-primary/15 text-primary border-primary/50'
                      : 'bg-card text-muted-foreground border-border'
                  ]"
                >
                  <span>{{ proj.code }}</span>
                  <span
                    :class="[
                      'absolute -bottom-0.5 -right-0.5 w-2 h-2 rounded-full border border-[#060A14]',
                      isProjectRunning(proj) ? 'bg-emerald-400' : 'bg-slate-500'
                    ]"
                  ></span>
                </div>

                <div class="min-w-0 flex-1">
                  <div class="flex items-center justify-between gap-1.5">
                    <span class="text-xs font-semibold truncate text-foreground">
                      {{ proj.name }}
                    </span>
                    <span class="font-mono text-[10px] tabular-nums text-muted-foreground shrink-0">
                      {{ linkedRunningServiceCount(proj) }}/{{ proj.linkedServiceIds?.length ?? 0 }}
                    </span>
                  </div>
                  <div
                    v-if="proj.hasGit && proj.branch"
                    class="flex items-center gap-1 font-mono text-[10px] text-muted-foreground truncate mt-0.5"
                  >
                    <GitBranch class="w-2.5 h-2.5 text-primary/80 shrink-0" />
                    <span class="truncate">{{ proj.branch }}</span>
                  </div>
                  <div
                    v-else
                    class="font-mono text-[10px] text-muted-foreground truncate mt-0.5"
                  >
                    {{ proj.domain.replace(/^https?:\/\//i, "") }}
                  </div>
                </div>
              </button>

              <div
                class="absolute right-1.5 top-1/2 -translate-y-1/2 flex items-center gap-0.5 rounded-md transition-all group-hover:bg-[#0B1120]/95 group-hover:border group-hover:border-border/80 group-hover:px-0.5 group-hover:py-0.5 group-hover:shadow-sm group-focus-within:bg-[#0B1120]/95 group-focus-within:border group-focus-within:border-border/80 group-focus-within:px-0.5 group-focus-within:py-0.5"
              >
                <button
                  type="button"
                  :data-testid="`pin-project-${proj.id}`"
                  :title="proj.pinned ? 'Unpin project' : 'Pin project'"
                  :class="[
                    'w-5 h-5 rounded items-center justify-center transition-colors cursor-pointer shrink-0',
                    proj.pinned
                      ? 'flex text-primary bg-primary/10 hover:bg-primary/20'
                      : 'hidden group-hover:flex group-focus-within:flex text-muted-foreground hover:text-primary hover:bg-secondary/60'
                  ]"
                  @click.stop="emit('toggle-pin', proj.id)"
                >
                  <PinOff v-if="proj.pinned" class="w-3 h-3" />
                  <Pin v-else class="w-3 h-3" />
                </button>

                <button
                  type="button"
                  :data-testid="`edit-project-${proj.id}`"
                  :title="`Chỉnh sửa ${proj.name}`"
                  class="hidden group-hover:flex group-focus-within:flex w-5 h-5 rounded items-center justify-center text-muted-foreground hover:text-primary hover:bg-secondary/60 transition-colors cursor-pointer shrink-0"
                  @click.stop="emit('edit-project', proj)"
                >
                  <Pencil class="w-3 h-3" />
                </button>

                <button
                  type="button"
                  :data-testid="`delete-project-${proj.id}`"
                  :title="`Xóa ${proj.name}`"
                  class="hidden group-hover:flex group-focus-within:flex w-5 h-5 rounded items-center justify-center text-muted-foreground hover:text-rose-400 hover:bg-rose-500/10 transition-colors cursor-pointer shrink-0"
                  @click.stop="emit('delete-project', proj)"
                >
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>
            </div>
          </div>
          </section>

          <!-- Group 2: Databases -->
          <section data-testid="sidebar-databases-group" class="mt-4 pt-3 border-t border-border/70 space-y-1.5">
            <div class="px-1.5 flex items-center justify-between gap-1">
              <button
                type="button"
                class="flex items-center gap-1.5 min-w-0 text-left cursor-pointer group"
                @click="databasesGroupExpanded = !databasesGroupExpanded"
              >
                <ChevronDown v-if="databasesGroupExpanded" class="w-3 h-3 text-muted-foreground shrink-0" />
                <ChevronRight v-else class="w-3 h-3 text-muted-foreground shrink-0" />
                <span class="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground group-hover:text-foreground">
                  Databases
                </span>
                <span class="px-1.5 py-0.2 rounded bg-card border border-border font-mono text-[10px] tabular-nums text-primary">
                  {{ props.databases.length }}
                </span>
              </button>

              <button
                type="button"
                data-testid="sidebar-add-database-btn"
                title="Add Database Connection"
                class="w-6 h-6 rounded-md flex items-center justify-center text-muted-foreground hover:text-primary hover:bg-card transition-colors cursor-pointer shrink-0"
                @click="emit('open-add-database')"
              >
                <Plus class="w-3.5 h-3.5" />
              </button>
            </div>

            <div v-if="databasesGroupExpanded" class="space-y-1">
              <div
                v-if="props.databases.length === 0"
                class="px-2 py-2 rounded-md border border-dashed border-border/70 text-[11px] font-mono text-muted-foreground"
              >
                Add PostgreSQL, MySQL, SQLite...
              </div>

              <div
                v-for="conn in props.databases"
                :key="conn.id"
                :data-testid="`database-conn-row-${conn.id}`"
                :class="[
                  'group relative flex items-center justify-between gap-1 px-2 py-1.5 rounded-md border transition-colors',
                  props.activeToolTab === 'database-studio' && props.activeDatabaseId === conn.id
                    ? 'bg-primary/10 border-primary/40 text-foreground'
                    : 'border-transparent hover:bg-card/70'
                ]"
              >
                <span
                  v-if="props.activeToolTab === 'database-studio' && props.activeDatabaseId === conn.id"
                  class="absolute left-0 top-1.5 bottom-1.5 w-0.5 rounded-r bg-primary"
                ></span>

                <button
                  type="button"
                  class="flex-1 min-w-0 flex items-center gap-2 text-left cursor-pointer"
                  :title="`${conn.name} (${conn.driver})${conn.ssh_enabled ? ' via SSH' : ''}`"
                  @click="emit('select-database', conn.id)"
                >
                  <span
                    class="w-1.5 h-1.5 rounded-full shrink-0"
                    :style="{ backgroundColor: conn.color || '#38BDF8' }"
                  ></span>
                  <span class="px-1 py-0.2 rounded bg-secondary/80 border border-border font-mono text-[9px] font-bold text-primary shrink-0">
                    {{ driverBadgeLabel(conn.driver) }}
                  </span>
                  <span class="text-xs font-medium text-foreground truncate">{{ conn.name }}</span>
                  <Lock
                    v-if="conn.ssh_enabled"
                    class="w-3 h-3 text-amber-400 shrink-0 ml-auto"
                    title="SSH Tunnel enabled"
                  />
                </button>

                <button
                  type="button"
                  :data-testid="`database-conn-edit-${conn.id}`"
                  :title="`Edit ${conn.name}`"
                  class="w-5 h-5 rounded flex items-center justify-center text-muted-foreground opacity-0 group-hover:opacity-100 focus-visible:opacity-100 hover:text-primary hover:bg-secondary/60 transition-all cursor-pointer shrink-0"
                  @click.stop="emit('edit-database', conn)"
                >
                  <Pencil class="w-3 h-3" />
                </button>

                <button
                  type="button"
                  :data-testid="`database-conn-delete-${conn.id}`"
                  :title="`Delete ${conn.name}`"
                  class="w-5 h-5 rounded flex items-center justify-center text-muted-foreground opacity-0 group-hover:opacity-100 focus-visible:opacity-100 hover:text-rose-400 hover:bg-rose-500/10 transition-all cursor-pointer shrink-0"
                  @click.stop="emit('delete-database', conn.id)"
                >
                  <Trash2 class="w-3 h-3" />
                </button>
              </div>
            </div>
          </section>
        </div>

        <!-- Group 2: Services (Anchored to Bottom) -->
        <div class="shrink-0 max-h-[52%] overflow-y-auto border-t border-border/80 bg-[#060A14] py-3 px-2.5">
          <section
            data-testid="sidebar-services-group"
            class="space-y-2"
          >
          <div class="px-1.5 flex items-center justify-between gap-1">
            <span class="text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
              Services
            </span>
            <span
              class="px-1.5 py-0.2 rounded bg-card border border-border font-mono text-[10px] tabular-nums text-emerald-400"
            >
              {{ totalServicesEnabledCount }}/{{ props.globalServices.length }}
            </span>
          </div>

          <!-- Database Subgroup -->
          <div class="space-y-1">
            <button
              type="button"
              data-testid="sidebar-service-category-database"
              class="w-full px-2 py-1.5 rounded-md flex items-center justify-between gap-2 text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-card/60 transition-colors cursor-pointer"
              @click="dbExpanded = !dbExpanded"
            >
              <span class="flex items-center gap-2 min-w-0">
                <ChevronDown v-if="dbExpanded" class="w-3.5 h-3.5 shrink-0" />
                <ChevronRight v-else class="w-3.5 h-3.5 shrink-0" />
                <Database class="w-3.5 h-3.5 text-primary shrink-0" />
                <span class="truncate">Database</span>
              </span>
              <span class="font-mono text-[10px] tabular-nums text-muted-foreground shrink-0">
                {{ databaseEnabledCount }}/{{ databaseServices.length }}
              </span>
            </button>

            <div v-if="dbExpanded" class="pl-3 space-y-0.5">
              <div
                v-for="svc in databaseServices"
                :key="svc.id"
                :data-testid="`global-service-row-${svc.id}`"
                :class="[
                  'group relative flex items-center justify-between gap-1 px-2 py-1.5 rounded-md border transition-colors',
                  props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id
                    ? 'bg-primary/10 border-primary/40 text-foreground'
                    : 'border-transparent hover:bg-card/70'
                ]"
              >
                <span
                  v-if="props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id"
                  class="absolute left-0 top-1.5 bottom-1.5 w-0.5 rounded-r bg-primary"
                ></span>

                <button
                  type="button"
                  class="flex-1 min-w-0 flex items-center gap-2 text-left cursor-pointer"
                  :title="`${svc.name} ${svc.version} (${svc.endpoint}) — ${svc.description}`"
                  @click="emit('select-global-service', svc.id)"
                >
                  <span
                    :class="[
                      'w-1.5 h-1.5 rounded-full shrink-0',
                      svc.enabled ? 'bg-emerald-400' : 'bg-slate-500'
                    ]"
                  ></span>
                  <span class="text-xs text-foreground truncate">{{ svc.name }}</span>
                  <span class="font-mono text-[10px] tabular-nums text-muted-foreground ml-auto shrink-0">
                    {{ svc.endpoint }}
                  </span>
                </button>

                <button
                  type="button"
                  :data-testid="`global-service-config-${svc.id}`"
                  :title="`Configure ${svc.name}`"
                  :class="[
                    'w-5 h-5 rounded flex items-center justify-center transition-all cursor-pointer shrink-0',
                    props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id
                      ? 'text-primary opacity-100 hover:bg-primary/20'
                      : 'text-muted-foreground opacity-0 group-hover:opacity-100 focus-visible:opacity-100 hover:text-primary hover:bg-secondary/60'
                  ]"
                  @click.stop="emit('configure-global-service', svc.id)"
                >
                  <Settings class="w-3 h-3" />
                </button>

                <button
                  type="button"
                  :data-testid="`global-service-toggle-${svc.id}`"
                  :title="svc.enabled ? `Stop ${svc.name}` : `Start ${svc.name}`"
                  :class="[
                    'w-5 h-5 rounded flex items-center justify-center transition-colors cursor-pointer shrink-0',
                    svc.enabled
                      ? 'text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20'
                      : 'text-muted-foreground hover:text-primary hover:bg-secondary/60'
                  ]"
                  @click.stop="emit('toggle-global-service', svc.id)"
                >
                  <Power class="w-3 h-3" />
                </button>
              </div>
            </div>
          </div>

          <!-- Observability Subgroup -->
          <div class="space-y-1">
            <button
              type="button"
              data-testid="sidebar-service-category-observability"
              class="w-full px-2 py-1.5 rounded-md flex items-center justify-between gap-2 text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-card/60 transition-colors cursor-pointer"
              @click="obsExpanded = !obsExpanded"
            >
              <span class="flex items-center gap-2 min-w-0">
                <ChevronDown v-if="obsExpanded" class="w-3.5 h-3.5 shrink-0" />
                <ChevronRight v-else class="w-3.5 h-3.5 shrink-0" />
                <Activity class="w-3.5 h-3.5 text-primary shrink-0" />
                <span class="truncate">Observability</span>
              </span>
              <span class="font-mono text-[10px] tabular-nums text-muted-foreground shrink-0">
                {{ observabilityEnabledCount }}/{{ observabilityServices.length }}
              </span>
            </button>

            <div v-if="obsExpanded" class="pl-3 space-y-0.5">
              <div
                v-for="svc in observabilityServices"
                :key="svc.id"
                :data-testid="`global-service-row-${svc.id}`"
                :class="[
                  'group relative flex items-center justify-between gap-1 px-2 py-1.5 rounded-md border transition-colors',
                  props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id
                    ? 'bg-primary/10 border-primary/40 text-foreground'
                    : 'border-transparent hover:bg-card/70'
                ]"
              >
                <span
                  v-if="props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id"
                  class="absolute left-0 top-1.5 bottom-1.5 w-0.5 rounded-r bg-primary"
                ></span>

                <button
                  type="button"
                  class="flex-1 min-w-0 flex items-center gap-2 text-left cursor-pointer"
                  :title="`${svc.name} ${svc.version} (${svc.endpoint}) — ${svc.description}`"
                  @click="emit('select-global-service', svc.id)"
                >
                  <span
                    :class="[
                      'w-1.5 h-1.5 rounded-full shrink-0',
                      svc.enabled ? 'bg-emerald-400' : 'bg-slate-500'
                    ]"
                  ></span>
                  <span class="text-xs text-foreground truncate">{{ svc.name }}</span>
                  <span class="font-mono text-[10px] tabular-nums text-muted-foreground ml-auto shrink-0">
                    {{ svc.endpoint }}
                  </span>
                </button>

                <button
                  type="button"
                  :data-testid="`global-service-config-${svc.id}`"
                  :title="`Configure ${svc.name}`"
                  :class="[
                    'w-5 h-5 rounded flex items-center justify-center transition-all cursor-pointer shrink-0',
                    props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id
                      ? 'text-primary opacity-100 hover:bg-primary/20'
                      : 'text-muted-foreground opacity-0 group-hover:opacity-100 focus-visible:opacity-100 hover:text-primary hover:bg-secondary/60'
                  ]"
                  @click.stop="emit('configure-global-service', svc.id)"
                >
                  <Settings class="w-3 h-3" />
                </button>

                <button
                  type="button"
                  :data-testid="`global-service-toggle-${svc.id}`"
                  :title="svc.enabled ? `Stop ${svc.name}` : `Start ${svc.name}`"
                  :class="[
                    'w-5 h-5 rounded flex items-center justify-center transition-colors cursor-pointer shrink-0',
                    svc.enabled
                      ? 'text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20'
                      : 'text-muted-foreground hover:text-primary hover:bg-secondary/60'
                  ]"
                  @click.stop="emit('toggle-global-service', svc.id)"
                >
                  <Power class="w-3 h-3" />
                </button>
              </div>
            </div>
          </div>

          <!-- Payment Subgroup (VietQR Local Emulator) -->
          <div class="space-y-1">
            <button
              type="button"
              data-testid="sidebar-service-category-payment"
              class="w-full px-2 py-1.5 rounded-md flex items-center justify-between gap-2 text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-card/60 transition-colors cursor-pointer"
              @click="paymentExpanded = !paymentExpanded"
            >
              <span class="flex items-center gap-2 min-w-0">
                <ChevronDown v-if="paymentExpanded" class="w-3.5 h-3.5 shrink-0" />
                <ChevronRight v-else class="w-3.5 h-3.5 shrink-0" />
                <CreditCard class="w-3.5 h-3.5 text-primary shrink-0" />
                <span class="truncate">Payment</span>
              </span>
              <span class="font-mono text-[10px] tabular-nums text-muted-foreground shrink-0">
                {{ paymentEnabledCount }}/{{ paymentServices.length }}
              </span>
            </button>

            <div v-if="paymentExpanded" class="pl-3 space-y-0.5">
              <div
                v-for="svc in paymentServices"
                :key="svc.id"
                :data-testid="`global-service-row-${svc.id}`"
                :class="[
                  'group relative flex items-center justify-between gap-1 px-2 py-1.5 rounded-md border transition-colors',
                  props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id
                    ? 'bg-primary/10 border-primary/40 text-foreground'
                    : 'border-transparent hover:bg-card/70'
                ]"
              >
                <span
                  v-if="props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id"
                  class="absolute left-0 top-1.5 bottom-1.5 w-0.5 rounded-r bg-primary"
                ></span>

                <button
                  type="button"
                  class="flex-1 min-w-0 flex items-center gap-2 text-left cursor-pointer"
                  :title="`${svc.name} (${svc.endpoint}) — ${svc.description}`"
                  @click="emit('select-global-service', svc.id)"
                >
                  <span
                    :class="[
                      'w-1.5 h-1.5 rounded-full shrink-0',
                      svc.enabled ? 'bg-emerald-400' : 'bg-slate-500'
                    ]"
                  ></span>
                  <span class="text-xs text-foreground truncate">{{ svc.name }}</span>
                  <span class="font-mono text-[10px] tabular-nums text-muted-foreground ml-auto shrink-0">
                    {{ svc.endpoint }}
                  </span>
                </button>

                <button
                  type="button"
                  :data-testid="`global-service-toggle-${svc.id}`"
                  :title="svc.enabled ? `Stop ${svc.name}` : `Start ${svc.name}`"
                  :class="[
                    'w-5 h-5 rounded flex items-center justify-center transition-colors cursor-pointer shrink-0',
                    svc.enabled
                      ? 'text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20'
                      : 'text-muted-foreground hover:text-primary hover:bg-secondary/60'
                  ]"
                  @click.stop="emit('toggle-global-service', svc.id)"
                >
                  <Power class="w-3 h-3" />
                </button>
              </div>
            </div>
          </div>

          <!-- Standalone Infrastructure Services (RustFS, Meilisearch, Sockudo) -->
          <div class="space-y-0.5">
            <div
              v-for="svc in standaloneServices"
              :key="svc.id"
              :data-testid="`global-service-row-${svc.id}`"
              :class="[
                'group relative flex items-center justify-between gap-1 px-2 py-1.5 rounded-md border transition-colors',
                props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id
                  ? 'bg-primary/10 border-primary/40 text-foreground'
                  : 'border-transparent hover:bg-card/70'
              ]"
            >
              <span
                v-if="props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id"
                class="absolute left-0 top-1.5 bottom-1.5 w-0.5 rounded-r bg-primary"
              ></span>

              <button
                type="button"
                class="flex-1 min-w-0 flex items-center gap-2 text-left cursor-pointer"
                :title="`${svc.name} ${svc.version} (${svc.endpoint}) — ${svc.description}`"
                @click="emit('select-global-service', svc.id)"
              >
                <component
                  :is="standaloneServiceIcon(svc.category)"
                  class="w-3.5 h-3.5 text-primary/80 shrink-0"
                />
                <span class="text-xs font-medium text-foreground truncate">{{ svc.name }}</span>
                <span class="font-mono text-[10px] tabular-nums text-muted-foreground ml-auto shrink-0">
                  {{ svc.endpoint }}
                </span>
              </button>

              <button
                type="button"
                :data-testid="`global-service-config-${svc.id}`"
                :title="`Configure ${svc.name}`"
                :class="[
                  'w-5 h-5 rounded flex items-center justify-center transition-all cursor-pointer shrink-0',
                  props.activeToolTab === 'service-detail' && props.activeGlobalServiceId === svc.id
                    ? 'text-primary opacity-100 hover:bg-primary/20'
                    : 'text-muted-foreground opacity-0 group-hover:opacity-100 focus-visible:opacity-100 hover:text-primary hover:bg-secondary/60'
                ]"
                @click.stop="emit('configure-global-service', svc.id)"
              >
                <Settings class="w-3 h-3" />
              </button>

              <button
                type="button"
                :data-testid="`global-service-toggle-${svc.id}`"
                :title="svc.enabled ? `Stop ${svc.name}` : `Start ${svc.name}`"
                :class="[
                  'w-5 h-5 rounded flex items-center justify-center transition-colors cursor-pointer shrink-0',
                  svc.enabled
                    ? 'text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20'
                    : 'text-muted-foreground hover:text-primary hover:bg-secondary/60'
                ]"
                @click.stop="emit('toggle-global-service', svc.id)"
              >
                <Power class="w-3 h-3" />
              </button>
            </div>
          </div>
          </section>
        </div>
      </div>
    </div>

    <!-- Right-Edge Resize Handle -->
    <div
      v-if="props.open"
      data-testid="sidebar-resize-handle"
      title="Drag to resize (200px–360px) • Double-click to reset"
      class="absolute top-0 right-0 bottom-0 w-1.5 cursor-col-resize z-20 hover:bg-primary/40 active:bg-primary/70 transition-colors"
      @mousedown="startResize"
      @dblclick="emit('reset-width')"
    ></div>
  </aside>
</template>
