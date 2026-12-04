<script setup lang="ts">
import { ref, computed, watch } from "vue";
import {
  CheckCircle2,
  RotateCw,
  Search,
  Plus,
  Eye,
  Trash2,
  Ban,
  ChevronLeft,
  ChevronRight,
  Copy,
  Check,
  QrCode,
  ExternalLink,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  ListVietQRTransactions,
  CreateVietQRManualTransaction,
  MarkVietQRTransactionPaid,
  RetryVietQRTransactionCallback,
  CancelVietQRTransaction,
  DeleteVietQRTransaction,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  VietQRBankInfo,
  VietQRProject,
  VietQRTransaction,
  VietQRTransactionStats,
} from "../../../bindings/devtool/internal/domain/models";
import { useWorkspaceStore } from "@/composables/useWorkspaceStore";

const props = defineProps<{
  projects: VietQRProject[];
  banks: VietQRBankInfo[];
  refreshSignal: number;
}>();

const emit = defineEmits<{
  (e: "stats-updated", stats: VietQRTransactionStats): void;
}>();

const { recordAuditLog } = useWorkspaceStore();

const items = ref<VietQRTransaction[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const totalPages = ref(1);
const loading = ref(false);
const busyTxId = ref<string | null>(null);

const filterProjectId = ref("");
const filterStatus = ref("");
const filterCallbackStatus = ref("");
const searchQuery = ref("");
let searchTimer: ReturnType<typeof setTimeout> | null = null;

// Create manual TX dialog
const createOpen = ref(false);
const creating = ref(false);
const createForm = ref({
  project_id: "",
  bank_code: "MB",
  bank_account: "0852240768",
  user_bank_name: "DEVTOOL LOCAL MERCHANT",
  amount: 150000,
  content: "",
  order_id: "",
  qr_type: 0,
});

// Inspect dialog
const inspectTx = ref<VietQRTransaction | null>(null);
const copiedField = ref<string | null>(null);

const projectNameMap = computed(() => {
  const m = new Map<string, string>();
  for (const p of props.projects) {
    m.set(p.id, p.name);
  }
  return m;
});

function formatVND(val: number): string {
  return new Intl.NumberFormat("vi-VN").format(val || 0) + " ₫";
}

function formatDateTime(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString("vi-VN", {
    hour12: false,
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

async function copyText(label: string, value: string) {
  if (!value) return;
  try {
    await navigator.clipboard.writeText(value);
    copiedField.value = label;
    setTimeout(() => {
      if (copiedField.value === label) copiedField.value = null;
    }, 1400);
    toast.success(`Đã copy ${label}`);
  } catch {
    toast.error("Không thể truy cập clipboard");
  }
}

async function fetchTransactions() {
  loading.value = true;
  try {
    const res = await ListVietQRTransactions({
      project_id: filterProjectId.value,
      status: filterStatus.value,
      callback_status: filterCallbackStatus.value,
      search: searchQuery.value.trim(),
      page: page.value,
      page_size: pageSize.value,
    });
    items.value = Array.isArray(res?.items) ? res.items : [];
    total.value = Number(res?.total ?? 0);
    page.value = Number(res?.page ?? 1);
    totalPages.value = Math.max(1, Number(res?.total_pages ?? 1));
    if (res?.stats) {
      emit("stats-updated", res.stats);
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Không tải được danh sách giao dịch");
  } finally {
    loading.value = false;
  }
}

function onSearchInput() {
  if (searchTimer) clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    page.value = 1;
    void fetchTransactions();
  }, 220);
}

function onFilterChange() {
  page.value = 1;
  void fetchTransactions();
}

function goToPage(nextPage: number) {
  if (nextPage < 1 || nextPage > totalPages.value || nextPage === page.value) return;
  page.value = nextPage;
  void fetchTransactions();
}

function openCreateDialog() {
  const firstProj = props.projects.find((p) => p.id === filterProjectId.value) ?? props.projects[0];
  const suffix = Math.random().toString(36).slice(2, 6).toUpperCase();
  createForm.value = {
    project_id: firstProj?.id ?? "",
    bank_code: firstProj?.default_bank_code || "MB",
    bank_account: firstProj?.default_bank_account || "0852240768",
    user_bank_name: firstProj?.default_account_name || "DEVTOOL LOCAL MERCHANT",
    amount: 150000,
    content: `DH${suffix}`,
    order_id: `ORD${suffix}`,
    qr_type: 0,
  };
  createOpen.value = true;
}

async function handleCreateManualTx() {
  if (!createForm.value.project_id) {
    toast.error("Hãy tạo hoặc chọn Project trước");
    return;
  }
  creating.value = true;
  try {
    const created = await CreateVietQRManualTransaction({
      project_id: createForm.value.project_id,
      bank_code: createForm.value.bank_code,
      bank_account: createForm.value.bank_account,
      user_bank_name: createForm.value.user_bank_name,
      amount: Number(createForm.value.amount) || 0,
      content: createForm.value.content,
      order_id: createForm.value.order_id,
      qr_type: Number(createForm.value.qr_type) || 0,
      trans_type: "C",
    });
    if (created) {
      toast.success(`Đã tạo giao dịch ${created.order_id || created.id}`);
      recordAuditLog({
        category: "service",
        severity: "info",
        action: "vietqr.tx_create",
        target: created.order_id || created.id,
        summary: `Created test VietQR TX (${formatVND(created.amount)})`,
      });
    }
    createOpen.value = false;
    page.value = 1;
    await fetchTransactions();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Tạo giao dịch thất bại");
  } finally {
    creating.value = false;
  }
}

async function handleMarkPaid(tx: VietQRTransaction, triggerCallback = true) {
  busyTxId.value = tx.id;
  try {
    const updated = await MarkVietQRTransactionPaid(tx.id, triggerCallback);
    if (updated) {
      if (inspectTx.value?.id === updated.id) inspectTx.value = updated;
      if (updated.callback_status === "SUCCESS") {
        toast.success(`Đã thanh toán & gửi Callback thành công (${updated.order_id || updated.id})`);
      } else if (updated.callback_status === "FAILED") {
        toast.warning(`Đã đánh dấu PAID nhưng Callback lỗi: ${updated.last_callback_error || "HTTP error"}`);
      } else {
        toast.success(`Đã đánh dấu PAID (${updated.order_id || updated.id})`);
      }
      recordAuditLog({
        category: "service",
        severity: updated.callback_status === "FAILED" ? "warn" : "success",
        action: "vietqr.tx_mark_paid",
        target: updated.order_id || updated.id,
        summary: `Marked PAID (${formatVND(updated.amount)}) • Callback: ${updated.callback_status}`,
      });
    }
    await fetchTransactions();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Không thể đánh dấu đã thanh toán");
  } finally {
    busyTxId.value = null;
  }
}

async function handleRetryCallback(tx: VietQRTransaction) {
  busyTxId.value = tx.id;
  try {
    const updated = await RetryVietQRTransactionCallback(tx.id);
    if (updated) {
      if (inspectTx.value?.id === updated.id) inspectTx.value = updated;
      if (updated.callback_status === "SUCCESS") {
        toast.success(`Retry Callback thành công (attempt #${updated.callback_attempts})`);
      } else {
        toast.warning(`Retry Callback: ${updated.callback_status} — ${updated.last_callback_error || ""}`);
      }
    }
    await fetchTransactions();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Retry Callback thất bại");
  } finally {
    busyTxId.value = null;
  }
}

async function handleCancel(tx: VietQRTransaction) {
  busyTxId.value = tx.id;
  try {
    await CancelVietQRTransaction(tx.id);
    toast.info(`Đã huỷ giao dịch ${tx.order_id || tx.id}`);
    await fetchTransactions();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Không thể huỷ giao dịch");
  } finally {
    busyTxId.value = null;
  }
}

async function handleDelete(tx: VietQRTransaction) {
  busyTxId.value = tx.id;
  try {
    await DeleteVietQRTransaction(tx.id);
    if (inspectTx.value?.id === tx.id) inspectTx.value = null;
    toast.success("Đã xoá giao dịch");
    await fetchTransactions();
  } catch (err) {
    toast.error(err instanceof Error ? err.message : "Xoá giao dịch thất bại");
  } finally {
    busyTxId.value = null;
  }
}

watch(
  () => props.refreshSignal,
  () => {
    void fetchTransactions();
  },
  { immediate: true },
);
</script>

<template>
  <div data-testid="vietqr-transactions-tab" class="flex-1 min-h-0 flex flex-col gap-3">
    <!-- Filter & Search Bar -->
    <div class="flex flex-wrap items-center gap-2 bg-[#0B1120] border border-border rounded-xl p-3 shrink-0">
      <div class="relative flex-1 min-w-[200px]">
        <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2" />
        <input
          v-model="searchQuery"
          data-testid="vietqr-tx-search-input"
          type="text"
          placeholder="Tìm theo Order ID, nội dung CK, STK, mã tham chiếu..."
          class="w-full h-8 pl-8 pr-3 rounded-md bg-[#060A14] border border-border text-xs font-mono text-foreground outline-none focus:border-primary/60"
          @input="onSearchInput"
        />
      </div>

      <select
        v-model="filterProjectId"
        data-testid="vietqr-tx-filter-project"
        class="h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono text-foreground outline-none focus:border-primary/60"
        @change="onFilterChange"
      >
        <option value="">All Projects</option>
        <option v-for="p in props.projects" :key="p.id" :value="p.id">{{ p.name }}</option>
      </select>

      <select
        v-model="filterStatus"
        data-testid="vietqr-tx-filter-status"
        class="h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono text-foreground outline-none focus:border-primary/60"
        @change="onFilterChange"
      >
        <option value="">Status: ALL</option>
        <option value="PENDING">PENDING</option>
        <option value="PAID">PAID</option>
        <option value="CANCELLED">CANCELLED</option>
      </select>

      <select
        v-model="filterCallbackStatus"
        data-testid="vietqr-tx-filter-callback"
        class="h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono text-foreground outline-none focus:border-primary/60"
        @change="onFilterChange"
      >
        <option value="">Callback: ALL</option>
        <option value="SUCCESS">SUCCESS</option>
        <option value="FAILED">FAILED</option>
        <option value="NONE">NONE</option>
        <option value="SKIPPED">SKIPPED</option>
      </select>

      <select
        v-model.number="pageSize"
        data-testid="vietqr-tx-page-size"
        class="h-8 px-2 rounded-md bg-[#060A14] border border-border text-xs font-mono text-foreground outline-none focus:border-primary/60"
        @change="onFilterChange"
      >
        <option :value="10">10 / trang</option>
        <option :value="20">20 / trang</option>
        <option :value="50">50 / trang</option>
      </select>

      <Button
        type="button"
        size="sm"
        variant="outline"
        class="h-8 px-2.5 text-xs font-mono border-border cursor-pointer"
        :disabled="loading"
        @click="fetchTransactions"
      >
        <RotateCw :class="['w-3.5 h-3.5', loading && 'animate-spin']" />
      </Button>

      <Button
        type="button"
        size="sm"
        data-testid="vietqr-create-tx-btn"
        :disabled="props.projects.length === 0"
        class="h-8 px-3 text-xs font-semibold bg-primary text-primary-foreground cursor-pointer"
        @click="openCreateDialog"
      >
        <Plus class="w-3.5 h-3.5 mr-1" />
        Create Test TX
      </Button>
    </div>

    <!-- Transactions Table -->
    <div class="flex-1 min-h-0 rounded-xl border border-border bg-[#0B1120] overflow-hidden flex flex-col">
      <div class="flex-1 min-h-0 overflow-auto">
        <table class="w-full text-left border-collapse text-xs">
          <thead class="sticky top-0 bg-[#060A14] border-b border-border text-[11px] font-mono uppercase text-muted-foreground z-10">
            <tr>
              <th class="px-3 py-2.5">Order / Content</th>
              <th class="px-3 py-2.5">Project</th>
              <th class="px-3 py-2.5">Bank / Account</th>
              <th class="px-3 py-2.5 text-right">Amount</th>
              <th class="px-3 py-2.5">Status</th>
              <th class="px-3 py-2.5">Callback</th>
              <th class="px-3 py-2.5">Time</th>
              <th class="px-3 py-2.5 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border/60">
            <tr v-if="items.length === 0">
              <td colspan="8" class="px-4 py-12 text-center text-muted-foreground font-mono text-xs">
                {{ props.projects.length === 0
                  ? "Chưa có VietQR Project nào. Hãy tạo Project ở tab Projects & Credentials trước."
                  : "Chưa có giao dịch nào khớp bộ lọc." }}
              </td>
            </tr>
            <tr
              v-for="tx in items"
              :key="tx.id"
              :data-testid="`vietqr-tx-row-${tx.id}`"
              class="hover:bg-white/[0.02] transition-colors"
            >
              <td class="px-3 py-2.5 max-w-[230px]">
                <div class="font-mono font-semibold text-foreground truncate">
                  {{ tx.order_id || tx.id }}
                </div>
                <div class="font-mono text-[11px] text-primary truncate">{{ tx.content }}</div>
              </td>
              <td class="px-3 py-2.5 font-mono text-[11px] text-muted-foreground">
                {{ projectNameMap.get(tx.project_id) || tx.project_id }}
              </td>
              <td class="px-3 py-2.5 font-mono text-[11px]">
                <div class="text-foreground">{{ tx.bank_code }} • {{ tx.bank_account }}</div>
                <div class="text-muted-foreground truncate max-w-[170px]">{{ tx.user_bank_name }}</div>
              </td>
              <td class="px-3 py-2.5 text-right font-mono font-semibold tabular-nums text-foreground">
                {{ formatVND(tx.amount) }}
              </td>
              <td class="px-3 py-2.5">
                <Badge
                  variant="outline"
                  :class="[
                    'font-mono text-[10px]',
                    tx.status === 'PAID'
                      ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-400'
                      : tx.status === 'PENDING'
                        ? 'border-amber-500/40 bg-amber-500/10 text-amber-300'
                        : 'border-slate-600 bg-slate-800/60 text-slate-400'
                  ]"
                >
                  {{ tx.status }}
                </Badge>
              </td>
              <td class="px-3 py-2.5">
                <Badge
                  variant="outline"
                  :class="[
                    'font-mono text-[10px]',
                    tx.callback_status === 'SUCCESS'
                      ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-400'
                      : tx.callback_status === 'FAILED'
                        ? 'border-rose-500/40 bg-rose-500/10 text-rose-300'
                        : 'border-border text-muted-foreground'
                  ]"
                >
                  {{ tx.callback_status }}{{ tx.callback_attempts > 0 ? ` (#${tx.callback_attempts})` : "" }}
                </Badge>
              </td>
              <td class="px-3 py-2.5 font-mono text-[11px] text-muted-foreground whitespace-nowrap">
                {{ formatDateTime(tx.paid_at || tx.created_at) }}
              </td>
              <td class="px-3 py-2.5 text-right">
                <div class="inline-flex items-center justify-end gap-1">
                  <Button
                    v-if="tx.status === 'PENDING'"
                    type="button"
                    size="sm"
                    :data-testid="`vietqr-mark-paid-${tx.id}`"
                    :disabled="busyTxId === tx.id"
                    title="Đánh dấu đã thanh toán & gửi Callback"
                    class="h-7 px-2 text-[11px] font-mono bg-emerald-600 hover:bg-emerald-500 text-white cursor-pointer"
                    @click="handleMarkPaid(tx, true)"
                  >
                    <CheckCircle2 class="w-3 h-3 mr-1" />
                    Mark Paid
                  </Button>
                  <Button
                    v-if="tx.status === 'PAID'"
                    type="button"
                    size="sm"
                    variant="outline"
                    :data-testid="`vietqr-retry-cb-${tx.id}`"
                    :disabled="busyTxId === tx.id"
                    title="Gửi lại Transaction Sync Callback"
                    class="h-7 px-2 text-[11px] font-mono border-primary/40 text-primary hover:bg-primary/10 cursor-pointer"
                    @click="handleRetryCallback(tx)"
                  >
                    <RotateCw class="w-3 h-3 mr-1" />
                    Retry CB
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    :data-testid="`vietqr-inspect-tx-${tx.id}`"
                    title="Xem chi tiết QR & Callback JSON"
                    class="h-7 w-7 p-0 border-border cursor-pointer"
                    @click="inspectTx = tx"
                  >
                    <Eye class="w-3.5 h-3.5" />
                  </Button>
                  <Button
                    v-if="tx.status === 'PENDING'"
                    type="button"
                    size="sm"
                    variant="ghost"
                    title="Huỷ giao dịch"
                    class="h-7 w-7 p-0 text-muted-foreground hover:text-amber-300 cursor-pointer"
                    @click="handleCancel(tx)"
                  >
                    <Ban class="w-3.5 h-3.5" />
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    title="Xoá"
                    class="h-7 w-7 p-0 text-muted-foreground hover:text-rose-400 cursor-pointer"
                    @click="handleDelete(tx)"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </Button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination Footer -->
      <div
        data-testid="vietqr-tx-pagination"
        class="px-4 py-2.5 border-t border-border bg-[#060A14] flex items-center justify-between gap-2 text-xs font-mono shrink-0"
      >
        <span class="text-muted-foreground">
          Tổng <strong class="text-foreground">{{ total }}</strong> giao dịch • Trang {{ page }}/{{ totalPages }}
        </span>
        <div class="flex items-center gap-1.5">
          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="vietqr-page-prev"
            :disabled="page <= 1 || loading"
            class="h-7 px-2 text-xs font-mono border-border cursor-pointer"
            @click="goToPage(page - 1)"
          >
            <ChevronLeft class="w-3.5 h-3.5 mr-1" />
            Trước
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            data-testid="vietqr-page-next"
            :disabled="page >= totalPages || loading"
            class="h-7 px-2 text-xs font-mono border-border cursor-pointer"
            @click="goToPage(page + 1)"
          >
            Sau
            <ChevronRight class="w-3.5 h-3.5 ml-1" />
          </Button>
        </div>
      </div>
    </div>

    <!-- Create Manual Test Transaction Dialog -->
    <Dialog v-model:open="createOpen">
      <DialogContent class="bg-[#0B1120] border-border text-foreground sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="text-sm font-bold flex items-center gap-2">
            <QrCode class="w-4 h-4 text-primary" />
            Tạo giao dịch VietQR test cục bộ
          </DialogTitle>
          <DialogDescription class="text-xs">
            Tạo nhanh giao dịch PENDING để kiểm thử Mark Paid và bắn Callback về app của bạn.
          </DialogDescription>
        </DialogHeader>

        <form class="space-y-3" @submit.prevent="handleCreateManualTx">
          <div class="grid grid-cols-2 gap-2.5">
            <div class="col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Project</label>
              <select
                v-model="createForm.project_id"
                data-testid="vietqr-create-tx-project"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              >
                <option v-for="p in props.projects" :key="p.id" :value="p.id">{{ p.name }}</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Order ID (tối đa 13 ký tự)</label>
              <input
                v-model="createForm.order_id"
                data-testid="vietqr-create-tx-order"
                maxlength="13"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Số tiền (VND)</label>
              <input
                v-model.number="createForm.amount"
                data-testid="vietqr-create-tx-amount"
                type="number"
                min="1000"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="col-span-2 space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Nội dung chuyển khoản (tối đa 23 ký tự)</label>
              <input
                v-model="createForm.content"
                data-testid="vietqr-create-tx-content"
                maxlength="23"
                required
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Ngân hàng</label>
              <select
                v-model="createForm.bank_code"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              >
                <option v-for="b in props.banks" :key="b.code" :value="b.code">
                  {{ b.code }} — {{ b.short_name }}
                </option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground">Số tài khoản</label>
              <input
                v-model="createForm.bank_account"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono"
              />
            </div>
          </div>

          <DialogFooter class="pt-2">
            <Button type="button" size="sm" variant="ghost" @click="createOpen = false">Huỷ</Button>
            <Button type="submit" size="sm" data-testid="vietqr-create-tx-submit" :disabled="creating">
              {{ creating ? "Đang tạo..." : "Tạo giao dịch" }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- Inspect Transaction & Callback Trace Dialog -->
    <Dialog :open="Boolean(inspectTx)" @update:open="(v) => { if (!v) inspectTx = null; }">
      <DialogContent
        v-if="inspectTx"
        data-testid="vietqr-inspect-dialog"
        class="bg-[#0B1120] border-border text-foreground sm:max-w-2xl max-h-[85vh] flex flex-col"
      >
        <DialogHeader>
          <DialogTitle class="text-sm font-bold flex items-center gap-2">
            <QrCode class="w-4 h-4 text-primary" />
            Chi tiết giao dịch — {{ inspectTx.order_id || inspectTx.id }}
          </DialogTitle>
          <DialogDescription class="text-xs font-mono">
            {{ inspectTx.id }} • {{ inspectTx.status }} • Callback: {{ inspectTx.callback_status }}
          </DialogDescription>
        </DialogHeader>

        <div class="flex-1 min-h-0 overflow-y-auto space-y-3 pr-1 text-xs font-mono">
          <div class="grid grid-cols-2 gap-2 p-3 rounded-lg bg-[#060A14] border border-border">
            <div><span class="text-muted-foreground">Ref Number:</span> {{ inspectTx.reference_number || "—" }}</div>
            <div><span class="text-muted-foreground">Partner Ref ID:</span> {{ inspectTx.partner_ref_transaction_id || "—" }}</div>
            <div><span class="text-muted-foreground">Amount:</span> {{ formatVND(inspectTx.amount) }}</div>
            <div><span class="text-muted-foreground">HTTP Status:</span> {{ inspectTx.last_callback_http_status || "—" }}</div>
            <div class="col-span-2 truncate">
              <span class="text-muted-foreground">QR Link:</span>
              <a :href="inspectTx.qr_link" target="_blank" class="text-primary hover:underline ml-1 inline-flex items-center gap-1">
                {{ inspectTx.qr_link }}
                <ExternalLink class="w-3 h-3" />
              </a>
            </div>
          </div>

          <div v-if="inspectTx.last_callback_error" class="p-2.5 rounded-lg bg-rose-950/50 border border-rose-500/30 text-rose-200">
            Error: {{ inspectTx.last_callback_error }}
          </div>

          <div class="space-y-1">
            <div class="flex items-center justify-between">
              <span class="text-[11px] uppercase text-muted-foreground">EMVCo QR Payload</span>
              <button
                type="button"
                class="text-[11px] text-primary hover:underline inline-flex items-center gap-1 cursor-pointer"
                @click="copyText('QR Payload', inspectTx.qr_code)"
              >
                <Check v-if="copiedField === 'QR Payload'" class="w-3 h-3" />
                <Copy v-else class="w-3 h-3" />
                Copy
              </button>
            </div>
            <pre class="p-2.5 rounded-lg bg-[#060A14] border border-border text-[11px] text-sky-300 overflow-x-auto break-all whitespace-pre-wrap">{{ inspectTx.qr_code }}</pre>
          </div>

          <div class="space-y-1">
            <span class="text-[11px] uppercase text-muted-foreground">Last Callback Request (POST transaction-sync)</span>
            <pre class="p-2.5 rounded-lg bg-[#060A14] border border-border text-[11px] text-slate-200 overflow-x-auto">{{ inspectTx.last_callback_request || "// Chưa gửi callback" }}</pre>
          </div>

          <div class="space-y-1">
            <span class="text-[11px] uppercase text-muted-foreground">Last Partner Response</span>
            <pre class="p-2.5 rounded-lg bg-[#060A14] border border-border text-[11px] text-emerald-300 overflow-x-auto">{{ inspectTx.last_callback_response || "// Chưa có phản hồi" }}</pre>
          </div>
        </div>

        <DialogFooter class="pt-2">
          <Button
            v-if="inspectTx.status === 'PENDING'"
            type="button"
            size="sm"
            class="bg-emerald-600 hover:bg-emerald-500 text-white cursor-pointer"
            @click="handleMarkPaid(inspectTx, true)"
          >
            Mark Paid &amp; Callback
          </Button>
          <Button
            v-else-if="inspectTx.status === 'PAID'"
            type="button"
            size="sm"
            variant="outline"
            class="border-primary/40 text-primary cursor-pointer"
            @click="handleRetryCallback(inspectTx)"
          >
            Retry Callback
          </Button>
          <Button type="button" size="sm" variant="ghost" @click="inspectTx = null">Đóng</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
