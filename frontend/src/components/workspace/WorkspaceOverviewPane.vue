<script setup lang="ts">
import { ref, computed } from "vue";
import {
  FolderGit2,
  GitBranch,
  Globe,
  Layers,
  Database,
  Server,
  ScrollText,
  Copy,
  RefreshCw,
  Trash2,
  Plus,
  Unlink,
  ExternalLink,
  Lock,
  ShieldCheck,
  ArrowUpRight,
  Code2,
  Box,
  Pencil,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { useWorkspaceStore, type ProjectWorkspace } from "@/composables/useWorkspaceStore";
import { InspectProjectDirectory } from "../../../bindings/devtool/internal/bridge/devtoolservice";

const emit = defineEmits<{
  (e: "open-add-project"): void;
  (e: "edit-project", project: ProjectWorkspace): void;
  (e: "delete-project", project: ProjectWorkspace): void;
  (e: "open-add-database"): void;
}>();

const {
  activeProject,
  databaseConnections,
  globalServices,
  serviceActionLoading,
  setToolTab,
  updateProject,
  toggleProjectLinkedDatabase,
  toggleProjectLinkedService,
  toggleGlobalService,
  openGlobalService,
  openDatabaseConnection,
} = useWorkspaceStore();

const rescanning = ref(false);

const linkedDatabases = computed(() => {
  const proj = activeProject.value;
  if (!proj) return [];
  return (proj.linkedDatabaseIds ?? [])
    .map((id) => databaseConnections.value.find((db) => db.id === id))
    .filter((db): db is NonNullable<typeof db> => Boolean(db));
});

const unlinkedDatabases = computed(() => {
  const proj = activeProject.value;
  if (!proj) return [];
  const linked = new Set(proj.linkedDatabaseIds ?? []);
  return databaseConnections.value.filter((db) => !linked.has(db.id));
});

const linkedGlobalServices = computed(() => {
  const proj = activeProject.value;
  if (!proj) return [];
  return (proj.linkedServiceIds ?? [])
    .map((id) => globalServices.value.find((svc) => svc.id === id))
    .filter((svc): svc is NonNullable<typeof svc> => Boolean(svc));
});

const unlinkedGlobalServices = computed(() => {
  const proj = activeProject.value;
  if (!proj) return [];
  const linked = new Set(proj.linkedServiceIds ?? []);
  return globalServices.value.filter((svc) => !linked.has(svc.id));
});

const runningLinkedServicesCount = computed(
  () => linkedGlobalServices.value.filter((s) => s.enabled).length,
);

const linkedSshCount = computed(
  () => linkedDatabases.value.filter((d) => Boolean(d.ssh_enabled)).length,
);

const projectLanguages = computed(() => activeProject.value?.languages ?? []);
const projectFrameworks = computed(() => activeProject.value?.frameworks ?? []);

const languagesSummary = computed(() => {
  const langs = projectLanguages.value;
  if (langs.length === 0) return "Chưa phát hiện";
  if (langs.length <= 3) return langs.join(", ");
  return `${langs.slice(0, 3).join(", ")} +${langs.length - 3}`;
});

async function copyText(text: string, label: string) {
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
    toast.success(`Copied ${label}`);
  } catch {
    toast.info(text);
  }
}

function formatDbSummary(db: (typeof databaseConnections.value)[number]): string {
  if (db.driver === "sqlite") {
    return db.file_path || "~/.devtool/devtool.db";
  }
  return `${db.host || "127.0.0.1"}:${db.port}/${db.database || ""}`;
}

function buildDbDsn(db: (typeof databaseConnections.value)[number]): string {
  if (db.driver === "sqlite") {
    return `sqlite://${db.file_path || ""}`;
  }
  const auth = db.password ? `${db.username}:${db.password}@` : (db.username ? `${db.username}@` : "");
  return `${db.driver}://${auth}${db.host}:${db.port}/${db.database}`;
}

