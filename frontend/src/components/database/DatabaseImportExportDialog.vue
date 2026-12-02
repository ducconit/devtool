<script setup lang="ts">
import { ref, watch } from "vue";
import { Download, Upload, FileCode2, Loader2, CheckCircle2 } from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { ExportDatabase, ImportDatabase } from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  DatabaseExportResult,
  DatabaseImportResult,
  DatabaseTableSummary,
} from "../../../bindings/devtool/internal/domain/models";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const props = defineProps<{
  open: boolean;
  mode: "export" | "import";
  connectionId: string;
  database: string;
  schema: string;
  tables: DatabaseTableSummary[];
  activeTable: string;
}>();

const emit = defineEmits<{
  (e: "update:open", val: boolean): void;
  (e: "imported"): void;
}>();

const { backendDatabasesReady, recordAuditLog } = useWorkspaceStore();

// Export State
const exportFormat = ref<"sql" | "csv" | "json">("sql");
const selectedTables = ref<string[]>([]);
const includeSchema = ref(true);
const includeData = ref(true);
const exportOutputPath = ref("");
const exporting = ref(false);
const exportResult = ref<DatabaseExportResult | null>(null);

// Import State
const importFormat = ref<"sql" | "csv" | "json">("sql");
const importTable = ref("");
const importContent = ref("");
const importFilePath = ref("");
const useTransaction = ref(true);
const importing = ref(false);
const importResult = ref<DatabaseImportResult | null>(null);

watch(
  () => [props.open, props.mode, props.activeTable, props.tables] as const,
  ([isOpen]) => {
    if (!isOpen) return;
    exportResult.value = null;
    importResult.value = null;
    if (props.activeTable) {
      selectedTables.value = [props.activeTable];
      importTable.value = props.activeTable;
    } else {
      selectedTables.value = props.tables.slice(0, 5).map((t) => t.name);
      importTable.value = props.tables[0]?.name ?? "";
    }
  },
  { immediate: true },
);

function toggleExportTable(name: string) {
  if (selectedTables.value.includes(name)) {
    selectedTables.value = selectedTables.value.filter((t) => t !== name);
  } else {
    selectedTables.value = [...selectedTables.value, name];
  }
}

