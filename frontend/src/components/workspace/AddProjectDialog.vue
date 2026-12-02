<script setup lang="ts">
import { ref, computed, watch } from "vue";
import {
  FolderGit2,
  Zap,
  FolderOpen,
  FileCode2,
  Database,
  Layers,
  Globe,
  Loader2,
  Pencil,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import {
  PickProjectDirectory,
  InspectProjectDirectory,
  CreateProjectDirectory,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type { DatabaseConnection } from "../../../bindings/devtool/internal/domain/models";
import type { AddProjectInput, GlobalServiceItem, ProjectWorkspace } from "@/composables/useWorkspaceStore";

const props = withDefaults(
  defineProps<{
    open: boolean;
    editingProject?: ProjectWorkspace | null;
    databases?: DatabaseConnection[];
    globalServices?: GlobalServiceItem[];
  }>(),
  {
    editingProject: null,
    databases: () => [],
    globalServices: () => [],
  },
);

const emit = defineEmits<{
  (e: "update:open", value: boolean): void;
  (e: "create", payload: AddProjectInput): void;
  (e: "update", payload: { id: string; patch: Partial<Omit<ProjectWorkspace, "id">> }): void;
}>();

const isEditMode = computed(() => Boolean(props.editingProject));

const mode = ref<"quick" | "existing">("quick");
const name = ref("");
const code = ref("");
const domainHost = ref("");
const useHttps = ref(false);
const path = ref("");
const hasGit = ref(false);
const branch = ref("");
const runtime = ref("");
const languages = ref<string[]>([]);
const frameworks = ref<string[]>([]);
const linkedDatabaseIds = ref<string[]>([]);
const linkedServiceIds = ref<string[]>([]);
const configDetected = ref(false);
const configSource = ref("");
const inspectingDir = ref(false);
const creatingDir = ref(false);
const nameManuallyEdited = ref(false);
const codeManuallyEdited = ref(false);
const domainManuallyEdited = ref(false);
const errorMsg = ref("");

function slugifyName(raw: string): string {
  return raw
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9-]+/g, "-")
    .replace(/^-|-$/g, "");
}

function deriveRailCode(raw: string): string {
  const tokens = raw
    .trim()
    .split(/[^a-zA-Z0-9]+/)
    .filter(Boolean);
  if (tokens.length === 0) return "";
  if (tokens.length === 1) {
    return tokens[0].slice(0, 2).toUpperCase();
  }
  return tokens
    .slice(0, 3)
    .map((t) => t[0])
    .join("")
    .toUpperCase();
}