async function handleToggleLinkedService(serviceId: string) {
  try {
    const svc = await toggleGlobalService(serviceId);
    if (svc) {
      toast.info(`${svc.name} (${svc.endpoint}) is now ${svc.enabled ? "ON" : "OFF"}`);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to toggle service container");
  }
}

function matchInspectedServiceIds(refs: string[]): string[] {
  const matched: string[] = [];
  for (const r of refs) {
    const low = r.trim().toLowerCase();
    if (!low) continue;
    const found = globalServices.value.find(
      (s) =>
        s.id.toLowerCase() === low ||
        s.id.toLowerCase() === `global-${low}` ||
        s.name.toLowerCase() === low,
    );
    if (found && !matched.includes(found.id)) {
      matched.push(found.id);
    }
  }
  return matched;
}

function matchInspectedDatabaseIds(refs: string[]): string[] {
  const matched: string[] = [];
  for (const r of refs) {
    const low = r.trim().toLowerCase();
    if (!low) continue;
    const found = databaseConnections.value.find(
      (d) =>
        d.id.toLowerCase() === low ||
        d.name.toLowerCase() === low ||
        d.driver.toLowerCase() === low,
    );
    if (found && !matched.includes(found.id)) {
      matched.push(found.id);
    }
  }
  return matched;
}

async function handleRescanDirectory() {
  const proj = activeProject.value;
  if (!proj || !proj.path) return;
  rescanning.value = true;
  try {
    const info = await InspectProjectDirectory(proj.path);
    if (!info) return;
    const nextServices = Array.from(
      new Set([
        ...proj.linkedServiceIds,
        ...matchInspectedServiceIds(info.service_refs ?? []),
      ]),
    );
    const nextDatabases = Array.from(
      new Set([
        ...proj.linkedDatabaseIds,
        ...matchInspectedDatabaseIds(info.database_refs ?? []),
      ]),
    );
    const nextLanguages = Array.isArray(info.languages) ? info.languages : [];
    const nextFrameworks = Array.isArray(info.frameworks) ? info.frameworks : [];
    updateProject(proj.id, {
      hasGit: Boolean(info.has_git),
      branch: info.has_git ? (info.branch || "") : "",
      languages: nextLanguages,
      frameworks: nextFrameworks,
      configSource: info.has_config_file ? "devtool.yml" : proj.configSource,
      linkedServiceIds: nextServices,
      linkedDatabaseIds: nextDatabases,
    });
    const parts: string[] = [];
    if (nextFrameworks.length > 0) parts.push(`Frameworks: ${nextFrameworks.join(", ")}`);
    if (nextLanguages.length > 0) parts.push(`Languages: ${nextLanguages.join(", ")}`);
    toast.success(
      info.has_config_file
        ? `Synced project metadata from ${info.config_file_path || "devtool.yml"}`
        : parts.length > 0
          ? `Detected ${parts.join(" • ")}`
          : "Refreshed directory metadata",
    );
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Unable to inspect project directory");
  } finally {
    rescanning.value = false;
  }
}
</script>

<template>
  <div class="w-full h-full min-h-0 flex flex-col gap-3.5">
    <!-- Empty State when no projects exist -->
    <div
      v-if="!activeProject"
      data-testid="workspace-empty-state"
      class="flex-1 min-h-[280px] flex items-center justify-center p-8"
    >
      <div class="max-w-md w-full rounded-xl border border-dashed border-border bg-[#0B1120]/70 p-6 text-center space-y-3">
        <div class="w-10 h-10 rounded-lg bg-primary/10 border border-primary/30 text-primary flex items-center justify-center mx-auto">
          <FolderGit2 class="w-5 h-5" />
        </div>
        <div class="space-y-1">
          <h2 class="text-sm font-bold text-foreground">No Project Selected</h2>
          <p class="text-xs font-mono text-muted-foreground leading-relaxed">
            Create a quick project or open an existing directory (with optional devtool.yml auto-detection) to manage linked services, databases, and logs.
          </p>
        </div>
        <Button
          type="button"
          size="sm"
          data-testid="empty-create-project-btn"
          class="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold text-xs cursor-pointer"
          @click="emit('open-add-project')"
        >
          <Plus class="w-3.5 h-3.5 mr-1.5" />
          New Project
        </Button>
      </div>
    </div>

    <template v-else>
      <!-- Top Real Project Summary Ribbon -->
      <div
        data-testid="workspace-telemetry-ribbon"
        class="grid grid-cols-2 xl:grid-cols-4 gap-2.5 shrink-0"
      >
        <div
          data-testid="project-languages-tile"
          class="bg-[#0B1120] border border-border/80 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0"
        >
          <div class="min-w-0">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Languages</div>
            <div class="text-xs font-semibold text-foreground truncate mt-0.5">{{ languagesSummary }}</div>
          </div>
          <div class="flex items-center gap-1.5 font-mono text-xs tabular-nums text-primary shrink-0">
            <Code2 class="w-3.5 h-3.5" />
            <span>{{ projectLanguages.length }}</span>
          </div>
        </div>

        <button
          type="button"
          class="bg-[#0B1120] border border-border/80 hover:border-primary/40 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0 text-left transition-colors cursor-pointer"
          title="Click to copy local URL"
          @click="copyText(activeProject.domain, activeProject.domain)"
        >
          <div class="min-w-0">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Virtual Domain</div>
            <div class="text-xs font-mono text-emerald-400 truncate mt-0.5">{{ activeProject.domain }}</div>
          </div>
          <div class="flex items-center gap-1.5 shrink-0">
            <Badge
              variant="outline"
              :class="[
                'font-mono text-[10px]',
                activeProject.useHttps ? 'border-emerald-500/40 text-emerald-400' : 'border-border text-muted-foreground'
              ]"
            >
              {{ activeProject.useHttps ? "HTTPS" : "HTTP" }}
            </Badge>
            <Globe class="w-3.5 h-3.5 text-muted-foreground" />
          </div>
        </button>

        <div class="bg-[#0B1120] border border-border/80 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0">
          <div class="min-w-0">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Linked Services</div>
            <div class="text-xs font-semibold text-foreground truncate mt-0.5">
              {{ runningLinkedServicesCount }} running
            </div>
          </div>
          <div class="flex items-center gap-1.5 font-mono text-xs tabular-nums text-emerald-400 shrink-0">
            <Layers class="w-3.5 h-3.5 text-primary" />
            <span>{{ runningLinkedServicesCount }}/{{ linkedGlobalServices.length }}</span>
          </div>
        </div>

        <div class="bg-[#0B1120] border border-border/80 rounded-lg px-3 py-2 flex items-center justify-between gap-2 min-w-0">
          <div class="min-w-0">
            <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">Linked Databases</div>
            <div class="text-xs font-semibold text-foreground truncate mt-0.5">
              {{ linkedDatabases.length === 0 ? "None linked" : `${linkedDatabases.length} saved (${linkedSshCount} SSH)` }}
            </div>
          </div>
          <div class="flex items-center gap-1.5 font-mono text-xs tabular-nums text-primary shrink-0">
            <Database class="w-3.5 h-3.5" />
            <span>{{ linkedDatabases.length }}</span>
          </div>
        </div>
      </div>

      <!-- Main Split: Real Project Metadata & Linked Resources -->
      <div class="flex-1 min-h-0 grid grid-cols-1 lg:grid-cols-12 gap-3.5">
        <!-- LEFT 7 COLS: Project Config + Linked Services -->
        <section class="lg:col-span-7 flex flex-col gap-3.5 min-h-0 min-w-0 lg:overflow-y-auto pr-0.5">
          <!-- Project Metadata & Actions -->
          <Card data-testid="project-info-card" class="bg-card border-border overflow-hidden py-0 gap-0 shrink-0">
            <CardHeader class="px-4 py-2.5 border-b border-border/80 bg-[#0B1120] flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <FolderGit2 class="w-4 h-4 text-primary shrink-0" />
                <CardTitle class="text-xs font-bold uppercase tracking-wider truncate">
                  Project Details — {{ activeProject.name }}
                </CardTitle>
                <Badge
                  v-if="activeProject.hasGit && activeProject.branch"
                  data-testid="project-detail-git-branch"
                  variant="outline"
                  class="font-mono text-[10px] border-primary/40 bg-primary/10 text-primary shrink-0 flex items-center gap-1"
                >
                  <GitBranch class="w-2.5 h-2.5" />
                  <span>{{ activeProject.branch }}</span>
                </Badge>
                <Badge
                  v-if="activeProject.configSource"
                  variant="outline"
                  class="font-mono text-[10px] border-emerald-500/40 bg-emerald-500/10 text-emerald-300 shrink-0"
                >
                  {{ activeProject.configSource }}
                </Badge>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  data-testid="project-rescan-btn"
                  :disabled="rescanning || !activeProject.path"
                  class="h-7 px-2.5 text-[11px] font-mono border-border hover:border-primary/40 hover:text-primary cursor-pointer"
                  @click="handleRescanDirectory"
                >
                  <RefreshCw :class="['w-3 h-3 mr-1', rescanning && 'animate-spin']" />
                  {{ rescanning ? "Scanning..." : "Re-scan" }}
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  data-testid="project-edit-btn"
                  class="h-7 px-2.5 text-[11px] font-mono border-border hover:border-primary/40 hover:text-primary cursor-pointer"
                  @click="emit('edit-project', activeProject)"
                >
                  <Pencil class="w-3 h-3 mr-1" />
                  Edit
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  data-testid="project-delete-btn"
                  class="h-7 px-2.5 text-[11px] font-mono border-border text-muted-foreground hover:border-rose-500/40 hover:text-rose-300 cursor-pointer"
                  @click="emit('delete-project', activeProject)"
                >
                  <Trash2 class="w-3 h-3 mr-1" />
                  Delete
                </Button>
              </div>
            </CardHeader>

            <CardContent class="p-4 grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs font-mono">
              <div class="rounded-lg bg-[#060A14] border border-border/80 px-3 py-2 space-y-0.5 min-w-0 sm:col-span-2">
                <div class="flex items-center justify-between gap-2">
                  <span class="text-[10px] uppercase tracking-wider text-muted-foreground">Directory Path</span>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 text-[10px] text-primary hover:underline cursor-pointer"
                    @click="copyText(activeProject.path, 'project path')"
                  >
                    <Copy class="w-2.5 h-2.5" />
                    Copy
                  </button>
                </div>
                <div class="text-slate-200 truncate select-text">{{ activeProject.path }}</div>
              </div>

              <div
                :class="[
                  'rounded-lg bg-[#060A14] border border-border/80 px-3 py-2 space-y-0.5 min-w-0',
                  !(activeProject.hasGit && activeProject.branch) && 'sm:col-span-2',
                ]"
              >
                <span class="text-[10px] uppercase tracking-wider text-muted-foreground block">Virtual Domain</span>
                <div class="flex items-center justify-between gap-2">
                  <span class="text-emerald-400 truncate select-text">{{ activeProject.domain }}</span>
                  <Badge variant="outline" class="text-[10px] border-border shrink-0">
                    {{ activeProject.useHttps ? "HTTPS" : "HTTP" }}
                  </Badge>
                </div>
              </div>

              <div
                v-if="activeProject.hasGit && activeProject.branch"
                data-testid="project-detail-git-box"
                class="rounded-lg bg-[#060A14] border border-border/80 px-3 py-2 space-y-0.5 min-w-0"
              >
                <span class="text-[10px] uppercase tracking-wider text-muted-foreground block">Git Branch</span>
                <div class="flex items-center gap-1.5 text-primary truncate">
                  <GitBranch class="w-3 h-3 shrink-0" />
                  <span class="truncate">{{ activeProject.branch }}</span>
                </div>
              </div>

              <div
                data-testid="project-languages-list"
                class="rounded-lg bg-[#060A14] border border-border/80 px-3 py-2 space-y-1.5 min-w-0 sm:col-span-1"
              >
                <div class="flex items-center justify-between gap-2">
                  <span class="text-[10px] uppercase tracking-wider text-muted-foreground">Ngôn ngữ sử dụng</span>
                  <span class="text-[10px] tabular-nums text-muted-foreground">{{ projectLanguages.length }}</span>
                </div>
                <div v-if="projectLanguages.length > 0" class="flex flex-wrap gap-1.5">
                  <Badge
                    v-for="lang in projectLanguages"
                    :key="lang"
                    variant="outline"
                    class="text-[11px] font-mono border-primary/30 bg-primary/10 text-primary"
                  >
                    {{ lang }}
                  </Badge>
                </div>
                <div v-else class="text-[11px] text-muted-foreground">
                  Chưa phát hiện ngôn ngữ (thư mục trống hoặc bấm Re-scan).
                </div>
              </div>

              <div
                data-testid="project-frameworks-list"
                class="rounded-lg bg-[#060A14] border border-border/80 px-3 py-2 space-y-1.5 min-w-0 sm:col-span-1"
              >
                <div class="flex items-center justify-between gap-2">
                  <span class="text-[10px] uppercase tracking-wider text-muted-foreground flex items-center gap-1">
                    <Box class="w-3 h-3 text-emerald-400/80" />
                    Frameworks
                  </span>
                  <span class="text-[10px] tabular-nums text-muted-foreground">{{ projectFrameworks.length }}</span>
                </div>
                <div v-if="projectFrameworks.length > 0" class="flex flex-wrap gap-1.5">
                  <Badge
                    v-for="fw in projectFrameworks"
                    :key="fw"
                    variant="outline"
                    class="text-[11px] font-mono border-emerald-500/35 bg-emerald-500/10 text-emerald-300"
                  >
                    {{ fw }}
                  </Badge>
                </div>
                <div v-else class="text-[11px] text-muted-foreground">
                  Chưa phát hiện framework (bấm Re-scan).
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Linked Services Management -->
          <Card data-testid="project-linked-services-card" class="bg-card border-border overflow-hidden py-0 gap-0 shrink-0">
            <CardHeader class="px-4 py-2.5 border-b border-border/80 bg-[#0B1120] flex flex-row items-center justify-between gap-2">
              <CardTitle class="text-xs font-bold uppercase tracking-wider flex items-center gap-2">
                <Layers class="w-3.5 h-3.5 text-primary" />
                Linked Services
              </CardTitle>
              <span class="font-mono text-[10px] tabular-nums text-muted-foreground">
                {{ runningLinkedServicesCount }}/{{ linkedGlobalServices.length }} running
              </span>
            </CardHeader>

            <CardContent class="p-3.5 space-y-2.5">
              <div
                v-if="linkedGlobalServices.length === 0"
                class="px-3 py-4 rounded-lg bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
              >
                No workstation services linked to {{ activeProject.name }} yet.
              </div>

              <div
                v-for="svc in linkedGlobalServices"
                :key="svc.id"
                :data-testid="`project-service-row-${svc.id}`"
                class="flex items-center justify-between gap-2 px-3 py-2 rounded-lg bg-[#060A14]/80 border border-border/80 hover:border-primary/30 transition-colors"
              >
                <div class="flex items-center gap-2.5 min-w-0">
                  <span
                    :class="[
                      'w-2 h-2 rounded-full shrink-0',
                      svc.enabled ? 'bg-emerald-400' : 'bg-slate-500'
                    ]"
                  ></span>
                  <div class="min-w-0">
                    <div class="text-xs font-semibold text-foreground truncate">{{ svc.name }}</div>
                    <div class="text-[10px] font-mono text-muted-foreground truncate">
                      v{{ svc.version }} • {{ svc.endpoint || "container" }}
                    </div>
                  </div>
                </div>

                <div class="flex items-center gap-2 shrink-0">
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    class="h-6 px-2 text-[10px] font-mono border-border hover:border-primary/40 hover:text-primary cursor-pointer"
                    @click="openGlobalService(svc.id, 'ui')"
                  >
                    Open
                    <ExternalLink class="w-2.5 h-2.5 ml-1" />
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    title="Unlink service from project"
                    class="h-6 px-1.5 text-[10px] font-mono text-muted-foreground hover:text-rose-300 cursor-pointer"
                    @click="toggleProjectLinkedService(activeProject.id, svc.id)"
                  >
                    <Unlink class="w-3 h-3" />
                  </Button>
                  <Switch
                    :data-testid="`project-service-toggle-${svc.id}`"
                    :disabled="Boolean(serviceActionLoading[svc.id])"
                    :model-value="svc.enabled"
                    @update:model-value="handleToggleLinkedService(svc.id)"
                  />
                </div>
              </div>

              <!-- Quick Link Available Services -->
              <div v-if="unlinkedGlobalServices.length > 0" class="pt-2 border-t border-border/60 space-y-1.5">
                <span class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground block">
                  Link Workstation Service
                </span>
                <div class="flex flex-wrap gap-1.5">
                  <button
                    v-for="svc in unlinkedGlobalServices"
                    :key="svc.id"
                    type="button"
                    :data-testid="`link-service-btn-${svc.id}`"
                    class="px-2 py-1 rounded border border-border bg-[#060A14] hover:border-primary/40 hover:text-primary text-[11px] font-mono text-muted-foreground flex items-center gap-1 transition-colors cursor-pointer"
                    @click="toggleProjectLinkedService(activeProject.id, svc.id)"
                  >
                    <Plus class="w-3 h-3" />
                    <span>{{ svc.name }}</span>
                  </button>
                </div>
              </div>
            </CardContent>
          </Card>
        </section>

        <!-- RIGHT 5 COLS: Linked Databases & Quick Views -->
        <section class="lg:col-span-5 flex flex-col gap-3.5 min-h-0 min-w-0 lg:overflow-y-auto pr-0.5">
          <!-- Linked Databases -->
          <Card data-testid="project-linked-databases-card" class="bg-card border-border overflow-hidden py-0 gap-0 shrink-0">
            <CardHeader class="px-4 py-2.5 border-b border-border/80 bg-[#0B1120] flex flex-row items-center justify-between gap-2">
              <CardTitle class="text-xs font-bold uppercase tracking-wider flex items-center gap-2">
                <Database class="w-3.5 h-3.5 text-primary" />
                Linked Databases
              </CardTitle>
              <Button
                type="button"
                size="sm"
                variant="outline"
                class="h-6 px-2 text-[10px] font-mono border-border hover:border-primary/40 hover:text-primary cursor-pointer"
                @click="emit('open-add-database')"
              >
                <Plus class="w-2.5 h-2.5 mr-1" />
                New DB
              </Button>
            </CardHeader>

            <CardContent class="p-3.5 space-y-2.5">
              <div
                v-if="linkedDatabases.length === 0"
                class="px-3 py-4 rounded-lg bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
              >
                No database connections linked to {{ activeProject.name }} yet.
              </div>

              <div
                v-for="db in linkedDatabases"
                :key="db.id"
                :data-testid="`project-db-row-${db.id}`"
                class="p-2.5 rounded-lg bg-[#060A14]/80 border border-border/80 hover:border-primary/30 transition-colors space-y-1.5"
              >
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-2 min-w-0">
                    <span
                      class="w-2 h-2 rounded-full shrink-0"
                      :style="{ backgroundColor: db.color || '#38BDF8' }"
                    ></span>
                    <span class="text-xs font-semibold text-foreground truncate">{{ db.name }}</span>
                    <Badge variant="outline" class="font-mono text-[10px] uppercase border-primary/30 text-primary shrink-0">
                      {{ db.driver }}
                    </Badge>
                    <Lock v-if="db.ssh_enabled" class="w-3 h-3 text-amber-400 shrink-0" title="SSH Tunnel enabled" />
                    <ShieldCheck v-if="db.read_only" class="w-3 h-3 text-rose-400 shrink-0" title="Read-Only mode" />
                  </div>
                  <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    title="Unlink database from project"
                    class="h-6 px-1.5 text-[10px] font-mono text-muted-foreground hover:text-rose-300 cursor-pointer shrink-0"
                    @click="toggleProjectLinkedDatabase(activeProject.id, db.id)"
                  >
                    <Unlink class="w-3 h-3" />
                  </Button>
                </div>

                <div class="flex items-center justify-between gap-2">
                  <span class="font-mono text-[11px] text-muted-foreground truncate">
                    {{ formatDbSummary(db) }}
                  </span>
                  <div class="flex items-center gap-1 shrink-0">
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      class="h-6 px-2 text-[10px] font-mono border-border hover:border-primary/40 cursor-pointer"
                      @click="copyText(buildDbDsn(db), `${db.name} DSN`)"
                    >
                      <Copy class="w-2.5 h-2.5 mr-1" />
                      DSN
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      class="h-6 px-2 text-[10px] font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
                      @click="openDatabaseConnection(db.id)"
                    >
                      Studio
                      <ArrowUpRight class="w-2.5 h-2.5 ml-0.5" />
                    </Button>
                  </div>
                </div>
              </div>

              <!-- Quick Link Available DBs -->
              <div v-if="unlinkedDatabases.length > 0" class="pt-2 border-t border-border/60 space-y-1.5">
                <span class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground block">
                  Link Saved Database
                </span>
                <div class="flex flex-wrap gap-1.5">
                  <button
                    v-for="db in unlinkedDatabases"
                    :key="db.id"
                    type="button"
                    :data-testid="`link-db-btn-${db.id}`"
                    class="px-2 py-1 rounded border border-border bg-[#060A14] hover:border-primary/40 hover:text-primary text-[11px] font-mono text-muted-foreground flex items-center gap-1 transition-colors cursor-pointer"
                    @click="toggleProjectLinkedDatabase(activeProject.id, db.id)"
                  >
                    <Plus class="w-3 h-3" />
                    <span>{{ db.name }}</span>
                  </button>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Linked Resources Quick Access & Navigation -->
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

          <!-- Real Quick Navigation to Project Sub-views -->
          <Card data-testid="project-quick-nav-card" class="bg-card border-border overflow-hidden py-0 gap-0 shrink-0">
            <CardHeader class="px-3.5 py-2.5 border-b border-border/80 bg-[#0B1120]">
              <CardTitle class="text-xs font-bold uppercase tracking-wider">Project Tools</CardTitle>
            </CardHeader>
            <CardContent class="p-3 grid grid-cols-2 gap-2">
              <button
                type="button"
                class="p-2.5 rounded-lg bg-[#060A14] border border-border/80 hover:border-primary/40 text-left transition-colors cursor-pointer space-y-0.5"
                @click="setToolTab('services')"
              >
                <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
                  <Layers class="w-3.5 h-3.5 text-primary" />
                  <span>Services</span>
                </div>
                <div class="text-[10px] font-mono text-muted-foreground">Containers &amp; links</div>
              </button>

              <button
                type="button"
                class="p-2.5 rounded-lg bg-[#060A14] border border-border/80 hover:border-primary/40 text-left transition-colors cursor-pointer space-y-0.5"
                @click="setToolTab('dsn')"
              >
                <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
                  <Database class="w-3.5 h-3.5 text-primary" />
                  <span>DB / DSN</span>
                </div>
                <div class="text-[10px] font-mono text-muted-foreground">DSNs &amp; SQLite Vault</div>
              </button>

              <button
                type="button"
                class="p-2.5 rounded-lg bg-[#060A14] border border-border/80 hover:border-primary/40 text-left transition-colors cursor-pointer space-y-0.5"
                @click="setToolTab('vps')"
              >
                <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
                  <Server class="w-3.5 h-3.5 text-primary" />
                  <span>VPS / SSH</span>
                </div>
                <div class="text-[10px] font-mono text-muted-foreground">SSH hosts &amp; ping</div>
              </button>

              <button
                type="button"
                class="p-2.5 rounded-lg bg-[#060A14] border border-border/80 hover:border-primary/40 text-left transition-colors cursor-pointer space-y-0.5"
                @click="setToolTab('logs')"
              >
                <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
                  <ScrollText class="w-3.5 h-3.5 text-primary" />
                  <span>Activity Log</span>
                </div>
                <div class="text-[10px] font-mono text-muted-foreground">Audit trail &amp; container logs</div>
              </button>
            </CardContent>
          </Card>
        </section>
      </div>
    </template>
  </div>
</template>
