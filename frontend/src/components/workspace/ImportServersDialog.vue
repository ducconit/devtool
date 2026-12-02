<script setup lang="ts">
import { ref, computed, watch } from "vue";
import {
  Upload,
  FileText,
  Server,
  AlertTriangle,
  Check,
  Loader2,
  FolderUp,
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
import { Switch } from "@/components/ui/switch";
import {
  PreviewImportServers,
  ImportServers,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  ImportedServerCandidate,
  ServerImportResult,
  ServerItem,
} from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  (e: "update:open", value: boolean): void;
  (e: "imported", result: ServerImportResult): void;
}>();

const formatOptions = [
  { value: "auto", label: "Tự động nhận diện (Auto)" },
  { value: "ssh_config", label: "OpenSSH Config (.conf)" },
  { value: "csv", label: "CSV (.csv)" },
  { value: "json", label: "JSON (.json)" },
];

const formatLabels: Record<string, string> = {
  ssh_config: "OpenSSH Config",
  csv: "CSV",
  json: "JSON",
};

const samplePlaceholder = `# OpenSSH Config hoặc CSV / JSON
Host prod-web
  HostName 203.0.113.10
  User ubuntu
  Port 22
  IdentityFile ~/.ssh/id_ed25519`;

const fileInputRef = ref<HTMLInputElement | null>(null);
const selectedFormat = ref("auto");
const rawContent = ref("");
const fileName = ref("");
const skipDuplicates = ref(true);
const previewing = ref(false);
const importing = ref(false);
const errorMsg = ref("");
const detectedFormat = ref("");
const warnings = ref<string[]>([]);
const skippedCount = ref(0);
const candidates = ref<ImportedServerCandidate[]>([]);
const selectedIndices = ref<number[]>([]);

const selectedItemsCount = computed(() => selectedIndices.value.length);

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      selectedFormat.value = "auto";
      rawContent.value = "";
      fileName.value = "";
      skipDuplicates.value = true;
      previewing.value = false;
      importing.value = false;
      errorMsg.value = "";
      detectedFormat.value = "";
      warnings.value = [];
      skippedCount.value = 0;
      candidates.value = [];
      selectedIndices.value = [];
    }
  },
);

function triggerFilePicker() {
  fileInputRef.value?.click();
}

async function handleFileSelected(ev: Event) {
  const input = ev.target as HTMLInputElement | null;
  const file = input?.files?.[0];
  if (!file) return;
  try {
    fileName.value = file.name;
    rawContent.value = await file.text();
    errorMsg.value = "";
    await handlePreview();
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : "Không thể đọc file vừa chọn";
  } finally {
    if (input) input.value = "";
  }
}

function isSelected(idx: number): boolean {
  return selectedIndices.value.includes(idx);
}

function toggleCandidate(idx: number) {
  if (isSelected(idx)) {
    selectedIndices.value = selectedIndices.value.filter((i) => i !== idx);
  } else {
    selectedIndices.value = [...selectedIndices.value, idx];
  }
}

function selectAllNew() {
  selectedIndices.value = candidates.value
    .map((c, idx) => (!c.already_exists ? idx : -1))
    .filter((idx) => idx >= 0);
}

function clearSelection() {
  selectedIndices.value = [];
}

async function handlePreview() {
  if (!rawContent.value.trim()) {
    errorMsg.value = "Vui lòng chọn file hoặc dán nội dung OpenSSH Config / CSV / JSON.";
    return;
  }
  previewing.value = true;
  errorMsg.value = "";
  try {
    const res = await PreviewImportServers({
      format: selectedFormat.value,
      content: rawContent.value,
    });
    const list = Array.isArray(res?.candidates) ? res.candidates : [];
    detectedFormat.value = res?.detected_format || selectedFormat.value;
    warnings.value = Array.isArray(res?.warnings) ? res.warnings : [];
    skippedCount.value = res?.skipped_count ?? 0;
    candidates.value = list;
    selectedIndices.value = list
      .map((c, idx) => (!c.already_exists ? idx : -1))
      .filter((idx) => idx >= 0);

    if (list.length === 0) {
      errorMsg.value = "Không tìm thấy SSH host hợp lệ trong nội dung này.";
    }
  } catch (err) {
    errorMsg.value = err instanceof Error ? err.message : "Không thể phân tích dữ liệu import";
    candidates.value = [];
    selectedIndices.value = [];
  } finally {
    previewing.value = false;
  }
}

