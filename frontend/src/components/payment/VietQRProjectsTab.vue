<script setup lang="ts">
import { ref } from "vue";
import {
  Plus,
  Pencil,
  Trash2,
  KeyRound,
  RefreshCw,
  Copy,
  Check,
  Eye,
  EyeOff,
  Webhook,
  ShieldCheck,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { PasswordInput } from "@/components/ui/input";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  CreateVietQRProject,
  UpdateVietQRProject,
  DeleteVietQRProject,
  RotateVietQRProjectCredentials,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type { VietQRBankInfo, VietQRProject } from "../../../bindings/devtool/internal/domain/models";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const props = defineProps<{
  projects: VietQRProject[];
  banks: VietQRBankInfo[];
  serverBaseUrl: string;
}>();

const emit = defineEmits<{
  (e: "changed"): void;
}>();

const { recordAuditLog } = useWorkspaceStore();

const modalOpen = ref(false);
const saving = ref(false);
const editingId = ref<string>("");
const revealedPasswords = ref<Record<string, boolean>>({});
const copiedKey = ref<string | null>(null);
const busyId = ref<string | null>(null);

const form = ref({
  name: "",
  description: "",
  vietqr_username: "",
  vietqr_password: "",
  token_ttl_seconds: 300,
  callback_base_url: "http://127.0.0.1:8080",
  callback_token_path: "/api/token_generate",
  callback_sync_path: "/bank/api/transaction-sync",
  callback_username: "",
  callback_password: "",
  default_bank_code: "MB",
  default_bank_account: "0852240768",
  default_account_name: "DEVTOOL LOCAL MERCHANT",
  enabled: true,
});

function openCreateModal() {
  editingId.value = "";
  form.value = {
    name: "",
    description: "",
    vietqr_username: "",
    vietqr_password: "",
    token_ttl_seconds: 300,
    callback_base_url: "http://127.0.0.1:8080",
    callback_token_path: "/api/token_generate",
    callback_sync_path: "/bank/api/transaction-sync",
    callback_username: "",
    callback_password: "",
    default_bank_code: "MB",
    default_bank_account: "0852240768",
    default_account_name: "DEVTOOL LOCAL MERCHANT",
    enabled: true,
  };
  modalOpen.value = true;
}

function openEditModal(p: VietQRProject) {
  editingId.value = p.id;
  form.value = {
    name: p.name,
    description: p.description,
    vietqr_username: p.vietqr_username,
    vietqr_password: p.vietqr_password,
    token_ttl_seconds: p.token_ttl_seconds || 300,
    callback_base_url: p.callback_base_url,
    callback_token_path: p.callback_token_path || "/api/token_generate",
    callback_sync_path: p.callback_sync_path || "/bank/api/transaction-sync",
    callback_username: p.callback_username,
    callback_password: p.callback_password,
    default_bank_code: p.default_bank_code || "MB",
    default_bank_account: p.default_bank_account || "0852240768",
    default_account_name: p.default_account_name || "DEVTOOL LOCAL MERCHANT",
    enabled: p.enabled,
  };
  modalOpen.value = true;
}

async function copyText(id: string, text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text);
    copiedKey.value = id;
    setTimeout(() => {
      if (copiedKey.value === id) copiedKey.value = null;
    }, 1400);
    toast.success(`Đã copy ${label}`);
  } catch {
    toast.error("Không thể truy cập clipboard");
  }
}

function encodeBasicAuth(user: string, pass: string): string {
  return `Basic ${btoa(`${user}:${pass}`)}`;
}

function buildEnvSnippet(p: VietQRProject): string {
  return [
    `VIETQR_BASE_URL=${props.serverBaseUrl}`,
    `VIETQR_TOKEN_URL=${props.serverBaseUrl}/vqr/api/token_generate`,
    `VIETQR_QR_URL=${props.serverBaseUrl}/vqr/api/qr/generate-customer`,
    `VIETQR_TEST_CALLBACK_URL=${props.serverBaseUrl}/vqr/bank/api/test/transaction-callback`,
    `VIETQR_USERNAME=${p.vietqr_username}`,
    `VIETQR_PASSWORD=${p.vietqr_password}`,
    `VIETQR_CALLBACK_USERNAME=${p.callback_username}`,
    `VIETQR_CALLBACK_PASSWORD=${p.callback_password}`,
  ].join("\n");
}