const resolvedVirtualDomain = computed(() => {
  const host = domainHost.value.trim().replace(/^https?:\/\//i, "") || `${slugifyName(name.value) || "my-app"}.test`;
  return `${useHttps.value ? "https://" : "http://"}${host}`;
});

watch(
  [() => props.open, () => props.editingProject],
  ([isOpen, proj]) => {
    if (!isOpen) return;
    if (proj) {
      mode.value = "existing";
      name.value = proj.name;
      code.value = proj.code;
      domainHost.value = proj.domain.replace(/^https?:\/\//i, "");
      useHttps.value = Boolean(proj.useHttps);
      path.value = proj.path;
      hasGit.value = Boolean(proj.hasGit);
      branch.value = proj.hasGit ? (proj.branch || "") : "";
      runtime.value = proj.runtime || "";
      languages.value = [...(proj.languages ?? [])];
      frameworks.value = [...(proj.frameworks ?? [])];
      linkedDatabaseIds.value = [...(proj.linkedDatabaseIds ?? [])];
      linkedServiceIds.value = [...(proj.linkedServiceIds ?? [])];
      configSource.value = proj.configSource || "";
      configDetected.value = Boolean(proj.configSource);
      creatingDir.value = false;
      nameManuallyEdited.value = true;
      codeManuallyEdited.value = true;
      domainManuallyEdited.value = true;
      errorMsg.value = "";
      return;
    }

    mode.value = "quick";
    name.value = "";
    code.value = "";
    domainHost.value = "";
    useHttps.value = false;
    path.value = "";
    hasGit.value = false;
    branch.value = "";
    runtime.value = "";
    languages.value = [];
    frameworks.value = [];
    linkedDatabaseIds.value = [];
    linkedServiceIds.value = [];
    configDetected.value = false;
    configSource.value = "";
    creatingDir.value = false;
    nameManuallyEdited.value = false;
    codeManuallyEdited.value = false;
    domainManuallyEdited.value = false;
    errorMsg.value = "";
  },
);

watch(name, (val) => {
  if (isEditMode.value) return;
  if (!codeManuallyEdited.value) {
    code.value = deriveRailCode(val);
  }
  if (!domainManuallyEdited.value) {
    const slug = slugifyName(val);
    domainHost.value = slug ? `${slug}.test` : "";
  }
  if (mode.value === "quick" && val.trim()) {
    const slug = slugifyName(val);
    if (slug) {
      path.value = `~/workspace/${slug}`;
    }
  }
});

function handlePathBlurOrInput(newPath: string) {
  path.value = newPath;
  if (!isEditMode.value && mode.value === "existing" && !nameManuallyEdited.value) {
    const clean = newPath.trim().replace(/[\\/]+$/, "");
    const folder = clean.split(/[\\/]/).filter(Boolean).pop();
    if (folder) {
      name.value = folder;
    }
  }
}

function matchRefsToDatabases(refs: string[]): string[] {
  const matched: string[] = [];
  for (const r of refs) {
    const q = r.trim().toLowerCase();
    if (!q) continue;
    const found = props.databases.find(
      (db) =>
        db.id.toLowerCase() === q ||
        db.name.toLowerCase() === q ||
        db.database.toLowerCase() === q ||
        db.driver.toLowerCase() === q,
    );
    if (found && !matched.includes(found.id)) {
      matched.push(found.id);
    }
  }
  return matched;
}

function matchRefsToServices(refs: string[]): string[] {
  const matched: string[] = [];
  for (const r of refs) {
    const q = r.trim().toLowerCase();
    if (!q) continue;
    const found = props.globalServices.find((svc) => {
      const shortId = svc.id.replace(/^global-/, "").toLowerCase();
      return svc.id.toLowerCase() === q || shortId === q || svc.name.toLowerCase() === q;
    });
    if (found && !matched.includes(found.id)) {
      matched.push(found.id);
    }
  }
  return matched;
}

async function inspectDirectory(targetDir: string) {
  const trimmed = targetDir.trim();
  if (!trimmed) return;
  inspectingDir.value = true;
  errorMsg.value = "";
  try {
    const info = await InspectProjectDirectory(trimmed);
    path.value = info.path || trimmed;
    if (isEditMode.value) {
      if (!name.value.trim() && info.name) {
        name.value = info.name;
      }
      if (!code.value.trim()) {
        if (info.code) {
          code.value = info.code.trim().toUpperCase().slice(0, 3);
        } else if (info.name) {
          code.value = deriveRailCode(info.name);
        }
      }
      if (!domainHost.value.trim() && info.domain) {
        domainHost.value = info.domain.replace(/^https?:\/\//i, "");
        useHttps.value = Boolean(info.use_https);
      }
    } else {
      if (info.name) {
        name.value = info.name;
        nameManuallyEdited.value = false;
      }
      if (info.code) {
        code.value = info.code.trim().toUpperCase().slice(0, 3);
        codeManuallyEdited.value = true;
      } else if (!codeManuallyEdited.value && info.name) {
        code.value = deriveRailCode(info.name);
      }
      if (info.domain) {
        domainHost.value = info.domain.replace(/^https?:\/\//i, "");
        domainManuallyEdited.value = true;
      }
      useHttps.value = Boolean(info.use_https);
    }
    hasGit.value = Boolean(info.has_git);
    branch.value = info.has_git ? (info.branch || "") : "";
    runtime.value = info.runtime || "";
    languages.value = Array.isArray(info.languages) ? info.languages : [];
    frameworks.value = Array.isArray(info.frameworks) ? info.frameworks : [];

    configDetected.value = Boolean(info.has_config_file);
    configSource.value = info.has_config_file ? "devtool.yml" : (isEditMode.value ? configSource.value : "");

    const dbRefs = info.database_refs ?? [];
    const svcRefs = info.service_refs ?? [];
    if (dbRefs.length > 0) {
      const matchedDbs = matchRefsToDatabases(dbRefs);
      linkedDatabaseIds.value = isEditMode.value
        ? Array.from(new Set([...linkedDatabaseIds.value, ...matchedDbs]))
        : matchedDbs;
    }
    if (svcRefs.length > 0) {
      const matchedSvcs = matchRefsToServices(svcRefs);
      linkedServiceIds.value = isEditMode.value
        ? Array.from(new Set([...linkedServiceIds.value, ...matchedSvcs]))
        : matchedSvcs;
    }

    if (info.has_config_file) {
      toast.success(`Loaded project setup from devtool.yml`);
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : "Failed to inspect project directory";
    errorMsg.value = msg;
  } finally {
    inspectingDir.value = false;
  }
}

async function handlePickDirectory() {
  errorMsg.value = "";
  try {
    const picked = await PickProjectDirectory();
    if (picked && picked.trim()) {
      handlePathBlurOrInput(picked);
      await inspectDirectory(picked);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Could not open folder picker");
  }
}

function toggleLinkedDatabase(dbId: string) {
  if (linkedDatabaseIds.value.includes(dbId)) {
    linkedDatabaseIds.value = linkedDatabaseIds.value.filter((id) => id !== dbId);
  } else {
    linkedDatabaseIds.value = [...linkedDatabaseIds.value, dbId];
  }
}

function toggleLinkedService(svcId: string) {
  if (linkedServiceIds.value.includes(svcId)) {
    linkedServiceIds.value = linkedServiceIds.value.filter((id) => id !== svcId);
  } else {
    linkedServiceIds.value = [...linkedServiceIds.value, svcId];
  }
}

function isStandalonePreviewRuntimeError(err: unknown): boolean {
  if (typeof window === "undefined") return false;
  const port = window.location.port;
  if (port !== "4173" && port !== "5173") return false;
  const msg = String(err instanceof Error ? err.message : err || "").trim().toLowerCase();
  return (
    msg === "" ||
    msg.includes("404") ||
    msg.includes("405") ||
    msg.includes("not found") ||
    msg.includes("method not allowed") ||
    msg.includes("failed to fetch") ||
    msg.includes("unexpected token") ||
    msg.includes("json") ||
    msg.includes("runtime")
  );
}

async function handleSubmit() {
  if (isEditMode.value && props.editingProject) {
    if (!name.value.trim()) {
      errorMsg.value = "Project name is required.";
      return;
    }
    if (!path.value.trim()) {
      errorMsg.value = "Project folder path is required.";
      return;
    }

    emit("update", {
      id: props.editingProject.id,
      patch: {
        name: name.value.trim(),
        code: code.value.trim(),
        domain: resolvedVirtualDomain.value,
        useHttps: useHttps.value,
        path: path.value.trim(),
        hasGit: hasGit.value,
        branch: hasGit.value ? branch.value.trim() : "",
        runtime: runtime.value.trim(),
        languages: languages.value,
        frameworks: frameworks.value,
        linkedDatabaseIds: linkedDatabaseIds.value,
        linkedServiceIds: linkedServiceIds.value,
        configSource: configSource.value || undefined,
      },
    });
    emit("update:open", false);
    return;
  }

  if (mode.value === "existing" && !path.value.trim()) {
    errorMsg.value = "Please select or enter an existing project folder.";
    return;
  }
  if (!name.value.trim()) {
    errorMsg.value = "Project name is required.";
    return;
  }

  let resolvedPath = path.value.trim();
  if (mode.value === "quick") {
    const targetPath = resolvedPath || `~/workspace/${slugifyName(name.value) || "project"}`;
    creatingDir.value = true;
    errorMsg.value = "";
    try {
      const created = await CreateProjectDirectory(targetPath);
      resolvedPath = created?.trim() || targetPath;
    } catch (err) {
      if (isStandalonePreviewRuntimeError(err)) {
        resolvedPath = targetPath;
      } else {
        errorMsg.value = (err instanceof Error && err.message) ? err.message : "Failed to create project directory";
        return;
      }
    } finally {
      creatingDir.value = false;
    }
  }

  emit("create", {
    mode: mode.value,
    name: name.value.trim(),
    code: code.value.trim(),
    domain: resolvedVirtualDomain.value,
    useHttps: useHttps.value,
    path: resolvedPath,
    hasGit: mode.value === "existing" ? hasGit.value : false,
    branch: mode.value === "existing" && hasGit.value ? branch.value.trim() : "",
    runtime: runtime.value.trim(),
    languages: mode.value === "existing" ? languages.value : [],
    frameworks: mode.value === "existing" ? frameworks.value : [],
    linkedDatabaseIds: linkedDatabaseIds.value,
    linkedServiceIds: linkedServiceIds.value,
    configSource: configSource.value || undefined,
  });
  emit("update:open", false);
}
</script>

<template>
  <Dialog :open="props.open" @update:open="(v) => emit('update:open', v)">
    <DialogContent class="sm:max-w-[560px] max-h-[90vh] overflow-y-auto bg-card border-border">
      <DialogHeader>
        <DialogTitle data-testid="project-dialog-title" class="flex items-center gap-2 text-base">
          <Pencil v-if="isEditMode" class="w-4 h-4 text-primary" />
          <FolderGit2 v-else class="w-4 h-4 text-primary" />
          {{ isEditMode ? "Chỉnh sửa dự án" : "New Isolated Project Workspace" }}
        </DialogTitle>
        <DialogDescription class="text-xs text-muted-foreground">
          <template v-if="isEditMode">
            Cập nhật thông tin dự án, đường dẫn thư mục, virtual host và các services/databases liên kết.
          </template>
          <template v-else>
            Tạo nhanh workspace mới hoặc mở từ thư mục có sẵn (tự động đọc <code>devtool.yml</code> nếu có).
          </template>
        </DialogDescription>
      </DialogHeader>

      <!-- Mode Switcher: Quick Create vs Existing Folder -->
      <div v-if="!isEditMode" class="grid grid-cols-2 gap-2 p-1 rounded-lg bg-[#060A14] border border-border">
        <button
          type="button"
          data-testid="project-mode-quick"
          :class="[
            'py-1.5 px-3 rounded-md text-xs font-medium flex items-center justify-center gap-1.5 transition-colors cursor-pointer',
            mode === 'quick'
              ? 'bg-primary text-primary-foreground font-semibold'
              : 'text-muted-foreground hover:text-foreground'
          ]"
          @click="mode = 'quick'; errorMsg = ''"
        >
          <Zap class="w-3.5 h-3.5" />
          <span>Tạo nhanh</span>
        </button>

        <button
          type="button"
          data-testid="project-mode-existing"
          :class="[
            'py-1.5 px-3 rounded-md text-xs font-medium flex items-center justify-center gap-1.5 transition-colors cursor-pointer',
            mode === 'existing'
              ? 'bg-primary text-primary-foreground font-semibold'
              : 'text-muted-foreground hover:text-foreground'
          ]"
          @click="mode = 'existing'; errorMsg = ''"
        >
          <FolderOpen class="w-3.5 h-3.5" />
          <span>Thư mục có sẵn</span>
        </button>
      </div>

      <form class="space-y-3.5 py-1" @submit.prevent="handleSubmit">
        <p
          v-if="!isEditMode && mode === 'quick' && path"
          data-testid="quick-project-path-preview"
          class="text-[11px] font-mono text-muted-foreground px-2.5 py-1.5 rounded-md border border-border/70 bg-[#060A14]/70 truncate"
        >
          Thư mục sẽ tạo: <span class="text-foreground">{{ path }}</span>
        </p>

        <!-- Existing Folder Picker & devtool.yml Inspector -->
        <div v-if="isEditMode || mode === 'existing'" class="rounded-lg border border-border bg-[#060A14]/70 p-3 space-y-2">
          <div class="flex items-center justify-between gap-2">
            <Label for="existing-dir-path" class="text-xs font-mono text-foreground">
              Thư mục dự án
            </Label>
            <Badge
              v-if="configDetected"
              data-testid="devtool-yml-badge"
              variant="outline"
              class="font-mono text-[10px] border-emerald-500/40 bg-emerald-500/10 text-emerald-400 flex items-center gap-1"
            >
              <FileCode2 class="w-3 h-3" />
              devtool.yml detected
            </Badge>
          </div>

          <div class="flex items-center gap-2">
            <Input
              id="existing-dir-path"
              :model-value="path"
              data-testid="existing-project-path-input"
              placeholder="/path/to/my-project"
              class="flex-1 h-8 text-xs font-mono bg-[#060A14] border-border"
              @update:model-value="handlePathBlurOrInput(String($event))"
            />
            <Button
              type="button"
              size="sm"
              variant="outline"
              data-testid="pick-project-dir-btn"
              class="h-8 px-2.5 text-xs font-mono border-primary/40 text-primary hover:bg-primary/10 cursor-pointer shrink-0"
              @click="handlePickDirectory"
            >
              <FolderOpen class="w-3.5 h-3.5 mr-1" />
              Chọn thư mục
            </Button>
            <Button
              type="button"
              size="sm"
              variant="outline"
              data-testid="inspect-project-dir-btn"
              :disabled="inspectingDir || !path.trim()"
              class="h-8 px-2.5 text-xs font-mono border-border cursor-pointer shrink-0"
              @click="inspectDirectory(path)"
            >
              <Loader2 v-if="inspectingDir" class="w-3.5 h-3.5 animate-spin" />
              <span v-else>Quét</span>
            </Button>
          </div>

          <div
            v-if="frameworks.length > 0"
            data-testid="detected-frameworks-preview"
            class="flex flex-wrap items-center gap-1.5 pt-1"
          >
            <span class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
              Frameworks:
            </span>
            <Badge
              v-for="fw in frameworks"
              :key="fw"
              variant="outline"
              class="font-mono text-[10px] border-emerald-500/40 bg-emerald-500/10 text-emerald-300"
            >
              {{ fw }}
            </Badge>
          </div>
        </div>

        <!-- Project Identity -->
        <div class="grid grid-cols-3 gap-3">
          <div class="col-span-2 space-y-1.5">
            <Label for="proj-name" class="text-xs">Tên dự án</Label>
            <Input
              id="proj-name"
              v-model="name"
              data-testid="new-project-name-input"
              placeholder="billing-core"
              class="h-8 text-xs font-mono bg-[#060A14] border-border"
              @input="nameManuallyEdited = true"
            />
          </div>
          <div class="space-y-1.5">
            <Label
              for="proj-code"
              class="text-xs"
              title="Mã viết tắt 2–3 ký tự hiển thị trên badge ở thanh Sidebar và tìm kiếm nhanh (tự tạo từ tên dự án, có thể chỉnh sửa)"
            >
              Rail Code
            </Label>
            <Input
              id="proj-code"
              v-model="code"
              data-testid="new-project-code-input"
              placeholder="BC"
              maxlength="3"
              class="h-8 text-xs font-mono uppercase bg-[#060A14] border-border"
              @input="codeManuallyEdited = true"
            />
          </div>
        </div>

        <!-- Virtual Domain & HTTPS toggle (Default HTTP) -->
        <div class="grid grid-cols-12 gap-3 items-end">
          <div class="col-span-8 space-y-1.5">
            <Label for="proj-domain" class="text-xs flex items-center gap-1.5">
              <Globe class="w-3 h-3 text-primary" />
              Domain ảo (Virtual Host)
            </Label>
            <div class="flex items-center rounded-md border border-border bg-[#060A14] overflow-hidden focus-within:border-primary/50">
              <span class="px-2 py-1.5 text-[11px] font-mono bg-[#0B1120] border-r border-border text-muted-foreground shrink-0">
                {{ useHttps ? "https://" : "http://" }}
              </span>
              <input
                id="proj-domain"
                v-model="domainHost"
                data-testid="new-project-domain-input"
                type="text"
                placeholder="billing.test"
                class="flex-1 h-8 px-2.5 bg-transparent text-xs font-mono text-foreground outline-none"
                @input="domainManuallyEdited = true"
              />
            </div>
          </div>

          <div class="col-span-4 space-y-1.5">
            <label class="h-8 px-2.5 rounded-md border border-border bg-[#060A14] flex items-center justify-between text-xs font-mono cursor-pointer">
              <span :class="useHttps ? 'text-emerald-400' : 'text-muted-foreground'">HTTPS</span>
              <Switch v-model="useHttps" data-testid="new-project-https-switch" />
            </label>
          </div>
        </div>

        <!-- Linked Database Connections -->
        <div v-if="props.databases.length > 0" data-testid="project-link-databases" class="space-y-1.5">
          <Label class="text-xs flex items-center gap-1.5">
            <Database class="w-3 h-3 text-primary" />
            Liên kết Database Connections
          </Label>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="db in props.databases"
              :key="db.id"
              type="button"
              :data-testid="`project-link-db-${db.id}`"
              :class="[
                'px-2.5 py-1 rounded-md border text-[11px] font-mono flex items-center gap-1.5 transition-colors cursor-pointer',
                linkedDatabaseIds.includes(db.id)
                  ? 'bg-primary/15 border-primary text-primary font-semibold'
                  : 'bg-[#060A14] border-border text-muted-foreground hover:text-foreground'
              ]"
              @click="toggleLinkedDatabase(db.id)"
            >
              <span class="uppercase text-[9px] font-bold opacity-80">{{ db.driver }}</span>
              <span>{{ db.name }}</span>
            </button>
          </div>
        </div>

        <!-- Linked Services -->
        <div v-if="props.globalServices.length > 0" data-testid="project-link-services" class="space-y-1.5">
          <Label class="text-xs flex items-center gap-1.5">
            <Layers class="w-3 h-3 text-primary" />
            Liên kết Services sử dụng
          </Label>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="svc in props.globalServices"
              :key="svc.id"
              type="button"
              :data-testid="`project-link-svc-${svc.id}`"
              :class="[
                'px-2.5 py-1 rounded-md border text-[11px] font-mono flex items-center gap-1.5 transition-colors cursor-pointer',
                linkedServiceIds.includes(svc.id)
                  ? 'bg-emerald-500/15 border-emerald-500/50 text-emerald-300 font-semibold'
                  : 'bg-[#060A14] border-border text-muted-foreground hover:text-foreground'
              ]"
              @click="toggleLinkedService(svc.id)"
            >
              <span>{{ svc.name }}</span>
              <span class="text-[10px] opacity-70">{{ svc.endpoint }}</span>
            </button>
          </div>
        </div>

        <p v-if="errorMsg" class="text-xs text-destructive font-mono">{{ errorMsg }}</p>

        <DialogFooter class="pt-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            class="cursor-pointer"
            @click="emit('update:open', false)"
          >
            Cancel
          </Button>
          <Button
            type="submit"
            size="sm"
            data-testid="create-project-submit-btn"
            :disabled="creatingDir"
            class="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
          >
            <Loader2 v-if="creatingDir" class="w-3.5 h-3.5 mr-1 animate-spin" />
            <span>{{ isEditMode ? "Lưu thay đổi" : (creatingDir ? "Creating..." : "Create Workspace") }}</span>
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
