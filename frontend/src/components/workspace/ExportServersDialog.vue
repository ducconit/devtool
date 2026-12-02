<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { Download, Copy, Check, Server, Loader2, FileCode2 } from "lucide-vue-next";
import { toast } from "vue-sonner";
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
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { ExportServers } from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type { ServerExportResult, ServerItem } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  open: boolean;
  servers: ServerItem[];
}>();

const emit = defineEmits<{
  (e: "update:open", value: boolean): void;
  (e: "exported", result: ServerExportResult): void;
}>();

const formatOptions = [
  { value: "ssh_config", label: "OpenSSH Config (.conf)" },
  { value: "csv", label: "CSV (.csv)" },
  { value: "json", label: "JSON (.json)" },
];

const selectedFormat = ref("ssh_config");
const selectedIds = ref<string[]>([]);
const exporting = ref(false);
const errorMsg = ref("");
const exportResult = ref<ServerExportResult | null>(null);

const selectedCount = computed(() => selectedIds.value.length);

function isSelected(id: string): boolean {
  return selectedIds.value.includes(id);
}

function toggleServer(id: string) {
  if (isSelected(id)) {
    selectedIds.value = selectedIds.value.filter((x) => x !== id);
  } else {
    selectedIds.value = [...selectedIds.value, id];
  }
}

function selectAll() {
  selectedIds.value = props.servers.map((s) => s.id);
}

function clearAll() {
  selectedIds.value = [];
}

async function refreshExportPreview() {
  if (!props.open) return;
  if (selectedIds.value.length === 0) {
    exportResult.value = null;
    errorMsg.value = "Vui lòng chọn ít nhất 1 SSH host để export.";
    return;
  }

  exporting.value = true;
  errorMsg.value = "";
  try {
    exportResult.value = await ExportServers({
      format: selectedFormat.value,
      server_ids: [...selectedIds.value],
    });
  } catch (err) {
    exportResult.value = null;
    errorMsg.value = err instanceof Error ? err.message : "Không thể tạo dữ liệu export";
  } finally {
    exporting.value = false;
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      selectedFormat.value = "ssh_config";
      selectedIds.value = props.servers.map((s) => s.id);
      errorMsg.value = "";
      exportResult.value = null;
      void refreshExportPreview();
    }
  },
);

watch([selectedFormat, selectedIds], () => {
  if (props.open) {
    void refreshExportPreview();
  }
});

async function handleCopy() {
  const res = exportResult.value;
  if (!res || !res.content) return;
  try {
    await navigator.clipboard.writeText(res.content);
    toast.success(`Đã copy ${res.server_count} SSH hosts (${res.format})`);
  } catch {
    toast.info(`Đã tạo nội dung export (${res.filename})`);
  }
  emit("exported", res);
}