async function handleSaveProject() {
  if (!form.value.name.trim()) {
    toast.error("Tên dự án là bắt buộc");
    return;
  }
  saving.value = true;
  try {
    if (editingId.value) {
      const updated = await UpdateVietQRProject({
        id: editingId.value,
        name: form.value.name.trim(),
        description: form.value.description.trim(),
        token_ttl_seconds: Number(form.value.token_ttl_seconds) || 300,
        callback_base_url: form.value.callback_base_url.trim(),
        callback_token_path: form.value.callback_token_path.trim(),
        callback_sync_path: form.value.callback_sync_path.trim(),
        callback_username: form.value.callback_username.trim(),
        callback_password: form.value.callback_password,
        default_bank_code: form.value.default_bank_code,
        default_bank_account: form.value.default_bank_account.trim(),
        default_account_name: form.value.default_account_name.trim(),
        enabled: form.value.enabled,
      });
      toast.success(`Đã cập nhật dự án "${updated?.name || form.value.name}"`);
    } else {
      const created = await CreateVietQRProject({
        name: form.value.name.trim(),
        description: form.value.description.trim(),
        vietqr_username: form.value.vietqr_username.trim(),
        vietqr_password: form.value.vietqr_password,
        token_ttl_seconds: Number(form.value.token_ttl_seconds) || 300,
        callback_base_url: form.value.callback_base_url.trim(),
        callback_token_path: form.value.callback_token_path.trim(),
        callback_sync_path: form.value.callback_sync_path.trim(),
        callback_username: form.value.callback_username.trim(),
        callback_password: form.value.callback_password,
        default_bank_code: form.value.default_bank_code,
        default_bank_account: form.value.default_bank_account.trim(),
        default_account_name: form.value.default_account_name.trim(),
        enabled: form.value.enabled,
      });
      toast.success(`Đã tạo dự án "${created?.name || form.value.name}"`);
      recordAuditLog({
        category: "service",
        severity: "success",
        action: "vietqr.project_create",
        target: created?.name || form.value.name,
        summary: `Created VietQR sandbox project (${created?.vietqr_username || ""})`,
      });
    }
    modalOpen.value = false;
    emit("changed");
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Lưu dự án thất bại");
  } finally {
    saving.value = false;
  }
}

async function handleRotateCredentials(p: VietQRProject) {
  busyId.value = p.id;
  try {
    const updated = await RotateVietQRProjectCredentials(p.id);
    if (updated) {
      revealedPasswords.value[p.id] = true;
      toast.success(`Đã cấp lại credentials mới cho "${updated.name}"`);
      recordAuditLog({
        category: "service",
        severity: "warn",
        action: "vietqr.project_rotate_creds",
        target: updated.name,
        summary: `Rotated VietQR API credentials (${updated.vietqr_username})`,
      });
    }
    emit("changed");
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Không thể rotate credentials");
  } finally {
    busyId.value = null;
  }
}

async function handleToggleEnabled(p: VietQRProject, nextVal: boolean) {
  busyId.value = p.id;
  try {
    await UpdateVietQRProject({
      id: p.id,
      name: p.name,
      description: p.description,
      token_ttl_seconds: p.token_ttl_seconds,
      callback_base_url: p.callback_base_url,
      callback_token_path: p.callback_token_path,
      callback_sync_path: p.callback_sync_path,
      callback_username: p.callback_username,
      callback_password: p.callback_password,
      default_bank_code: p.default_bank_code,
      default_bank_account: p.default_bank_account,
      default_account_name: p.default_account_name,
      enabled: nextVal,
    });
    toast.success(`${nextVal ? "Đã bật" : "Đã tắt"} dự án "${p.name}"`);
    emit("changed");
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Cập nhật trạng thái thất bại");
  } finally {
    busyId.value = null;
  }
}

