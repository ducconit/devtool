<script setup lang="ts">
import { ref, computed, watch } from "vue";
import {
  Database,
  Table2,
  Eye,
  Lock,
  ShieldAlert,
  RefreshCw,
  Play,
  Download,
  Upload,
  Settings,
  Plus,
  Trash2,
  Copy,
  Check,
  ChevronLeft,
  ChevronRight,
  ArrowUpDown,
  Search,
  PlugZap,
  TerminalSquare,
  Columns3,
  Rows3,
  Loader2,
  XCircle,
  Terminal,
  X,
  ShieldCheck,
  AlertTriangle,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  DB_CONNECT_TIMEOUT_MS,
  extractErrorMessage,
  withTimeout,
} from "@/components/database/dbError";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import DatabaseImportExportDialog from "@/components/database/DatabaseImportExportDialog.vue";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";
import {
  ListDatabases,
  ListTables,
  GetTableSchema,
  FetchTableRecords,
  ExecuteQuery,
  InsertTableRow,
  DeleteTableRow,
  TestDatabaseConnection,
  TestDatabaseSSHTunnel,
  TrustSSHHostKey,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  DatabaseConnection,
  DatabaseTableSummary,
  DatabaseTableSchema,
  DatabaseQueryResult,
  SSHHostKeyPrompt,
} from "../../../bindings/devtool/internal/domain/models";

const emit = defineEmits<{
  (e: "edit-connection", conn: DatabaseConnection): void;
}>();

const { databaseConnections, activeDatabaseId, backendDatabasesReady } = useWorkspaceStore();

const activeConn = computed<DatabaseConnection | null>(
  () => databaseConnections.value.find((c) => c.id === activeDatabaseId.value) ?? databaseConnections.value[0] ?? null,
);

const studioTab = ref<"data" | "schema" | "console">("data");
const databases = ref<string[]>([]);
const selectedDatabase = ref("");
const tables = ref<DatabaseTableSummary[]>([]);
const tableFilter = ref("");
const selectedTable = ref("");
const selectedSchemaName = ref("");
const loadingTables = ref(false);
const connectionStatus = ref<"idle" | "connecting" | "connected" | "error">("idle");
const connectionError = ref("");
const connectionLogs = ref<string[]>([]);
const showConnectionLogs = ref(false);
const testingQuick = ref(false);
const testingSSH = ref(false);
const hostKeyPrompt = ref<SSHHostKeyPrompt | null>(null);
const trustingHostKey = ref(false);

// Table Schema
const tableSchema = ref<DatabaseTableSchema | null>(null);
const loadingSchema = ref(false);
const copiedDDL = ref(false);

// Records Browser
const recordsResult = ref<DatabaseQueryResult | null>(null);
const loadingRecords = ref(false);
const page = ref(1);
const pageSize = ref(50);
const orderBy = ref("");
const orderDir = ref<"ASC" | "DESC">("ASC");
const filterColumn = ref("");
const filterValue = ref("");

// Add Row Dialog
const addRowOpen = ref(false);
const newRowDraft = ref<Record<string, string>>({});
const insertingRow = ref(false);

// Query Console
const sqlText = ref("SELECT 1 AS status;");
const runningQuery = ref(false);
const queryResult = ref<DatabaseQueryResult | null>(null);
const queryError = ref("");
const queryHistory = ref<string[]>([]);

// Import/Export Dialog
const ioDialogOpen = ref(false);
const ioDialogMode = ref<"export" | "import">("export");

const filteredTables = computed(() => {
  const q = tableFilter.value.trim().toLowerCase();
  if (!q) return tables.value;
  return tables.value.filter(
    (t) => t.name.toLowerCase().includes(q) || t.schema.toLowerCase().includes(q),
  );
});

const primaryKeyColumns = computed(() =>
  (tableSchema.value?.columns ?? []).filter((c) => c.is_primary_key).map((c) => c.name),
);

const totalPages = computed(() => {
  const total = recordsResult.value?.total_rows ?? 0;
  return Math.max(1, Math.ceil(total / pageSize.value));
});

async function loadDatabasesAndTables() {
  const conn = activeConn.value;
  if (!conn) return;

  if (!backendDatabasesReady.value) {
    connectionStatus.value = "connected";
    connectionError.value = "";
    const dbName = conn.driver === "sqlite" ? "main" : (conn.database || "devtool");
    databases.value = [dbName];
    selectedDatabase.value = dbName;
    tables.value = [
      { schema: conn.driver === "postgres" ? "public" : dbName, name: "users", type: "TABLE", row_estimate: 2 },
      { schema: conn.driver === "postgres" ? "public" : dbName, name: "orders", type: "TABLE", row_estimate: 14 },
    ];
    if (!selectedTable.value) {
      await selectTable(tables.value[0]);
    }
    return;
  }

  loadingTables.value = true;
  connectionStatus.value = "connecting";
  connectionError.value = "";
  try {
    const dbList = await withTimeout(
      ListDatabases(conn.id),
      DB_CONNECT_TIMEOUT_MS,
      "Database connection timed out after 30s",
    );
    if (Array.isArray(dbList) && dbList.length > 0) {
      databases.value = dbList;
      if (!selectedDatabase.value || !dbList.includes(selectedDatabase.value)) {
        selectedDatabase.value = dbList.includes(conn.database) ? conn.database : dbList[0];
      }
    } else {
      selectedDatabase.value = conn.database || (conn.driver === "sqlite" ? "main" : "postgres");
      databases.value = selectedDatabase.value ? [selectedDatabase.value] : [];
    }
    await loadTablesForDatabase(selectedDatabase.value);
  } catch (err) {
    const msg = extractErrorMessage(err, "Failed to connect to database");
    connectionStatus.value = "error";
    connectionError.value = msg;
    connectionLogs.value = [
      ...connectionLogs.value,
      `[${new Date().toLocaleTimeString()}] [error] ${msg}`,
    ].slice(-50);
    toast.error(msg);
  } finally {
    loadingTables.value = false;
  }
}