function downloadTextFile(filename: string, content: string, mime = "text/plain") {
  const blob = new Blob([content], { type: mime });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

async function handleRunExport() {
  exporting.value = true;
  exportResult.value = null;
  try {
    if (!backendDatabasesReady.value) {
      const dummy = `-- Preview Export (${props.database})\nSELECT 1;\n`;
      exportResult.value = {
        format: exportFormat.value,
        file_name: `${props.database || "export"}.${exportFormat.value}`,
        content: dummy,
        bytes_written: dummy.length,
        tables_count: selectedTables.value.length || 1,
        rows_count: 1,
        duration_ms: 2,
      };
      toast.success("Export generated (preview)");
      return;
    }

    const res = await ExportDatabase({
      connection_id: props.connectionId,
      database: props.database,
      schema: props.schema,
      tables: selectedTables.value,
      format: exportFormat.value,
      include_schema: includeSchema.value,
      include_data: includeData.value,
      output_path: exportOutputPath.value.trim() || undefined,
    });
    exportResult.value = res;
    toast.success(`Exported ${res.tables_count} table(s), ${res.rows_count} row(s)`);
    recordAuditLog({
      category: "database",
      severity: "success",
      action: "database.export",
      target: props.database || props.connectionId,
      summary: `Exported ${res.tables_count} table(s), ${res.rows_count} row(s)`,
      detail: res.file_name,
    });
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Database export failed");
  } finally {
    exporting.value = false;
  }
}

function handleFileInputChange(ev: Event) {
  const input = ev.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onload = () => {
    if (typeof reader.result === "string") {
      importContent.value = reader.result;
    }
  };
  reader.readAsText(file);
}

async function handleRunImport() {
  if (!importContent.value.trim() && !importFilePath.value.trim()) {
    toast.error("Paste content or specify a file to import");
    return;
  }
  importing.value = true;
  importResult.value = null;
  try {
    if (!backendDatabasesReady.value) {
      importResult.value = {
        statements_executed: 1,
        rows_affected: 1,
        duration_ms: 3,
        message: "Imported 1 statement (preview)",
      };
      toast.success("Import complete (preview)");
      emit("imported");
      return;
    }

    const res = await ImportDatabase({
      connection_id: props.connectionId,
      database: props.database,
      schema: props.schema,
      table: importTable.value,
      format: importFormat.value,
      content: importContent.value,
      file_path: importFilePath.value.trim() || undefined,
      use_transaction: useTransaction.value,
    });
    importResult.value = res;
    toast.success(res.message);
    recordAuditLog({
      category: "database",
      severity: "success",
      action: "database.import",
      target: props.database || props.connectionId,
      summary: res.message,
      detail: `${res.statements_executed} statement(s)`,
    });
    emit("imported");
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Database import failed");
  } finally {
    importing.value = false;
  }
}
</script>

<template>
  <Dialog :open="props.open" @update:open="emit('update:open', $event)">
    <DialogContent
      data-testid="db-import-export-dialog"
      class="sm:max-w-2xl max-h-[90vh] overflow-y-auto bg-card border-border text-foreground"
    >
      <DialogHeader>
        <DialogTitle class="text-base font-bold flex items-center gap-2">
          <Download v-if="props.mode === 'export'" class="w-4 h-4 text-primary" />
          <Upload v-else class="w-4 h-4 text-primary" />
          {{ props.mode === "export" ? `Export Database (${props.database})` : `Import Data (${props.database})` }}
        </DialogTitle>
        <DialogDescription class="text-xs font-mono">
          {{ props.mode === "export"
            ? "Dump schema DDL and table rows to SQL, CSV, or JSON."
            : "Execute SQL dumps or load CSV/JSON rows inside an optional transaction." }}
        </DialogDescription>
      </DialogHeader>

      <!-- EXPORT PANEL -->
      <div v-if="props.mode === 'export'" class="space-y-3">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Format</label>
            <Select
              :model-value="exportFormat"
              @update:model-value="(val) => { exportFormat = String(val ?? 'sql') as 'sql' | 'csv' | 'json'; }"
            >
              <SelectTrigger
                data-testid="db-export-format-select"
                class="w-full h-8 font-mono text-xs"
              >
                <SelectValue placeholder="Select format" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="sql">SQL Dump (.sql)</SelectItem>
                <SelectItem value="csv">CSV (.csv — first selected table)</SelectItem>
                <SelectItem value="json">JSON (.json)</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Optional Local Output Path</label>
            <input
              v-model="exportOutputPath"
              type="text"
              placeholder="~/Downloads/backup.sql"
              class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground"
            />
          </div>
        </div>

        <div v-if="exportFormat === 'sql'" class="flex items-center gap-4">
          <label class="inline-flex items-center gap-2 text-xs font-mono cursor-pointer">
            <Switch v-model="includeSchema" />
            <span>Include DDL (CREATE TABLE)</span>
          </label>
          <label class="inline-flex items-center gap-2 text-xs font-mono cursor-pointer">
            <Switch v-model="includeData" />
            <span>Include INSERT Data</span>
          </label>
        </div>

        <div class="space-y-1">
          <div class="flex items-center justify-between text-[11px] font-mono text-muted-foreground">
            <span>Tables ({{ selectedTables.length }}/{{ props.tables.length }} selected)</span>
            <div class="flex items-center gap-2">
              <button type="button" class="text-primary hover:underline cursor-pointer" @click="selectedTables = props.tables.map((t) => t.name)">All</button>
              <button type="button" class="hover:underline cursor-pointer" @click="selectedTables = []">None</button>
            </div>
          </div>
          <div class="max-h-36 overflow-y-auto rounded-md border border-border bg-[#060A14] p-2 grid grid-cols-2 sm:grid-cols-3 gap-1.5">
            <label
              v-for="t in props.tables"
              :key="`${t.schema}.${t.name}`"
              class="flex items-center gap-1.5 text-xs font-mono cursor-pointer truncate"
            >
              <input
                type="checkbox"
                :checked="selectedTables.includes(t.name)"
                class="accent-sky-400"
                @change="toggleExportTable(t.name)"
              />
              <span class="truncate">{{ t.name }}</span>
            </label>
          </div>
        </div>

        <div
          v-if="exportResult"
          data-testid="db-export-result"
          class="rounded-md border border-emerald-500/40 bg-emerald-500/10 p-3 space-y-2 text-xs font-mono"
        >
          <div class="flex items-center justify-between gap-2 text-emerald-300">
            <span class="flex items-center gap-1.5 font-bold">
              <CheckCircle2 class="w-4 h-4 text-emerald-400" />
              {{ exportResult.file_name }} • {{ exportResult.rows_count }} rows • {{ exportResult.bytes_written }} bytes
            </span>
            <Button
              v-if="exportResult.content"
              type="button"
              size="sm"
              variant="outline"
              class="h-7 px-2 text-[11px] border-emerald-500/40 text-emerald-300 cursor-pointer"
              @click="downloadTextFile(exportResult.file_name, exportResult.content)"
            >
              Download File
            </Button>
          </div>
          <pre
            v-if="exportResult.content"
            class="max-h-40 overflow-y-auto rounded bg-[#060A14] border border-border/70 p-2 text-[11px] text-slate-300 whitespace-pre-wrap select-text"
          >{{ exportResult.content }}</pre>
        </div>

        <DialogFooter class="pt-2">
          <Button type="button" variant="outline" class="border-border font-mono text-xs cursor-pointer" @click="emit('update:open', false)">
            Close
          </Button>
          <Button
            type="button"
            data-testid="db-run-export-btn"
            :disabled="exporting"
            class="bg-primary text-primary-foreground hover:bg-primary/90 text-xs font-semibold cursor-pointer"
            @click="handleRunExport"
          >
            <Loader2 v-if="exporting" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
            <Download v-else class="w-3.5 h-3.5 mr-1.5" />
            {{ exporting ? "Exporting..." : "Run Export" }}
          </Button>
        </DialogFooter>
      </div>

      <!-- IMPORT PANEL -->
      <div v-else class="space-y-3">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Format</label>
            <Select
              :model-value="importFormat"
              @update:model-value="(val) => { importFormat = String(val ?? 'sql') as 'sql' | 'csv' | 'json'; }"
            >
              <SelectTrigger
                data-testid="db-import-format-select"
                class="w-full h-8 font-mono text-xs"
              >
                <SelectValue placeholder="Select format" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="sql">SQL Script (.sql)</SelectItem>
                <SelectItem value="csv">CSV Rows (.csv)</SelectItem>
                <SelectItem value="json">JSON Array (.json)</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div v-if="importFormat !== 'sql'" class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Target Table</label>
            <Select
              :model-value="importTable"
              @update:model-value="(val) => { importTable = String(val ?? ''); }"
            >
              <SelectTrigger class="w-full h-8 font-mono text-xs">
                <SelectValue placeholder="Select table" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="t in props.tables.filter((tbl) => Boolean(tbl.name))"
                  :key="t.name"
                  :value="t.name"
                >
                  {{ t.name }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div v-else class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Or Choose File</label>
            <input
              type="file"
              accept=".sql,.csv,.json,.txt"
              class="w-full h-8 text-xs font-mono text-muted-foreground file:mr-2 file:px-2 file:py-1 file:rounded file:border file:border-border file:bg-[#060A14] file:text-foreground file:cursor-pointer"
              @change="handleFileInputChange"
            />
          </div>
        </div>

        <div class="space-y-1">
          <label class="text-[11px] font-mono text-muted-foreground block">SQL / CSV / JSON Content</label>
          <textarea
            v-model="importContent"
            data-testid="db-import-content-textarea"
            rows="6"
            placeholder="INSERT INTO users (email) VALUES ('test@example.com');"
            class="w-full p-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
          ></textarea>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
          <div class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Or Local File Path (up to 50MB)</label>
            <input
              v-model="importFilePath"
              type="text"
              placeholder="~/Downloads/dump.sql"
              class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground"
            />
          </div>

          <label class="flex items-center justify-between rounded-md bg-[#060A14] border border-border px-3 py-2 text-xs font-mono cursor-pointer mt-4 sm:mt-0">
            <span>Wrap in Transaction</span>
            <Switch v-model="useTransaction" />
          </label>
        </div>

        <div
          v-if="importResult"
          data-testid="db-import-result"
          class="rounded-md border border-emerald-500/40 bg-emerald-500/10 p-3 text-xs font-mono text-emerald-300 flex items-center gap-2"
        >
          <FileCode2 class="w-4 h-4 text-emerald-400 shrink-0" />
          <span>{{ importResult.message }}</span>
        </div>

        <DialogFooter class="pt-2">
          <Button type="button" variant="outline" class="border-border font-mono text-xs cursor-pointer" @click="emit('update:open', false)">
            Close
          </Button>
          <Button
            type="button"
            data-testid="db-run-import-btn"
            :disabled="importing"
            class="bg-primary text-primary-foreground hover:bg-primary/90 text-xs font-semibold cursor-pointer"
            @click="handleRunImport"
          >
            <Loader2 v-if="importing" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
            <Upload v-else class="w-3.5 h-3.5 mr-1.5" />
            {{ importing ? "Importing..." : "Run Import" }}
          </Button>
        </DialogFooter>
      </div>
    </DialogContent>
  </Dialog>
</template>