async function handleDeleteProject(p: VietQRProject) {
  busyId.value = p.id;
  try {
    await DeleteVietQRProject(p.id);
    toast.success(`Đã xoá dự án "${p.name}"`);
    emit("changed");
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Xoá dự án thất bại");
  } finally {
    busyId.value = null;
  }
}
</script>

<template>
  <div data-testid="vietqr-projects-tab" class="flex-1 min-h-0 flex flex-col gap-3 overflow-y-auto pr-1">
    <div class="flex items-center justify-between gap-3 bg-[#0B1120] border border-border rounded-xl px-4 py-3 shrink-0">
      <div>
        <h3 class="text-xs font-bold uppercase tracking-wider text-foreground flex items-center gap-2">
          <KeyRound class="w-4 h-4 text-primary" />
          Projects &amp; Credentials Vault
        </h3>
        <p class="text-[11px] font-mono text-muted-foreground mt-0.5">
          Mỗi dự án có cặp Username/Password Basic Auth + JWT Secret riêng và Callback URL trỏ về app local của bạn.
        </p>
      </div>
      <Button
        type="button"
        size="sm"
        data-testid="vietqr-new-project-btn"
        class="h-8 px-3 text-xs font-semibold bg-primary text-primary-foreground cursor-pointer shrink-0"
        @click="openCreateModal"
      >
        <Plus class="w-3.5 h-3.5 mr-1" />
        New Project
      </Button>
    </div>

    <div
      v-if="props.projects.length === 0"
      class="rounded-xl border border-dashed border-border bg-[#0B1120]/60 p-10 text-center space-y-3"
    >
      <KeyRound class="w-7 h-7 text-primary mx-auto opacity-80" />
      <div class="space-y-1">
        <div class="text-sm font-semibold text-foreground">Chưa có dự án VietQR nào</div>
        <p class="text-xs text-muted-foreground max-w-md mx-auto">
          Tạo dự án mới để tự sinh cặp VietQR API Username/Password và cấu hình Callback URL nhận biến động số dư.
        </p>
      </div>
      <Button type="button" size="sm" @click="openCreateModal">
        <Plus class="w-3.5 h-3.5 mr-1" />
        Tạo Project đầu tiên
      </Button>
    </div>

    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-3 pb-4">
      <div
        v-for="proj in props.projects"
        :key="proj.id"
        :data-testid="`vietqr-project-card-${proj.id}`"
        class="rounded-xl border border-border bg-[#0B1120] p-4 space-y-3 flex flex-col"
      >
        <div class="flex items-start justify-between gap-2">
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-bold text-foreground truncate">{{ proj.name }}</span>
              <Badge
                variant="outline"
                :class="proj.enabled ? 'border-emerald-500/40 text-emerald-400 text-[10px]' : 'border-border text-muted-foreground text-[10px]'"
              >
                {{ proj.enabled ? "ACTIVE" : "DISABLED" }}
              </Badge>
            </div>
            <p v-if="proj.description" class="text-xs text-muted-foreground mt-0.5 truncate">
              {{ proj.description }}
            </p>
          </div>
          <div class="flex items-center gap-1.5 shrink-0">
            <Switch
              :model-value="proj.enabled"
              :disabled="busyId === proj.id"
              @update:model-value="(val) => handleToggleEnabled(proj, Boolean(val))"
            />
            <Button
              type="button"
              size="sm"
              variant="outline"
              :data-testid="`vietqr-edit-project-${proj.id}`"
              class="h-7 w-7 p-0 border-border cursor-pointer"
              @click="openEditModal(proj)"
            >
              <Pencil class="w-3.5 h-3.5" />
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              :data-testid="`vietqr-delete-project-${proj.id}`"
              class="h-7 w-7 p-0 text-muted-foreground hover:text-rose-400 cursor-pointer"
              @click="handleDeleteProject(proj)"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </Button>
          </div>
        </div>

        <!-- VietQR Server Credentials (App -> Local VietQR) -->
        <div class="rounded-lg bg-[#060A14] border border-border/80 p-3 space-y-2 text-[11px] font-mono">
          <div class="flex items-center justify-between text-primary font-semibold">
            <span class="flex items-center gap-1.5">
              <ShieldCheck class="w-3.5 h-3.5" />
              VietQR API Credentials (App gọi vào Emulator)
            </span>
            <Button
              type="button"
              size="sm"
              variant="outline"
              :data-testid="`vietqr-rotate-creds-${proj.id}`"
              :disabled="busyId === proj.id"
              class="h-6 px-2 text-[10px] border-amber-500/40 text-amber-300 hover:bg-amber-500/10 cursor-pointer"
              @click="handleRotateCredentials(proj)"
            >
              <RefreshCw class="w-3 h-3 mr-1" />
              Rotate
            </Button>
          </div>

          <div class="grid grid-cols-[90px_1fr_auto] items-center gap-2">
            <span class="text-muted-foreground">Username:</span>
            <span :data-testid="`vietqr-project-user-${proj.id}`" class="text-foreground truncate select-text">{{ proj.vietqr_username }}</span>
            <button
              type="button"
              class="text-muted-foreground hover:text-primary cursor-pointer"
              @click="copyText(`user-${proj.id}`, proj.vietqr_username, 'Username')"
            >
              <Check v-if="copiedKey === `user-${proj.id}`" class="w-3.5 h-3.5 text-emerald-400" />
              <Copy v-else class="w-3.5 h-3.5" />
            </button>

            <span class="text-muted-foreground">Password:</span>
            <span class="text-foreground truncate select-text">
              {{ revealedPasswords[proj.id] ? proj.vietqr_password : "••••••••••••••••" }}
            </span>
            <div class="flex items-center gap-1.5">
              <button
                type="button"
                class="text-muted-foreground hover:text-primary cursor-pointer"
                @click="revealedPasswords[proj.id] = !revealedPasswords[proj.id]"
              >
                <EyeOff v-if="revealedPasswords[proj.id]" class="w-3.5 h-3.5" />
                <Eye v-else class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                class="text-muted-foreground hover:text-primary cursor-pointer"
                @click="copyText(`pass-${proj.id}`, proj.vietqr_password, 'Password')"
              >
                <Check v-if="copiedKey === `pass-${proj.id}`" class="w-3.5 h-3.5 text-emerald-400" />
                <Copy v-else class="w-3.5 h-3.5" />
              </button>
            </div>

            <span class="text-muted-foreground">TTL / Bank:</span>
            <span class="text-muted-foreground truncate">
              {{ proj.token_ttl_seconds }}s • {{ proj.default_bank_code }} {{ proj.default_bank_account }}
            </span>
            <span></span>
          </div>
        </div>

        <!-- Merchant Callback Endpoint (Local VietQR -> Partner App) -->
        <div class="rounded-lg bg-[#060A14] border border-border/80 p-3 space-y-1.5 text-[11px] font-mono">
          <div class="text-emerald-400 font-semibold flex items-center gap-1.5">
            <Webhook class="w-3.5 h-3.5" />
            Merchant Callback Target (Emulator gọi về App)
          </div>
          <div class="text-foreground truncate">
            {{ proj.callback_base_url || "(Chưa cấu hình — Mark Paid sẽ bỏ qua Callback)" }}
          </div>
          <div v-if="proj.callback_base_url" class="text-muted-foreground truncate">
            Token: {{ proj.callback_token_path }} • Sync: {{ proj.callback_sync_path }}
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-1 mt-auto">
          <Button
            type="button"
            size="sm"
            variant="outline"
            class="h-7 px-2.5 text-[11px] font-mono border-border cursor-pointer"
            @click="copyText(`basic-${proj.id}`, encodeBasicAuth(proj.vietqr_username, proj.vietqr_password), 'Basic Auth Header')"
          >
            <Copy class="w-3 h-3 mr-1" />
            Copy Basic Auth
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            class="h-7 px-2.5 text-[11px] font-mono border-primary/40 text-primary cursor-pointer"
            @click="copyText(`env-${proj.id}`, buildEnvSnippet(proj), '.env snippet')"
          >
            <Copy class="w-3 h-3 mr-1" />
            Copy .env
          </Button>
        </div>
      </div>
    </div>

    <!-- Create / Edit Project Modal -->
    <Dialog v-model:open="modalOpen">
      <DialogContent class="bg-[#0B1120] border-border text-foreground sm:max-w-xl max-h-[88vh] flex flex-col">
        <DialogHeader>
          <DialogTitle class="text-sm font-bold">
            {{ editingId ? "Cập nhật VietQR Project" : "Tạo VietQR Project mới" }}
          </DialogTitle>
          <DialogDescription class="text-xs">
            Để trống Username / Password để DevTool tự sinh chuỗi bảo mật ngẫu nhiên.
          </DialogDescription>
        </DialogHeader>

        <form class="flex-1 min-h-0 overflow-y-auto space-y-3 pr-1" @submit.prevent="handleSaveProject">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <div class="sm:col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Tên Project *</label>
              <input
                v-model="form.name"
                data-testid="vietqr-project-name-input"
                placeholder="Shop App Local"
                required
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="sm:col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Mô tả</label>
              <input
                v-model="form.description"
                placeholder="Test tích hợp VietQR Callback"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>

            <template v-if="!editingId">
              <div class="space-y-1">
                <label class="text-[11px] font-mono text-muted-foreground">VietQR Username (tuỳ chọn)</label>
                <input
                  v-model="form.vietqr_username"
                  data-testid="vietqr-project-username-input"
                  placeholder="Tự sinh nếu để trống"
                  class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
                />
              </div>
              <div class="space-y-1">
                <label class="text-[11px] font-mono text-muted-foreground">VietQR Password (tuỳ chọn)</label>
                <PasswordInput
                  v-model="form.vietqr_password"
                  placeholder="Tự sinh nếu để trống"
                  class="h-8 bg-[#060A14] text-xs font-mono"
                />
              </div>
            </template>

            <div class="sm:col-span-2 pt-1 border-t border-border/60">
              <span class="text-[11px] font-mono font-semibold text-emerald-400">
                Callback Endpoint (Server app local của bạn nhận webhook từ VietQR)
              </span>
            </div>

            <div class="sm:col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Callback Base URL</label>
              <input
                v-model="form.callback_base_url"
                data-testid="vietqr-project-cb-url-input"
                placeholder="http://127.0.0.1:8080"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Get Token Path</label>
              <input
                v-model="form.callback_token_path"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Transaction Sync Path</label>
              <input
                v-model="form.callback_sync_path"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Callback Username (Basic Auth)</label>
              <input
                v-model="form.callback_username"
                data-testid="vietqr-project-cb-user-input"
                placeholder="partner_user"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Callback Password (Basic Auth)</label>
              <PasswordInput
                v-model="form.callback_password"
                data-testid="vietqr-project-cb-pass-input"
                placeholder="partner_pass"
                class="h-8 bg-[#060A14] text-xs font-mono"
              />
            </div>

            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Ngân hàng mặc định</label>
              <select
                v-model="form.default_bank_code"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              >
                <option v-for="b in props.banks" :key="b.code" :value="b.code">
                  {{ b.code }} — {{ b.short_name }}
                </option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Token TTL (giây)</label>
              <input
                v-model.number="form.token_ttl_seconds"
                type="number"
                min="30"
                max="86400"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">STK mặc định</label>
              <input
                v-model="form.default_bank_account"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Tên chủ TK mặc định</label>
              <input
                v-model="form.default_account_name"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
          </div>

          <DialogFooter class="pt-3">
            <Button type="button" size="sm" variant="ghost" @click="modalOpen = false">Huỷ</Button>
            <Button type="submit" size="sm" data-testid="vietqr-project-save-btn" :disabled="saving">
              {{ saving ? "Đang lưu..." : editingId ? "Lưu thay đổi" : "Tạo Project" }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>