function handleDownload() {
  const res = exportResult.value;
  if (!res || !res.content) return;
  const blob = new Blob([res.content], { type: res.content_type || "text/plain;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = res.filename || "devtool-ssh-export.txt";
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);

  toast.success(`Đã xuất ${res.server_count} SSH hosts ra ${res.filename}`);
  emit("exported", res);
  emit("update:open", false);
}
</script>

<template>
  <Dialog :open="props.open" @update:open="(v) => emit('update:open', v)">
    <DialogContent
      data-testid="export-servers-dialog"
      class="sm:max-w-[680px] max-h-[88vh] overflow-y-auto bg-card border-border text-foreground"
    >
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2 text-base">
          <Download class="w-4 h-4 text-primary" />
          Export SSH / VPS
        </DialogTitle>
        <DialogDescription class="text-xs text-muted-foreground">
          Xuất danh sách SSH host hiện có sang chuẩn <strong>OpenSSH Config</strong>, <strong>CSV</strong> hoặc <strong>JSON</strong> để sao lưu hoặc chuyển máy.
        </DialogDescription>
      </DialogHeader>

      <div class="space-y-4 py-1">
        <!-- Format selector -->
        <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-end">
          <div class="sm:col-span-7 space-y-1.5">
            <Label class="text-xs font-mono text-muted-foreground">Định dạng xuất</Label>
            <Select v-model="selectedFormat">
              <SelectTrigger data-testid="export-servers-format-select" class="w-full h-8 text-xs font-mono bg-[#060A14]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="opt in formatOptions" :key="opt.value" :value="opt.value" class="text-xs font-mono">
                  {{ opt.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="sm:col-span-5 flex items-center justify-end gap-2 text-[11px] font-mono pb-1.5">
            <button type="button" class="text-primary hover:underline cursor-pointer" @click="selectAll">
              Chọn tất cả
            </button>
            <span class="text-border">|</span>
            <button type="button" class="text-muted-foreground hover:text-foreground cursor-pointer" @click="clearAll">
              Bỏ chọn hết
            </button>
          </div>
        </div>

        <!-- Server Checklist -->
        <div class="space-y-1.5">
          <Label class="text-xs font-mono text-muted-foreground">
            Hosts được chọn ({{ selectedCount }} / {{ props.servers.length }})
          </Label>
          <div class="max-h-40 overflow-y-auto space-y-1.5 rounded-xl border border-border bg-[#060A14]/70 p-2.5">
            <button
              v-for="srv in props.servers"
              :key="srv.id"
              type="button"
              :data-testid="`export-server-row-${srv.id}`"
              :class="[
                'w-full text-left px-2.5 py-2 rounded-lg border flex items-center justify-between gap-2 transition-colors cursor-pointer',
                isSelected(srv.id)
                  ? 'border-primary/50 bg-primary/10'
                  : 'border-border/60 bg-card/40 hover:border-border'
              ]"
              @click="toggleServer(srv.id)"
            >
              <div class="flex items-center gap-2 min-w-0">
                <div
                  :class="[
                    'w-4 h-4 rounded border flex items-center justify-center shrink-0',
                    isSelected(srv.id) ? 'bg-primary border-primary text-primary-foreground' : 'border-border bg-[#060A14]'
                  ]"
                >
                  <Check v-if="isSelected(srv.id)" class="w-3 h-3" />
                </div>
                <Server class="w-3.5 h-3.5 text-primary shrink-0" />
                <span class="text-xs font-medium truncate">{{ srv.name }}</span>
              </div>
              <span class="font-mono text-[11px] text-muted-foreground truncate">
                {{ srv.user }}@{{ srv.host }}:{{ srv.port }}
              </span>
            </button>
          </div>
        </div>

        <p v-if="errorMsg" data-testid="export-servers-error" class="text-xs font-mono text-destructive">
          {{ errorMsg }}
        </p>

        <!-- Preview Output -->
        <div v-if="exportResult || exporting" class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 text-xs font-mono text-foreground">
              <FileCode2 class="w-3.5 h-3.5 text-primary" />
              <span>Xem trước nội dung</span>
              <Badge v-if="exportResult" variant="outline" class="font-mono text-[10px] border-primary/40 bg-primary/10 text-primary">
                {{ exportResult.filename }}
              </Badge>
            </div>
            <span v-if="exporting" class="flex items-center gap-1 text-[11px] font-mono text-muted-foreground">
              <Loader2 class="w-3 h-3 animate-spin text-primary" />
              Đang tạo...
            </span>
          </div>

          <textarea
            readonly
            data-testid="export-servers-preview"
            :value="exportResult?.content || ''"
            rows="7"
            class="w-full rounded-lg bg-[#060A14] border border-border p-3 font-mono text-xs text-slate-200 outline-none resize-y"
          ></textarea>
        </div>
      </div>

      <DialogFooter class="pt-2 gap-2">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          class="cursor-pointer"
          @click="emit('update:open', false)"
        >
          Đóng
        </Button>
        <Button
          type="button"
          variant="outline"
          size="sm"
          data-testid="export-servers-copy-btn"
          :disabled="exporting || !exportResult"
          class="font-mono border-border hover:border-primary/40 cursor-pointer"
          @click="handleCopy"
        >
          <Copy class="w-3.5 h-3.5 mr-1.5" />
          Copy
        </Button>
        <Button
          type="button"
          size="sm"
          data-testid="export-servers-download-btn"
          :disabled="exporting || !exportResult"
          class="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
          @click="handleDownload"
        >
          <Download class="w-3.5 h-3.5 mr-1.5" />
          Tải file
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
