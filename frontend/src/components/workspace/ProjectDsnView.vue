<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import { Copy, Check, Database, Eye, EyeOff, Plus, Trash2, ArrowUpRight, Lock } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { PasswordInput } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";
import { ListDSN, CreateDSN, DeleteDSN } from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type { DSNRecord } from "../../../bindings/devtool/internal/domain/models";

const { activeProject, databaseConnections, openDatabaseConnection } = useWorkspaceStore();

const revealedIds = ref<Record<string, boolean>>({});
const copiedId = ref<string | null>(null);

const vaultRecords = ref<DSNRecord[]>([]);
const loadingVault = ref(false);
const showAddForm = ref(false);
const savingDsn = ref(false);
const dsnForm = ref({
  name: "",
  serviceType: "postgres",
  rawDsn: "",
  environment: "local",
  notes: "",
});

const linkedDatabases = computed(() => {
  const proj = activeProject.value;
  if (!proj) return [];
  return (proj.linkedDatabaseIds ?? [])
    .map((id) => databaseConnections.value.find((db) => db.id === id))
    .filter((db): db is NonNullable<typeof db> => Boolean(db));
});

function buildDbDsn(db: (typeof databaseConnections.value)[number]): string {
  if (db.driver === "sqlite") {
    return `sqlite://${db.file_path || ""}`;
  }
  const auth = db.password ? `${db.username}:${db.password}@` : (db.username ? `${db.username}@` : "");
  const query = db.ssl_mode ? `?sslmode=${encodeURIComponent(db.ssl_mode)}` : "";
  return `${db.driver}://${auth}${db.host}:${db.port}/${db.database}${query}`;
}

function maskDsn(raw: string): string {
  return raw.replace(/:\/\/([^:]+):([^@]+)@/, "://$1:••••••••@");
}

function toggleReveal(id: string) {
  revealedIds.value = { ...revealedIds.value, [id]: !revealedIds.value[id] };
}

async function copyDsn(id: string, name: string, raw: string) {
  try {
    await navigator.clipboard.writeText(raw);
    copiedId.value = id;
    toast.success(`Copied DSN: ${name}`);
    setTimeout(() => {
      if (copiedId.value === id) copiedId.value = null;
    }, 2000);
  } catch {
    toast.error("Failed to copy DSN");
  }
}

async function loadVault() {
  loadingVault.value = true;
  try {
    const res = await ListDSN();
    vaultRecords.value = Array.isArray(res) ? res : [];
  } catch {
    vaultRecords.value = [];
  } finally {
    loadingVault.value = false;
  }
}

async function handleCreateDsn() {
  const name = dsnForm.value.name.trim();
  const rawDsn = dsnForm.value.rawDsn.trim();
  if (!name || !rawDsn) {
    toast.error("Name and DSN string are required");
    return;
  }
  savingDsn.value = true;
  try {
    const now = new Date().toISOString();
    const created = await CreateDSN({
      id: "",
      name,
      service_type: dsnForm.value.serviceType,
      raw_dsn: rawDsn,
      environment: dsnForm.value.environment,
      notes: dsnForm.value.notes.trim(),
      created_at: now,
      updated_at: now,
    });
    if (created) {
      vaultRecords.value = [created, ...vaultRecords.value];
    } else {
      await loadVault();
    }
    dsnForm.value = { name: "", serviceType: "postgres", rawDsn: "", environment: "local", notes: "" };
    showAddForm.value = false;
    toast.success(`Saved DSN "${name}"`);
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to save DSN record");
  } finally {
    savingDsn.value = false;
  }
}

async function handleDeleteDsn(id: string, name: string) {
  try {
    await DeleteDSN(id);
    vaultRecords.value = vaultRecords.value.filter((r) => r.id !== id);
    toast.success(`Deleted DSN "${name}"`);
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Failed to delete DSN record");
  }
}

onMounted(() => {
  void loadVault();
});
</script>