async function loadTablesForDatabase(dbName: string) {
  const conn = activeConn.value;
  if (!conn) return;
  loadingTables.value = true;
  try {
    const list = await withTimeout(
      ListTables(conn.id, dbName),
      DB_CONNECT_TIMEOUT_MS,
      "Listing database tables timed out after 30s",
    );
    tables.value = Array.isArray(list) ? list : [];
    connectionStatus.value = "connected";
    connectionError.value = "";
    if (tables.value.length > 0) {
      const stillExists = tables.value.find((t) => t.name === selectedTable.value);
      await selectTable(stillExists ?? tables.value[0]);
    } else {
      selectedTable.value = "";
      selectedSchemaName.value = "";
      tableSchema.value = null;
      recordsResult.value = null;
    }
  } catch (err) {
    const msg = extractErrorMessage(err, "Failed to list tables");
    connectionStatus.value = "error";
    connectionError.value = msg;
    connectionLogs.value = [
      ...connectionLogs.value,
      `[${new Date().toLocaleTimeString()}] [error] ${msg}`,
    ].slice(-50);
    toast.error(msg);
  } finally {
    loadingTables.value = false;
  }
}

async function handleDatabaseSwitch(dbName: string) {
  selectedDatabase.value = dbName;
  selectedTable.value = "";
  orderBy.value = "";
  filterColumn.value = "";
  filterValue.value = "";
  page.value = 1;
  await loadTablesForDatabase(dbName);
}

async function selectTable(tbl: DatabaseTableSummary) {
  selectedTable.value = tbl.name;
  selectedSchemaName.value = tbl.schema;
  page.value = 1;
  orderBy.value = "";
  filterColumn.value = "";
  filterValue.value = "";
  await Promise.all([loadSchema(), loadRecords()]);
}

async function loadSchema() {
  const conn = activeConn.value;
  if (!conn || !selectedTable.value) return;

  if (!backendDatabasesReady.value) {
    tableSchema.value = {
      database: selectedDatabase.value,
      schema: selectedSchemaName.value,
      table: selectedTable.value,
      columns: [
        { name: "id", data_type: "bigint", nullable: false, default_value: "", is_primary_key: true, extra: "auto_increment" },
        { name: "email", data_type: "text", nullable: false, default_value: "", is_primary_key: false },
      ],
      indexes: [{ name: `${selectedTable.value}_pkey`, columns: ["id"], unique: true, primary: true }],
      ddl: `CREATE TABLE "${selectedTable.value}" (\n  "id" bigint NOT NULL,\n  "email" text NOT NULL,\n  PRIMARY KEY ("id")\n);`,
    };
    return;
  }

  loadingSchema.value = true;
  try {
    tableSchema.value = await GetTableSchema(
      conn.id,
      selectedDatabase.value,
      selectedSchemaName.value,
      selectedTable.value,
    );
  } catch (err) {
    toast.error(extractErrorMessage(err, "Failed to inspect table schema"));
  } finally {
    loadingSchema.value = false;
  }
}

async function loadRecords() {
  const conn = activeConn.value;
  if (!conn || !selectedTable.value) return;

  if (!backendDatabasesReady.value) {
    recordsResult.value = {
      columns: ["id", "email"],
      rows: [
        [1, "alice@devtool.local"],
        [2, "bob@devtool.local"],
      ],
      total_rows: 2,
      rows_affected: 0,
      duration_ms: 3,
      truncated: false,
      is_result_set: true,
      message: "2 rows of 2",
    };
    return;
  }

  loadingRecords.value = true;
  try {
    recordsResult.value = await FetchTableRecords({
      connection_id: conn.id,
      database: selectedDatabase.value,
      schema: selectedSchemaName.value,
      table: selectedTable.value,
      page: page.value,
      page_size: pageSize.value,
      order_by: orderBy.value || undefined,
      order_dir: orderDir.value,
      filter_column: filterColumn.value || undefined,
      filter_value: filterValue.value || undefined,
    });
  } catch (err) {
    toast.error(extractErrorMessage(err, "Failed to fetch table records"));
  } finally {
    loadingRecords.value = false;
  }
}

function toggleSort(col: string) {
  if (orderBy.value === col) {
    orderDir.value = orderDir.value === "ASC" ? "DESC" : "ASC";
  } else {
    orderBy.value = col;
    orderDir.value = "ASC";
  }
  page.value = 1;
  void loadRecords();
}

function changePage(nextPage: number) {
  if (nextPage < 1 || nextPage > totalPages.value) return;
  page.value = nextPage;
  void loadRecords();
}

function openAddRowDialog() {
  const cols = tableSchema.value?.columns ?? [];
  const draft: Record<string, string> = {};
  for (const col of cols) {
    draft[col.name] = "";
  }
  newRowDraft.value = draft;
  addRowOpen.value = true;
}

async function handleInsertRow() {
  const conn = activeConn.value;
  if (!conn || !selectedTable.value) return;
  const values: Record<string, unknown> = {};
  for (const [k, v] of Object.entries(newRowDraft.value)) {
    if (v !== "") {
      values[k] = v;
    }
  }
  if (Object.keys(values).length === 0) {
    toast.error("Fill in at least one non-empty column value");
    return;
  }

  insertingRow.value = true;
  try {
    if (backendDatabasesReady.value) {
      await InsertTableRow({
        connection_id: conn.id,
        database: selectedDatabase.value,
        schema: selectedSchemaName.value,
        table: selectedTable.value,
        values,
        primary_key: {},
      });
    }
    addRowOpen.value = false;
    toast.success("Row inserted");
    await loadRecords();
  } catch (err) {
    toast.error(extractErrorMessage(err, "Failed to insert row"));
  } finally {
    insertingRow.value = false;
  }
}

async function handleDeleteRow(row: unknown[]) {
  const conn = activeConn.value;
  const cols = recordsResult.value?.columns ?? [];
  const pkCols = primaryKeyColumns.value;
  if (!conn || !selectedTable.value || pkCols.length === 0) return;

  const pkMap: Record<string, unknown> = {};
  for (const pk of pkCols) {
    const idx = cols.indexOf(pk);
    if (idx !== -1) {
      pkMap[pk] = row[idx];
    }
  }
  if (Object.keys(pkMap).length === 0) return;

  try {
    if (backendDatabasesReady.value) {
      await DeleteTableRow({
        connection_id: conn.id,
        database: selectedDatabase.value,
        schema: selectedSchemaName.value,
        table: selectedTable.value,
        values: {},
        primary_key: pkMap,
      });
    }
    toast.success("Row deleted");
    await loadRecords();
  } catch (err) {
    toast.error(extractErrorMessage(err, "Failed to delete row"));
  }
}