async function handleConfirmImport() {
  const chosen = selectedIndices.value
    .map((idx) => candidates.value[idx])
    .filter((c): c is ImportedServerCandidate => Boolean(c));

  if (chosen.length === 0) {
    errorMsg.value = "Vui lòng chọn ít nhất 1 SSH host để import.";
    return;
  }

  importing.value = true;
  errorMsg.value = "";
  try {
    const now = new Date().toISOString();
    const items: ServerItem[] = chosen.map((c) => {
      const authType = c.auth_type || "ssh_key";
      return {
        id: "",
        name: c.name,
        host: c.host,
        port: Number(c.port) || 22,
        user: c.user || "root",
        auth_type: authType,
        key_path: authType === "ssh_key" ? c.key_path || "" : "",
        has_password: false,
        status: "unknown",
        tags: c.tags || "",
        created_at: now,
        updated_at: now,
      };
    });

    const result = await ImportServers({
      items,
      skip_duplicates: skipDuplicates.value,
    });
    emit("imported", result);
    emit("update:open", false);
  } catch (err) {
    const msg = err instanceof Error ? err.message : "Import SSH hosts thất bại";
    errorMsg.value = msg;
    toast.error(msg);
  } finally {
    importing.value = false;
  }
}
</script>

<template>
  <Dialog :open="props.open" @update:open="(v) => emit('update:open', v)">
    <DialogContent
      data-testid="import-servers-dialog"
      class="sm:max-w-[680px] max-h-[88vh] overflow-y-auto bg-card border-border text-foreground"
    >
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2 text-base">
          <Upload class="w-4 h-4 text-primary" />
          Import SSH / VPS
        </DialogTitle>
        <DialogDescription class="text-xs text-muted-foreground">
          Hỗ trợ file hoặc nội dung chuẩn <strong>OpenSSH Config</strong>, <strong>CSV</strong> và <strong>JSON</strong>. Mật khẩu plaintext sẽ không bao giờ được lưu.
        </DialogDescription>
      </DialogHeader>

      <div class="space-y-4 py-1">
        <!-- Format Selector + File Picker -->
        <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-end">
          <div class="sm:col-span-7 space-y-1.5">
            <Label class="text-xs font-mono text-muted-foreground">Định dạng nguồn</Label>
            <Select v-model="selectedFormat">
              <SelectTrigger data-testid="import-servers-format-select" class="w-full h-8 text-xs font-mono bg-[#060A14]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="opt in formatOptions" :key="opt.value" :value="opt.value" class="text-xs font-mono">
                  {{ opt.label }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="sm:col-span-5 flex items-center justify-end gap-2">
            <input
              ref="fileInputRef"
              type="file"
              data-testid="import-servers-file-input"
              class="hidden"
              accept=".conf,.config,.csv,.json,.txt,*"
              @change="handleFileSelected"
            />
            <Button
              type="button"
              size="sm"
              variant="outline"
              class="w-full h-8 text-xs font-mono border-primary/40 text-primary hover:bg-primary/10 cursor-pointer"
              @click="triggerFilePicker"
            >
              <FolderUp class="w-3.5 h-3.5 mr-1.5" />
              <span class="truncate">{{ fileName || "Chọn file..." }}</span>
            </Button>
          </div>
        </div>

        <!-- Paste Textarea -->
        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <Label for="ssh-import-content" class="text-xs font-mono text-foreground flex items-center gap-1.5">
              <FileText class="w-3.5 h-3.5 text-primary" />
              Nội dung OpenSSH Config / CSV / JSON
            </Label>
            <Button
              type="button"
              size="sm"
              variant="outline"
              data-testid="import-servers-preview-btn"
              :disabled="previewing || !rawContent.trim()"
              class="h-7 px-2.5 text-[11px] font-mono border-border hover:border-primary/50 hover:text-primary cursor-pointer"
              @click="handlePreview"
            >
              <Loader2 v-if="previewing" class="w-3 h-3 mr-1 animate-spin" />
              Phân tích &amp; Xem trước
            </Button>
          </div>

          <textarea
            id="ssh-import-content"
            v-model="rawContent"
            data-testid="import-servers-textarea"
            rows="6"
            :placeholder="samplePlaceholder"
            class="w-full rounded-lg bg-[#060A14] border border-border focus:border-primary/50 p-3 font-mono text-xs text-slate-200 placeholder:text-muted-foreground/50 outline-none resize-y"
          ></textarea>
        </div>

        <p v-if="errorMsg" data-testid="import-servers-error" class="text-xs font-mono text-destructive">
          {{ errorMsg }}
        </p>

        <!-- Parsed Preview List -->
        <div
          v-if="candidates.length > 0"
          data-testid="import-servers-preview-list"
          class="rounded-xl border border-border bg-[#060A14]/80 p-3 space-y-3"
        >
          <div class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-border/70">
            <div class="flex flex-wrap items-center gap-2">
              <Badge variant="outline" class="font-mono text-[10px] border-primary/40 bg-primary/10 text-primary">
                {{ formatLabels[detectedFormat] || detectedFormat }}
              </Badge>
              <span class="text-xs font-mono text-slate-300">
                Tìm thấy <strong>{{ candidates.length }}</strong> SSH hosts
              </span>
              <span v-if="skippedCount > 0" class="text-[11px] font-mono text-muted-foreground">
                ({{ skippedCount }} dòng bỏ qua)
              </span>
            </div>

            <div class="flex items-center gap-2 text-[11px] font-mono">
              <button type="button" class="text-primary hover:underline cursor-pointer" @click="selectAllNew">
                Chọn host mới
              </button>
              <span class="text-border">|</span>
              <button type="button" class="text-muted-foreground hover:text-foreground cursor-pointer" @click="clearSelection">
                Bỏ chọn hết
              </button>
            </div>
          </div>

          <div v-if="warnings.length > 0" class="rounded-lg bg-amber-500/10 border border-amber-500/30 p-2.5 space-y-1">
            <div class="flex items-center gap-1.5 text-[11px] font-mono font-semibold text-amber-300">
              <AlertTriangle class="w-3.5 h-3.5 shrink-0" />
              <span>Cảnh báo phân tích ({{ warnings.length }})</span>
            </div>
            <p v-for="(w, wi) in warnings.slice(0, 4)" :key="wi" class="text-[11px] font-mono text-amber-200/80 pl-5">
              {{ w }}
            </p>
          </div>

          <div class="max-h-56 overflow-y-auto space-y-1.5 pr-1">
            <button
              v-for="(cand, idx) in candidates"
              :key="`${cand.host}-${cand.port}-${cand.user}-${idx}`"
              type="button"
              :data-testid="`import-candidate-row-${idx}`"
              :class="[
                'w-full text-left p-2.5 rounded-lg border flex items-center justify-between gap-3 transition-colors cursor-pointer',
                isSelected(idx)
                  ? 'border-primary/50 bg-primary/10'
                  : 'border-border/70 bg-card/40 hover:border-border'
              ]"
              @click="toggleCandidate(idx)"
            >
              <div class="flex items-center gap-2.5 min-w-0">
                <div
                  :class="[
                    'w-4 h-4 rounded border flex items-center justify-center shrink-0',
                    isSelected(idx) ? 'bg-primary border-primary text-primary-foreground' : 'border-border bg-[#060A14]'
                  ]"
                >
                  <Check v-if="isSelected(idx)" class="w-3 h-3" />
                </div>

                <Server class="w-3.5 h-3.5 text-primary shrink-0" />

                <div class="min-w-0 space-y-0.5">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="text-xs font-semibold text-foreground truncate">{{ cand.name }}</span>
                    <Badge variant="outline" class="font-mono text-[9px] border-border text-primary">
                      {{ cand.auth_type }}
                    </Badge>
                    <Badge
                      v-if="cand.already_exists"
                      data-testid="import-candidate-duplicate-badge"
                      variant="outline"
                      class="font-mono text-[9px] border-amber-500/40 bg-amber-500/10 text-amber-300"
                    >
                      Đã tồn tại
                    </Badge>
                  </div>
                  <div class="font-mono text-[11px] text-muted-foreground truncate">
                    {{ cand.user }}@{{ cand.host }}:{{ cand.port }}
                    <span v-if="cand.key_path"> • {{ cand.key_path }}</span>
                  </div>
                </div>
              </div>

              <div v-if="cand.tags" class="hidden sm:flex flex-wrap gap-1 justify-end max-w-[180px] shrink-0">
                <span
                  v-for="tag in cand.tags.split(',').map((t) => t.trim()).filter(Boolean).slice(0, 3)"
                  :key="tag"
                  class="px-1.5 py-0.5 rounded bg-secondary/80 border border-border font-mono text-[9px] text-slate-300"
                >
                  {{ tag }}
                </span>
              </div>
            </button>
          </div>

          <label class="flex items-center justify-between gap-2 pt-2 border-t border-border/70 text-xs cursor-pointer">
            <span class="font-mono text-muted-foreground">Bỏ qua các host đã tồn tại (trùng user@host:port)</span>
            <Switch v-model="skipDuplicates" data-testid="import-skip-duplicates-switch" />
          </label>
        </div>
      </div>

      <DialogFooter class="pt-2">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          class="cursor-pointer"
          @click="emit('update:open', false)"
        >
          Hủy
        </Button>
        <Button
          type="button"
          size="sm"
          data-testid="import-servers-confirm-btn"
          :disabled="importing || selectedItemsCount === 0"
          class="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
          @click="handleConfirmImport"
        >
          <Loader2 v-if="importing" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
          <span>Import ({{ selectedItemsCount }})</span>
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