<template>
  <div data-testid="project-dsn-view" class="max-w-6xl mx-auto w-full space-y-4">
    <!-- Linked Project Database Connections -->
    <Card v-if="activeProject" class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70">
        <CardTitle class="text-base flex items-center gap-2">
          <Database class="w-4 h-4 text-primary" />
          Linked Database DSNs — {{ activeProject.name }}
        </CardTitle>
        <CardDescription class="text-xs font-mono">
          Live connection strings generated from databases linked to {{ activeProject.name }}
        </CardDescription>
      </CardHeader>

      <CardContent class="p-5 space-y-3">
        <div
          v-if="linkedDatabases.length === 0"
          class="p-5 rounded-xl bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
        >
          No database connections linked to {{ activeProject.name }} yet. Link one from the Workspace Overview or Databases sidebar.
        </div>

        <div
          v-for="db in linkedDatabases"
          :key="db.id"
          class="p-4 rounded-xl bg-[#060A14]/75 border border-border hover:border-primary/30 transition-colors flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <div class="space-y-1 min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-foreground">{{ db.name }}</span>
              <Badge variant="outline" class="font-mono text-[10px] border-primary/40 text-primary uppercase">
                {{ db.driver }}
              </Badge>
              <Badge v-if="db.ssh_enabled" variant="outline" class="font-mono text-[10px] border-amber-500/40 text-amber-300 flex items-center gap-1">
                <Lock class="w-2.5 h-2.5" />
                SSH {{ db.ssh_host }}:{{ db.ssh_port }}
              </Badge>
            </div>
            <div class="font-mono text-xs text-slate-300 truncate select-text">
              {{ revealedIds[`linked-${db.id}`] ? buildDbDsn(db) : maskDsn(buildDbDsn(db)) }}
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="h-8 px-2.5 text-xs font-mono border-border cursor-pointer"
              @click="toggleReveal(`linked-${db.id}`)"
            >
              <EyeOff v-if="revealedIds[`linked-${db.id}`]" class="w-3.5 h-3.5 mr-1" />
              <Eye v-else class="w-3.5 h-3.5 mr-1" />
              {{ revealedIds[`linked-${db.id}`] ? "Hide" : "Reveal" }}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="h-8 px-2.5 text-xs font-mono border-border cursor-pointer"
              @click="copyDsn(`linked-${db.id}`, db.name, buildDbDsn(db))"
            >
              <Check v-if="copiedId === `linked-${db.id}`" class="w-3.5 h-3.5 mr-1 text-emerald-400" />
              <Copy v-else class="w-3.5 h-3.5 mr-1" />
              {{ copiedId === `linked-${db.id}` ? "Copied" : "Copy" }}
            </Button>
            <Button
              type="button"
              size="sm"
              class="h-8 px-3 text-xs font-mono bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
              @click="openDatabaseConnection(db.id)"
            >
              Studio
              <ArrowUpRight class="w-3.5 h-3.5 ml-1" />
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- SQLite DSN Vault -->
    <Card class="bg-card border-border overflow-hidden py-0 gap-0">
      <CardHeader class="px-5 py-4 border-b border-border/80 bg-[#0B1120]/70 flex flex-row items-center justify-between gap-4">
        <div>
          <CardTitle class="text-base flex items-center gap-2">
            <Database class="w-4 h-4 text-primary" />
            Workstation DSN Vault (SQLite)
          </CardTitle>
          <CardDescription class="text-xs font-mono">
            Stored locally in ~/.devtool/devtool.db — zero cloud transmission
          </CardDescription>
        </div>

        <Button
          type="button"
          size="sm"
          variant="outline"
          class="h-8 px-3 text-xs font-mono border-primary/40 text-primary hover:bg-primary/15 cursor-pointer"
          @click="showAddForm = !showAddForm"
        >
          <Plus class="w-3.5 h-3.5 mr-1" />
          {{ showAddForm ? "Cancel" : "Add DSN" }}
        </Button>
      </CardHeader>

      <CardContent class="p-5 space-y-3">
        <!-- Add DSN Form -->
        <form
          v-if="showAddForm"
          class="p-4 rounded-xl bg-[#060A14] border border-primary/30 space-y-3"
          @submit.prevent="handleCreateDsn"
        >
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Name</label>
              <input
                v-model="dsnForm.name"
                type="text"
                placeholder="Staging Postgres"
                class="w-full h-8 px-2.5 rounded-md bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Service Type</label>
              <Select v-model="dsnForm.serviceType">
                <SelectTrigger class="w-full h-8 font-mono text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="postgres">postgres</SelectItem>
                  <SelectItem value="mysql">mysql</SelectItem>
                  <SelectItem value="redis">redis</SelectItem>
                  <SelectItem value="s3">s3</SelectItem>
                  <SelectItem value="http">http</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Environment</label>
              <Select v-model="dsnForm.environment">
                <SelectTrigger class="w-full h-8 font-mono text-xs">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="local">local</SelectItem>
                  <SelectItem value="staging">staging</SelectItem>
                  <SelectItem value="production">production</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <div class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">DSN String</label>
            <PasswordInput
              v-model="dsnForm.rawDsn"
              placeholder="postgres://user:pass@127.0.0.1:5432/dbname?sslmode=disable"
            />
          </div>

          <div class="flex items-center justify-between gap-2">
            <input
              v-model="dsnForm.notes"
              type="text"
              placeholder="Notes (optional)"
              class="flex-1 h-8 px-2.5 rounded-md bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
            />
            <Button
              type="submit"
              size="sm"
              :disabled="savingDsn"
              class="h-8 px-3 bg-primary text-primary-foreground hover:bg-primary/90 font-semibold text-xs cursor-pointer"
            >
              {{ savingDsn ? "Saving..." : "Save DSN" }}
            </Button>
          </div>
        </form>

        <div
          v-if="loadingVault"
          class="p-6 rounded-xl bg-[#060A14]/60 border border-border text-xs text-muted-foreground text-center font-mono"
        >
          Loading saved DSNs...
        </div>

        <div
          v-else-if="vaultRecords.length === 0"
          class="p-6 rounded-xl bg-[#060A14]/60 border border-dashed border-border text-xs text-muted-foreground text-center font-mono"
        >
          No DSN records saved in SQLite vault yet.
        </div>

        <div
          v-for="rec in vaultRecords"
          :key="rec.id"
          class="p-4 rounded-xl bg-[#060A14]/75 border border-border hover:border-primary/30 transition-colors flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <div class="space-y-1 min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-foreground">{{ rec.name }}</span>
              <Badge variant="outline" class="font-mono text-[10px] border-primary/40 text-primary">
                {{ rec.service_type }}
              </Badge>
              <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground">
                {{ rec.environment }}
              </Badge>
            </div>
            <div class="font-mono text-xs text-slate-300 truncate select-text">
              {{ revealedIds[rec.id] ? rec.raw_dsn : maskDsn(rec.raw_dsn) }}
            </div>
            <p v-if="rec.notes" class="text-[11px] text-muted-foreground">{{ rec.notes }}</p>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="h-8 px-2.5 text-xs font-mono border-border cursor-pointer"
              @click="toggleReveal(rec.id)"
            >
              <EyeOff v-if="revealedIds[rec.id]" class="w-3.5 h-3.5 mr-1" />
              <Eye v-else class="w-3.5 h-3.5 mr-1" />
              {{ revealedIds[rec.id] ? "Hide" : "Reveal" }}
            </Button>
            <Button
              type="button"
              size="sm"
              class="h-8 px-3 text-xs font-mono bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
              @click="copyDsn(rec.id, rec.name, rec.raw_dsn)"
            >
              <Check v-if="copiedId === rec.id" class="w-3.5 h-3.5 mr-1" />
              <Copy v-else class="w-3.5 h-3.5 mr-1" />
              {{ copiedId === rec.id ? "Copied" : "Copy DSN" }}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              class="h-8 w-8 p-0 text-muted-foreground hover:text-rose-300 cursor-pointer"
              title="Delete DSN"
              @click="handleDeleteDsn(rec.id, rec.name)"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