async function handleRunQuery() {
  const conn = activeConn.value;
  const q = sqlText.value.trim();
  if (!conn || !q) return;

  runningQuery.value = true;
  queryError.value = "";
  try {
    if (!queryHistory.value.includes(q)) {
      queryHistory.value = [q, ...queryHistory.value].slice(0, 10);
    }
    if (!backendDatabasesReady.value) {
      queryResult.value = {
        columns: ["id", "email"],
        rows: [[1, "alice@devtool.local"]],
        total_rows: 1,
        rows_affected: 0,
        duration_ms: 2,
        truncated: false,
        is_result_set: true,
        message: "1 row(s) returned in 2ms (preview)",
      };
      return;
    }

    queryResult.value = await ExecuteQuery({
      connection_id: conn.id,
      database: selectedDatabase.value,
      sql: q,
      limit: 1000,
    });
    if (!queryResult.value.is_result_set) {
      void loadTablesForDatabase(selectedDatabase.value);
    }
  } catch (err) {
    queryError.value = extractErrorMessage(err, "Failed to execute SQL query");
  } finally {
    runningQuery.value = false;
  }
}

function exportQueryResultCSV() {
  const res = queryResult.value;
  if (!res || !res.columns || !res.rows) return;
  const lines: string[] = [
    res.columns.map((c) => `"${c.replace(/"/g, '""')}"`).join(","),
  ];
  for (const row of res.rows) {
    if (!row) continue;
    lines.push(
      row.map((cell) => (cell === null || cell === undefined ? "" : `"${String(cell).replace(/"/g, '""')}"`)).join(","),
    );
  }
  const blob = new Blob([lines.join("\n")], { type: "text/csv" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `query_${Date.now()}.csv`;
  a.click();
  URL.revokeObjectURL(url);
}

async function handleQuickTest() {
  const conn = activeConn.value;
  if (!conn) return;
  testingQuick.value = true;
  try {
    if (!backendDatabasesReady.value) {
      connectionStatus.value = "connected";
      connectionError.value = "";
      connectionLogs.value = [
        "[+0ms] [db] Preview mode: skipping live socket dial",
        "[+4ms] [db] Connection verified (preview)",
      ];
      showConnectionLogs.value = true;
      toast.success(`Connected to ${conn.name} (preview)`);
      return;
    }
    const res = await withTimeout(
      TestDatabaseConnection(conn),
      DB_CONNECT_TIMEOUT_MS,
      "Connection test timed out after 30s",
    );
    connectionLogs.value = res.logs ?? [];
    showConnectionLogs.value = true;
    hostKeyPrompt.value = res.host_key_prompt ?? null;
    if (res.connected) {
      connectionStatus.value = "connected";
      connectionError.value = "";
      hostKeyPrompt.value = null;
      toast.success(`${conn.name}: ${res.server_version} (${res.latency_ms}ms)`);
    } else {
      const msg = res.message || "Connection test failed";
      connectionStatus.value = "error";
      connectionError.value = msg;
      toast.error(msg);
    }
  } catch (err) {
    const msg = extractErrorMessage(err, "Connection test failed");
    connectionStatus.value = "error";
    connectionError.value = msg;
    connectionLogs.value = [
      ...connectionLogs.value,
      `[${new Date().toLocaleTimeString()}] [error] ${msg}`,
    ].slice(-50);
    showConnectionLogs.value = true;
    toast.error(msg);
  } finally {
    testingQuick.value = false;
  }
}

async function copyStudioLogs() {
  if (connectionLogs.value.length === 0) return;
  try {
    await navigator.clipboard.writeText(connectionLogs.value.join("\n"));
    toast.success("Copied connection logs");
  } catch {
    toast.error("Failed to copy connection logs");
  }
}

async function handleQuickTestSSH() {
  const conn = activeConn.value;
  if (!conn || !conn.ssh_enabled || conn.driver === "sqlite") return;
  testingSSH.value = true;
  try {
    if (!backendDatabasesReady.value) {
      connectionLogs.value = [
        `[+0ms] [ssh] Preview mode: skipping live SSH dial to ${conn.ssh_host}:${conn.ssh_port}`,
        `[+4ms] [ssh] SSH authentication succeeded`,
      ];
      showConnectionLogs.value = true;
      toast.success(`SSH connected to ${conn.ssh_host}:${conn.ssh_port} (preview)`);
      return;
    }
    const res = await withTimeout(
      TestDatabaseSSHTunnel(conn),
      DB_CONNECT_TIMEOUT_MS,
      "SSH tunnel test timed out after 30s",
    );
    connectionLogs.value = res.logs ?? [];
    showConnectionLogs.value = true;
    hostKeyPrompt.value = res.host_key_prompt ?? null;
    if (res.connected) {
      hostKeyPrompt.value = null;
      toast.success(`SSH Connected (${res.latency_ms}ms) -> ${conn.ssh_host}:${conn.ssh_port}`);
    } else {
      const msg = res.message || "SSH config failed";
      connectionStatus.value = "error";
      connectionError.value = msg;
      toast.error(msg);
    }
  } catch (err) {
    const msg = extractErrorMessage(err, "SSH tunnel test failed");
    connectionStatus.value = "error";
    connectionError.value = msg;
    connectionLogs.value = [
      ...connectionLogs.value,
      `[${new Date().toLocaleTimeString()}] [error] ${msg}`,
    ].slice(-50);
    showConnectionLogs.value = true;
    toast.error(msg);
  } finally {
    testingSSH.value = false;
  }
}

async function handleTrustStudioHostKey() {
  const prompt = hostKeyPrompt.value;
  if (!prompt || prompt.mismatch) return;
  trustingHostKey.value = true;
  try {
    if (backendDatabasesReady.value) {
      await TrustSSHHostKey(prompt.host, prompt.public_key);
    }
    toast.success(`Trusted ${prompt.host} and added to known_hosts`);
    hostKeyPrompt.value = null;
    await loadDatabasesAndTables();
  } catch (err) {
    toast.error(extractErrorMessage(err, "Failed to add host key to known_hosts"));
  } finally {
    trustingHostKey.value = false;
  }
}

async function copyDDL() {
  const ddl = tableSchema.value?.ddl || "";
  if (!ddl) return;
  try {
    await navigator.clipboard.writeText(ddl);
    copiedDDL.value = true;
    toast.success("Copied DDL to clipboard");
    setTimeout(() => {
      copiedDDL.value = false;
    }, 1500);
  } catch {
    toast.info(ddl);
  }
}

watch(
  () => [activeConn.value?.id, activeConn.value?.updated_at, backendDatabasesReady.value] as const,
  ([connId]) => {
    if (!connId) return;
    selectedDatabase.value = "";
    selectedTable.value = "";
    tableSchema.value = null;
    recordsResult.value = null;
    queryResult.value = null;
    queryError.value = "";
    connectionStatus.value = "idle";
    connectionError.value = "";
    connectionLogs.value = [];
    showConnectionLogs.value = false;
    hostKeyPrompt.value = null;
    void loadDatabasesAndTables();
  },
  { immediate: true },
);
</script>

<template>
  <div data-testid="database-studio-view" class="flex-1 h-full flex flex-col min-h-0 overflow-hidden bg-background">
    <div v-if="!activeConn" class="flex-1 flex items-center justify-center p-8 text-center">
      <div class="max-w-md space-y-2">
        <Database class="w-10 h-10 text-muted-foreground mx-auto" />
        <h2 class="text-sm font-bold">No Database Connection Selected</h2>
        <p class="text-xs font-mono text-muted-foreground">
          Add or select a PostgreSQL, MySQL, MariaDB, or SQLite connection from the Databases group in the sidebar.
        </p>
      </div>
    </div>

    <template v-else>
      <!-- Top Studio Header Toolbar -->
      <header class="px-4 py-2.5 border-b border-border bg-[#0B1120] flex flex-wrap items-center justify-between gap-2 shrink-0">
        <div class="flex flex-wrap items-center gap-2 min-w-0">
          <span
            class="w-2.5 h-2.5 rounded-full shrink-0"
            :style="{ backgroundColor: activeConn.color || '#38BDF8' }"
          ></span>
          <h1 class="text-sm font-bold text-foreground truncate">{{ activeConn.name }}</h1>
          <Badge variant="outline" class="font-mono text-[10px] border-primary/40 text-primary uppercase">
            {{ activeConn.driver }}
          </Badge>
          <Badge
            v-if="activeConn.ssh_enabled"
            variant="outline"
            class="font-mono text-[10px] border-amber-500/40 bg-amber-500/10 text-amber-300 flex items-center gap-1"
          >
            <Lock class="w-2.5 h-2.5" />
            SSH Tunnel
          </Badge>
          <Badge
            v-if="activeConn.read_only"
            variant="outline"
            class="font-mono text-[10px] border-rose-500/40 bg-rose-500/10 text-rose-300 flex items-center gap-1"
          >
            <ShieldAlert class="w-2.5 h-2.5" />
            Read-Only
          </Badge>

          <div v-if="databases.length > 0" class="flex items-center gap-1.5 ml-2">
            <span class="text-[11px] font-mono text-muted-foreground">DB:</span>
            <Select
              :model-value="selectedDatabase"
              @update:model-value="(val) => { const next = String(val ?? ''); if (next) handleDatabaseSwitch(next); }"
            >
              <SelectTrigger
                data-testid="db-database-select"
                size="sm"
                class="h-7 min-w-28 px-2 font-mono text-xs"
              >
                <SelectValue placeholder="Database" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="d in databases.filter(Boolean)" :key="d" :value="d">
                  {{ d }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <div class="flex items-center gap-1.5 shrink-0">
          <Button
            v-if="activeConn.ssh_enabled && activeConn.driver !== 'sqlite'"
            type="button"
            size="sm"
            variant="outline"
            data-testid="db-studio-test-ssh-btn"
            :disabled="testingSSH || testingQuick"
            class="h-7 px-2 text-xs font-mono border-amber-500/40 text-amber-300 hover:bg-amber-500/10 cursor-pointer"
            @click="handleQuickTestSSH"
          >
            <Loader2 v-if="testingSSH" class="w-3 h-3 mr-1 animate-spin" />
            <Lock v-else class="w-3 h-3 mr-1" />
            {{ testingSSH ? "Testing SSH..." : "Test SSH" }}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            :disabled="testingQuick || testingSSH"
            class="h-7 px-2 text-xs font-mono border-border cursor-pointer"
            @click="handleQuickTest"
          >
            <Loader2 v-if="testingQuick" class="w-3 h-3 mr-1 animate-spin" />
            <PlugZap v-else class="w-3 h-3 mr-1" />
            {{ testingQuick ? "Testing..." : "Test" }}
          </Button>
          <Button
            v-if="connectionLogs.length > 0"
            type="button"
            size="sm"
            variant="outline"
            :class="[
              'h-7 px-2 text-xs font-mono border-border cursor-pointer',
              showConnectionLogs && 'border-primary/40 text-primary'
            ]"
            @click="showConnectionLogs = !showConnectionLogs"
          >
            <Terminal class="w-3 h-3 mr-1" />
            Logs
          </Button>
          <Button type="button" size="sm" variant="outline" class="h-7 px-2 text-xs font-mono border-border cursor-pointer" @click="emit('edit-connection', activeConn)">
            <Settings class="w-3 h-3 mr-1" />
            Edit
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="db-open-import-btn"
            :disabled="activeConn.read_only"
            class="h-7 px-2 text-xs font-mono border-border cursor-pointer disabled:opacity-50"
            @click="ioDialogMode = 'import'; ioDialogOpen = true"
          >
            <Upload class="w-3 h-3 mr-1" />
            Import
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="db-open-export-btn"
            class="h-7 px-2 text-xs font-mono border-border cursor-pointer"
            @click="ioDialogMode = 'export'; ioDialogOpen = true"
          >
            <Download class="w-3 h-3 mr-1" />
            Export
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            class="h-7 px-2 text-xs font-mono border-border cursor-pointer"
            @click="loadDatabasesAndTables"
          >
            <RefreshCw :class="['w-3 h-3', loadingTables && 'animate-spin']" />
          </Button>
        </div>
      </header>

      <!-- Live Connection Progress Bar -->
      <div
        v-if="connectionStatus === 'connecting'"
        data-testid="db-studio-connecting-bar"
        class="px-4 py-1.5 border-b border-primary/30 bg-primary/10 text-primary font-mono text-xs flex items-center gap-2 shrink-0"
      >
        <Loader2 class="w-3.5 h-3.5 shrink-0 animate-spin" />
        <span class="truncate">
          {{
            activeConn.ssh_enabled && activeConn.driver !== "sqlite"
              ? `Connecting via SSH ${activeConn.ssh_host}:${activeConn.ssh_port} -> ${activeConn.host}:${activeConn.port}... (timeout 25s)`
              : `Connecting to ${activeConn.driver === "sqlite" ? activeConn.file_path : `${activeConn.host}:${activeConn.port}`}... (timeout 25s)`
          }}
        </span>
      </div>

      <!-- Persistent Connection Error Banner -->
      <div
        v-if="connectionError"
        data-testid="db-studio-error-banner"
        class="px-4 py-2 border-b border-rose-500/40 bg-rose-500/10 text-rose-200 font-mono text-xs flex flex-wrap items-center justify-between gap-2 shrink-0"
      >
        <div class="flex items-start gap-2 min-w-0 flex-1">
          <XCircle class="w-4 h-4 shrink-0 mt-0.5 text-rose-400" />
          <span class="break-all">{{ connectionError }}</span>
        </div>
        <div class="flex items-center gap-1.5 shrink-0">
          <Button
            type="button"
            size="sm"
            variant="outline"
            class="h-6 px-2 text-[11px] font-mono border-rose-400/40 text-rose-100 hover:bg-rose-500/20 cursor-pointer"
            @click="loadDatabasesAndTables"
          >
            Retry
          </Button>
          <Button
            v-if="activeConn.ssh_enabled && activeConn.driver !== 'sqlite'"
            type="button"
            size="sm"
            variant="outline"
            :disabled="testingSSH || testingQuick"
            class="h-6 px-2 text-[11px] font-mono border-amber-400/40 text-amber-200 hover:bg-amber-500/20 cursor-pointer"
            @click="handleQuickTestSSH"
          >
            {{ testingSSH ? "Testing SSH..." : "Test SSH" }}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            :disabled="testingQuick || testingSSH"
            class="h-6 px-2 text-[11px] font-mono border-rose-400/40 text-rose-100 hover:bg-rose-500/20 cursor-pointer"
            @click="handleQuickTest"
          >
            {{ testingQuick ? "Testing..." : "Diagnose (Test)" }}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            class="h-6 px-2 text-[11px] font-mono border-rose-400/40 text-rose-100 hover:bg-rose-500/20 cursor-pointer"
            @click="emit('edit-connection', activeConn)"
          >
            Edit
          </Button>
          <Button
            v-if="connectionLogs.length > 0"
            type="button"
            size="sm"
            variant="outline"
            class="h-6 px-2 text-[11px] font-mono border-rose-400/40 text-rose-100 hover:bg-rose-500/20 cursor-pointer"
            @click="showConnectionLogs = !showConnectionLogs"
          >
            Logs
          </Button>
        </div>
      </div>

      <!-- Interactive SSH Host Key Prompt in Studio -->
      <div
        v-if="hostKeyPrompt"
        data-testid="db-studio-hostkey-prompt"
        :class="[
          'px-4 py-2 border-b font-mono text-xs flex flex-wrap items-center justify-between gap-2 shrink-0',
          hostKeyPrompt.mismatch
            ? 'border-rose-500/60 bg-rose-950/50 text-rose-200'
            : 'border-amber-500/50 bg-amber-950/30 text-amber-100'
        ]"
      >
        <div class="space-y-0.5 min-w-0 flex-1">
          <div class="font-bold flex items-center gap-1.5">
            <ShieldCheck v-if="!hostKeyPrompt.mismatch" class="w-3.5 h-3.5 text-amber-400 shrink-0" />
            <AlertTriangle v-else class="w-3.5 h-3.5 text-rose-400 shrink-0" />
            <span>
              {{
                hostKeyPrompt.mismatch
                  ? "SECURITY WARNING: SSH Host Key Mismatch!"
                  : `Unknown SSH Host Key for ${hostKeyPrompt.host} (${hostKeyPrompt.key_type})`
              }}
            </span>
          </div>
          <div class="text-[11px] opacity-90 break-all">
            Fingerprint: <span class="text-amber-300 font-semibold">{{ hostKeyPrompt.fingerprint }}</span>
            • File: {{ hostKeyPrompt.known_hosts_path || "~/.ssh/known_hosts" }}
          </div>
        </div>
        <Button
          v-if="!hostKeyPrompt.mismatch"
          type="button"
          size="sm"
          variant="outline"
          :disabled="trustingHostKey"
          class="h-7 px-2.5 border-amber-400/50 bg-amber-500/20 text-amber-100 hover:bg-amber-500/30 font-mono text-[11px] cursor-pointer shrink-0"
          @click="handleTrustStudioHostKey"
        >
          <Loader2 v-if="trustingHostKey" class="w-3 h-3 mr-1 animate-spin" />
          <ShieldCheck v-else class="w-3 h-3 mr-1" />
          {{ trustingHostKey ? "Trusting..." : "Trust & Add to known_hosts & Retry" }}
        </Button>
      </div>

      <!-- Collapsible Diagnostic Logs Panel -->
      <div
        v-if="showConnectionLogs && connectionLogs.length > 0"
        data-testid="db-studio-logs-panel"
        class="px-4 py-2 border-b border-border bg-[#060A14] font-mono text-[11px] text-slate-300 shrink-0"
      >
        <div class="flex items-center justify-between gap-2 pb-1 mb-1 border-b border-border/60 text-[10px] text-muted-foreground">
          <span class="flex items-center gap-1 uppercase tracking-wider">
            <Terminal class="w-3 h-3 text-primary" />
            Database &amp; SSH Diagnostic Logs
          </span>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="inline-flex items-center gap-1 hover:text-foreground cursor-pointer"
              @click="copyStudioLogs"
            >
              <Copy class="w-3 h-3" />
              Copy
            </button>
            <button
              type="button"
              aria-label="Close logs"
              class="hover:text-foreground cursor-pointer"
              @click="showConnectionLogs = false"
            >
              <X class="w-3 h-3" />
            </button>
          </div>
        </div>
        <div class="max-h-32 overflow-y-auto space-y-0.5">
          <div
            v-for="(line, idx) in connectionLogs"
            :key="idx"
            :class="[
              'break-all leading-relaxed',
              line.includes('[error]') ? 'text-rose-300' : line.includes('[warn]') ? 'text-amber-300' : 'text-slate-300'
            ]"
          >
            {{ line }}
          </div>
        </div>
      </div>

      <!-- Main Split: Schema Explorer + Studio Workspace -->
      <div class="flex-1 flex min-h-0 overflow-hidden">
        <!-- Left Schema Explorer (240px) -->
        <aside class="w-60 border-r border-border bg-[#060A14] flex flex-col min-h-0 shrink-0">
          <div class="p-2.5 border-b border-border/80">
            <div class="relative">
              <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2" />
              <input
                v-model="tableFilter"
                type="text"
                placeholder="Filter tables..."
                class="w-full h-7 pl-8 pr-2 rounded bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
          </div>

          <div class="flex-1 overflow-y-auto p-2 space-y-0.5">
            <div v-if="filteredTables.length === 0" class="px-2 py-4 text-center font-mono text-[11px] text-muted-foreground">
              {{ loadingTables ? "Loading schema..." : "No tables found" }}
            </div>

            <button
              v-for="t in filteredTables"
              :key="`${t.schema}.${t.name}`"
              type="button"
              :data-testid="`db-table-item-${t.name}`"
              :class="[
                'w-full px-2 py-1.5 rounded-md flex items-center justify-between gap-2 text-left cursor-pointer transition-colors border',
                selectedTable === t.name
                  ? 'bg-primary/10 border-primary/40 text-foreground'
                  : 'border-transparent hover:bg-card/80 text-muted-foreground hover:text-foreground'
              ]"
              @click="selectTable(t)"
            >
              <span class="flex items-center gap-1.5 min-w-0">
                <Eye v-if="t.type === 'VIEW'" class="w-3.5 h-3.5 text-amber-400 shrink-0" />
                <Table2 v-else class="w-3.5 h-3.5 text-primary shrink-0" />
                <span class="font-mono text-xs truncate">{{ t.name }}</span>
              </span>
              <span v-if="t.row_estimate > 0" class="font-mono text-[10px] text-muted-foreground tabular-nums shrink-0">
                ~{{ t.row_estimate }}
              </span>
            </button>
          </div>
        </aside>

        <!-- Right Workspace: Tabs + Content -->
        <section class="flex-1 flex flex-col min-w-0 min-h-0 overflow-hidden">
          <!-- Mode Tabs -->
          <div class="px-4 py-2 border-b border-border bg-[#0B1120]/60 flex items-center justify-between gap-3 shrink-0">
            <div class="flex items-center gap-1 p-0.5 rounded-lg bg-[#060A14] border border-border">
              <button
                type="button"
                data-testid="db-tab-data"
                :class="[
                  'px-2.5 py-1 rounded-md text-xs font-mono flex items-center gap-1.5 cursor-pointer transition-colors',
                  studioTab === 'data' ? 'bg-primary text-primary-foreground font-semibold' : 'text-muted-foreground hover:text-foreground'
                ]"
                @click="studioTab = 'data'"
              >
                <Rows3 class="w-3.5 h-3.5" />
                <span>Records</span>
              </button>

              <button
                type="button"
                data-testid="db-tab-schema"
                :class="[
                  'px-2.5 py-1 rounded-md text-xs font-mono flex items-center gap-1.5 cursor-pointer transition-colors',
                  studioTab === 'schema' ? 'bg-primary text-primary-foreground font-semibold' : 'text-muted-foreground hover:text-foreground'
                ]"
                @click="studioTab = 'schema'"
              >
                <Columns3 class="w-3.5 h-3.5" />
                <span>Structure</span>
              </button>

              <button
                type="button"
                data-testid="db-tab-console"
                :class="[
                  'px-2.5 py-1 rounded-md text-xs font-mono flex items-center gap-1.5 cursor-pointer transition-colors',
                  studioTab === 'console' ? 'bg-primary text-primary-foreground font-semibold' : 'text-muted-foreground hover:text-foreground'
                ]"
                @click="studioTab = 'console'"
              >
                <TerminalSquare class="w-3.5 h-3.5" />
                <span>Query Console</span>
              </button>
            </div>

            <div v-if="selectedTable && studioTab !== 'console'" class="text-xs font-mono text-muted-foreground truncate">
              {{ selectedSchemaName ? `${selectedSchemaName}.` : "" }}<span class="text-foreground font-semibold">{{ selectedTable }}</span>
            </div>
          </div>

          <!-- TAB 1: RECORDS / DATA BROWSER -->
          <div v-if="studioTab === 'data'" class="flex-1 flex flex-col min-h-0 overflow-hidden">
            <!-- Filter & Insert Bar -->
            <div class="px-4 py-2 border-b border-border/70 bg-[#060A14]/50 flex flex-wrap items-center justify-between gap-2 shrink-0">
              <form class="flex flex-wrap items-center gap-2" @submit.prevent="page = 1; loadRecords()">
                <Select
                  :model-value="filterColumn || '__all__'"
                  @update:model-value="(val) => { filterColumn = val === '__all__' ? '' : String(val ?? ''); }"
                >
                  <SelectTrigger size="sm" class="h-7 min-w-32 px-2 font-mono text-xs">
                    <SelectValue placeholder="All columns" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__all__">All columns</SelectItem>
                    <SelectItem
                      v-for="col in (recordsResult?.columns ?? []).filter(Boolean)"
                      :key="col"
                      :value="col"
                    >
                      {{ col }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <input
                  v-model="filterValue"
                  type="text"
                  placeholder="Filter contains..."
                  class="h-7 px-2.5 rounded bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
                />
                <Button type="submit" size="sm" variant="outline" class="h-7 px-2.5 text-xs font-mono border-border cursor-pointer">
                  Filter
                </Button>
              </form>

              <div class="flex items-center gap-2">
                <Button
                  type="button"
                  size="sm"
                  :disabled="!selectedTable || activeConn.read_only"
                  class="h-7 px-2.5 text-xs font-mono bg-primary text-primary-foreground hover:bg-primary/90 cursor-pointer disabled:opacity-50"
                  @click="openAddRowDialog"
                >
                  <Plus class="w-3 h-3 mr-1" />
                  Add Row
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  class="h-7 px-2 text-xs font-mono border-border cursor-pointer"
                  @click="loadRecords"
                >
                  <RefreshCw :class="['w-3 h-3', loadingRecords && 'animate-spin']" />
                </Button>
              </div>
            </div>

            <!-- Data Table -->
            <div data-testid="db-records-grid" class="flex-1 overflow-auto bg-[#060A14]">
              <div v-if="!selectedTable" class="p-8 text-center font-mono text-xs text-muted-foreground">
                Select a table from the left Schema Explorer to browse records.
              </div>
              <table v-else class="w-full text-left font-mono text-xs border-collapse">
                <thead class="sticky top-0 bg-[#0B1120] border-b border-border z-10">
                  <tr>
                    <th
                      v-for="col in (recordsResult?.columns ?? [])"
                      :key="col"
                      class="px-3 py-2 text-[11px] font-semibold text-foreground border-r border-border/50 whitespace-nowrap"
                    >
                      <button type="button" class="inline-flex items-center gap-1 hover:text-primary cursor-pointer" @click="toggleSort(col)">
                        <span>{{ col }}</span>
                        <ArrowUpDown class="w-3 h-3 opacity-60" />
                      </button>
                    </th>
                    <th v-if="primaryKeyColumns.length > 0 && !activeConn.read_only" class="px-2 py-2 text-[11px] text-muted-foreground w-10"></th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="!recordsResult || !recordsResult.rows || recordsResult.rows.length === 0">
                    <td :colspan="(recordsResult?.columns?.length || 1) + 1" class="px-4 py-8 text-center text-muted-foreground">
                      {{ loadingRecords ? "Loading records..." : "Table has 0 matching rows." }}
                    </td>
                  </tr>
                  <tr
                    v-for="(row, rIdx) in (recordsResult?.rows ?? [])"
                    :key="rIdx"
                    class="border-b border-border/40 hover:bg-card/50"
                  >
                    <td
                      v-for="(cell, cIdx) in (row ?? [])"
                      :key="cIdx"
                      class="px-3 py-1.5 border-r border-border/30 max-w-xs truncate select-text"
                    >
                      <span v-if="cell === null || cell === undefined" class="px-1 py-0.2 rounded bg-secondary text-muted-foreground text-[10px]">
                        NULL
                      </span>
                      <span v-else class="text-slate-200">{{ cell }}</span>
                    </td>
                    <td v-if="primaryKeyColumns.length > 0 && !activeConn.read_only && row" class="px-2 py-1 text-right">
                      <button
                        type="button"
                        title="Delete row"
                        class="text-muted-foreground hover:text-rose-400 cursor-pointer"
                        @click="handleDeleteRow(row)"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Pagination Footer -->
            <div class="px-4 py-1.5 border-t border-border bg-[#0B1120] flex items-center justify-between text-[11px] font-mono text-muted-foreground shrink-0">
              <span>{{ recordsResult?.message || "0 rows" }}</span>
              <div class="flex items-center gap-2">
                <Select
                  :model-value="String(pageSize)"
                  @update:model-value="(val) => { pageSize = Number(val ?? 50); page = 1; loadRecords(); }"
                >
                  <SelectTrigger size="sm" class="h-6 min-w-24 px-1.5 font-mono text-[11px]">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="50">50 / page</SelectItem>
                    <SelectItem value="100">100 / page</SelectItem>
                    <SelectItem value="200">200 / page</SelectItem>
                  </SelectContent>
                </Select>
                <button
                  type="button"
                  :disabled="page <= 1"
                  class="h-6 px-1.5 rounded border border-border disabled:opacity-40 cursor-pointer"
                  @click="changePage(page - 1)"
                >
                  <ChevronLeft class="w-3.5 h-3.5" />
                </button>
                <span>Page {{ page }} / {{ totalPages }}</span>
                <button
                  type="button"
                  :disabled="page >= totalPages"
                  class="h-6 px-1.5 rounded border border-border disabled:opacity-40 cursor-pointer"
                  @click="changePage(page + 1)"
                >
                  <ChevronRight class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>

          <!-- TAB 2: STRUCTURE / SCHEMA -->
          <div v-else-if="studioTab === 'schema'" data-testid="db-schema-panel" class="flex-1 overflow-y-auto p-4 space-y-4">
            <div v-if="!tableSchema" class="p-8 text-center font-mono text-xs text-muted-foreground">
              {{ loadingSchema ? "Inspecting table schema..." : "Select a table from the Schema Explorer." }}
            </div>
            <template v-else>
              <!-- Columns -->
              <div class="rounded-lg border border-border bg-card overflow-hidden">
                <div class="px-4 py-2 border-b border-border bg-[#0B1120]/70 text-xs font-bold font-mono uppercase tracking-wider">
                  Columns ({{ tableSchema.columns?.length ?? 0 }})
                </div>
                <table class="w-full text-left font-mono text-xs">
                  <thead class="bg-[#060A14] border-b border-border text-[11px] text-muted-foreground">
                    <tr>
                      <th class="px-3 py-2">Name</th>
                      <th class="px-3 py-2">Type</th>
                      <th class="px-3 py-2">Nullable</th>
                      <th class="px-3 py-2">Default</th>
                      <th class="px-3 py-2">Key</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="col in (tableSchema.columns ?? [])" :key="col.name" class="border-b border-border/40 last:border-b-0">
                      <td class="px-3 py-1.5 font-semibold text-foreground">{{ col.name }}</td>
                      <td class="px-3 py-1.5 text-primary">{{ col.data_type }}</td>
                      <td class="px-3 py-1.5 text-muted-foreground">{{ col.nullable ? "YES" : "NO" }}</td>
                      <td class="px-3 py-1.5 text-muted-foreground">{{ col.default_value || "—" }}</td>
                      <td class="px-3 py-1.5">
                        <Badge v-if="col.is_primary_key" variant="outline" class="border-amber-500/40 text-amber-300 text-[10px] px-1.5 py-0">
                          PK
                        </Badge>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <!-- Indexes -->
              <div v-if="tableSchema.indexes && tableSchema.indexes.length > 0" class="rounded-lg border border-border bg-card overflow-hidden">
                <div class="px-4 py-2 border-b border-border bg-[#0B1120]/70 text-xs font-bold font-mono uppercase tracking-wider">
                  Indexes ({{ tableSchema.indexes.length }})
                </div>
                <table class="w-full text-left font-mono text-xs">
                  <thead class="bg-[#060A14] border-b border-border text-[11px] text-muted-foreground">
                    <tr>
                      <th class="px-3 py-2">Name</th>
                      <th class="px-3 py-2">Columns</th>
                      <th class="px-3 py-2">Flags</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="idx in tableSchema.indexes" :key="idx.name" class="border-b border-border/40 last:border-b-0">
                      <td class="px-3 py-1.5 text-foreground">{{ idx.name }}</td>
                      <td class="px-3 py-1.5 text-primary">{{ (idx.columns ?? []).join(", ") }}</td>
                      <td class="px-3 py-1.5 flex items-center gap-1">
                        <Badge v-if="idx.primary" variant="outline" class="border-amber-500/40 text-amber-300 text-[10px]">PRIMARY</Badge>
                        <Badge v-if="idx.unique" variant="outline" class="border-emerald-500/40 text-emerald-300 text-[10px]">UNIQUE</Badge>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <!-- DDL -->
              <div v-if="tableSchema.ddl" class="rounded-lg border border-border bg-card overflow-hidden">
                <div class="px-4 py-2 border-b border-border bg-[#0B1120]/70 flex items-center justify-between">
                  <span class="text-xs font-bold font-mono uppercase tracking-wider">DDL Statement</span>
                  <button
                    type="button"
                    class="h-6 px-2 rounded border border-border bg-[#060A14] text-[11px] font-mono text-muted-foreground hover:text-foreground inline-flex items-center gap-1 cursor-pointer"
                    @click="copyDDL"
                  >
                    <Check v-if="copiedDDL" class="w-3 h-3 text-emerald-400" />
                    <Copy v-else class="w-3 h-3" />
                    Copy DDL
                  </button>
                </div>
                <pre class="p-3 bg-[#060A14] font-mono text-xs text-slate-300 overflow-x-auto select-text">{{ tableSchema.ddl }}</pre>
              </div>
            </template>
          </div>

          <!-- TAB 3: SQL QUERY CONSOLE -->
          <div v-else class="flex-1 flex flex-col min-h-0 overflow-hidden">
            <div class="p-3 border-b border-border bg-[#0B1120]/50 space-y-2 shrink-0">
              <textarea
                v-model="sqlText"
                data-testid="db-sql-editor"
                rows="5"
                placeholder="Write SQL query... (Ctrl+Enter to execute)"
                class="w-full p-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50 resize-y"
                @keydown.ctrl.enter.prevent="handleRunQuery"
                @keydown.meta.enter.prevent="handleRunQuery"
              ></textarea>

              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex flex-wrap items-center gap-1.5 min-w-0">
                  <button
                    v-for="(hq, idx) in queryHistory.slice(0, 4)"
                    :key="idx"
                    type="button"
                    class="max-w-[200px] truncate px-2 py-0.5 rounded bg-[#060A14] border border-border text-[10px] font-mono text-muted-foreground hover:text-primary cursor-pointer"
                    @click="sqlText = hq"
                  >
                    {{ hq }}
                  </button>
                </div>

                <div class="flex items-center gap-2 shrink-0">
                  <Button
                    v-if="queryResult?.is_result_set && queryResult.rows && queryResult.rows.length > 0"
                    type="button"
                    size="sm"
                    variant="outline"
                    class="h-7 px-2.5 text-xs font-mono border-border cursor-pointer"
                    @click="exportQueryResultCSV"
                  >
                    <Download class="w-3 h-3 mr-1" />
                    CSV
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    data-testid="db-run-query-btn"
                    :disabled="runningQuery"
                    class="h-7 px-3 bg-primary text-primary-foreground hover:bg-primary/90 text-xs font-semibold cursor-pointer"
                    @click="handleRunQuery"
                  >
                    <Play class="w-3 h-3 mr-1" />
                    {{ runningQuery ? "Running..." : "Run Query" }}
                  </Button>
                </div>
              </div>
            </div>

            <div data-testid="db-query-results" class="flex-1 overflow-auto bg-[#060A14]">
              <div v-if="queryError" class="m-4 rounded-md border border-rose-500/40 bg-rose-500/10 p-3 font-mono text-xs text-rose-300">
                {{ queryError }}
              </div>
              <div v-else-if="!queryResult" class="p-8 text-center font-mono text-xs text-muted-foreground">
                Run a SQL query above or press Ctrl+Enter.
              </div>
              <div v-else-if="!queryResult.is_result_set" class="m-4 rounded-md border border-emerald-500/40 bg-emerald-500/10 p-3 font-mono text-xs text-emerald-300">
                {{ queryResult.message }}
              </div>
              <template v-else>
                <div class="px-3 py-1.5 border-b border-border/60 bg-[#0B1120]/40 text-[11px] font-mono text-emerald-400">
                  {{ queryResult.message }}
                </div>
                <table class="w-full text-left font-mono text-xs border-collapse">
                  <thead class="sticky top-0 bg-[#0B1120] border-b border-border">
                    <tr>
                      <th
                        v-for="col in (queryResult.columns ?? [])"
                        :key="col"
                        class="px-3 py-2 text-[11px] font-semibold text-foreground border-r border-border/50"
                      >
                        {{ col }}
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(row, rIdx) in (queryResult.rows ?? [])" :key="rIdx" class="border-b border-border/40">
                      <td v-for="(cell, cIdx) in (row ?? [])" :key="cIdx" class="px-3 py-1.5 border-r border-border/30 select-text">
                        <span v-if="cell === null || cell === undefined" class="px-1 py-0.2 rounded bg-secondary text-muted-foreground text-[10px]">
                          NULL
                        </span>
                        <span v-else class="text-slate-200">{{ cell }}</span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </template>
            </div>
          </div>
        </section>
      </div>

      <!-- Insert Row Dialog -->
      <Dialog v-model:open="addRowOpen">
        <DialogContent class="sm:max-w-lg max-h-[85vh] overflow-y-auto bg-card border-border text-foreground">
          <DialogHeader>
            <DialogTitle class="text-sm font-bold font-mono">Insert Row into {{ selectedTable }}</DialogTitle>
            <DialogDescription class="text-xs font-mono">Leave blank to omit optional/auto-increment columns.</DialogDescription>
          </DialogHeader>
          <form class="space-y-2.5" @submit.prevent="handleInsertRow">
            <div v-for="col in (tableSchema?.columns ?? [])" :key="col.name" class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground flex items-center justify-between">
                <span>{{ col.name }}</span>
                <span class="text-primary/80">{{ col.data_type }}</span>
              </label>
              <input
                v-model="newRowDraft[col.name]"
                type="text"
                :placeholder="col.default_value || (col.nullable ? 'NULL' : 'value')"
                class="w-full h-8 px-2.5 rounded bg-[#060A14] border border-border font-mono text-xs text-foreground"
              />
            </div>
            <DialogFooter class="pt-2">
              <Button type="button" variant="outline" class="border-border font-mono text-xs cursor-pointer" @click="addRowOpen = false">
                Cancel
              </Button>
              <Button type="submit" :disabled="insertingRow" class="bg-primary text-primary-foreground text-xs font-semibold cursor-pointer">
                {{ insertingRow ? "Inserting..." : "Insert Row" }}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <!-- Import / Export Dialog -->
      <DatabaseImportExportDialog
        v-model:open="ioDialogOpen"
        :mode="ioDialogMode"
        :connection-id="activeConn.id"
        :database="selectedDatabase"
        :schema="selectedSchemaName"
        :tables="tables"
        :active-table="selectedTable"
        @imported="loadDatabasesAndTables"
      />
    </template>
  </div>
</template>
