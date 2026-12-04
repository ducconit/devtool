<script setup lang="ts">
import { ref, computed, watch } from "vue";
import { BookOpen, Copy, Check } from "lucide-vue-next";
import { toast } from "vue-sonner";
import type { VietQRProject } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  projects: VietQRProject[];
  serverBaseUrl: string;
}>();

const selectedId = ref("");
const copiedStep = ref<string | null>(null);

watch(
  () => props.projects,
  (list) => {
    if (!selectedId.value || !list.some((p) => p.id === selectedId.value)) {
      selectedId.value = list[0]?.id ?? "";
    }
  },
  { immediate: true },
);

const activeProj = computed(() => props.projects.find((p) => p.id === selectedId.value) ?? props.projects[0] ?? null);

const basicHeader = computed(() => {
  if (!activeProj.value) return "Basic <base64(username:password)>";
  return `Basic ${btoa(`${activeProj.value.vietqr_username}:${activeProj.value.vietqr_password}`)}`;
});

const curlToken = computed(() => {
  return `curl --location --request POST '${props.serverBaseUrl}/vqr/api/token_generate' \\
  --header 'Content-Type: application/json' \\
  --header 'Authorization: ${basicHeader.value}'`;
});

const curlGenerateQR = computed(() => {
  const bankCode = activeProj.value?.default_bank_code || "MB";
  const bankAccount = activeProj.value?.default_bank_account || "0852240768";
  const userBankName = activeProj.value?.default_account_name || "DEVTOOL LOCAL MERCHANT";
  return `curl --location --request POST '${props.serverBaseUrl}/vqr/api/qr/generate-customer' \\
  --header 'Content-Type: application/json' \\
  --header 'Authorization: Bearer <ACCESS_TOKEN>' \\
  --data '{
    "bankCode": "${bankCode}",
    "bankAccount": "${bankAccount}",
    "userBankName": "${userBankName}",
    "content": "DH00123",
    "qrType": 0,
    "amount": 150000,
    "orderId": "ORD00123",
    "transType": "C"
  }'`;
});

const curlTestCallback = computed(() => {
  const bankCode = activeProj.value?.default_bank_code || "MB";
  const bankAccount = activeProj.value?.default_bank_account || "0852240768";
  return `curl --location --request POST '${props.serverBaseUrl}/vqr/bank/api/test/transaction-callback' \\
  --header 'Content-Type: application/json' \\
  --header 'Authorization: Bearer <ACCESS_TOKEN>' \\
  --data '{
    "bankAccount": "${bankAccount}",
    "content": "DH00123",
    "amount": 150000,
    "bankCode": "${bankCode}",
    "transType": "C"
  }'`;
});

async function copyCode(id: string, code: string) {
  try {
    await navigator.clipboard.writeText(code);
    copiedStep.value = id;
    setTimeout(() => {
      if (copiedStep.value === id) copiedStep.value = null;
    }, 1400);
    toast.success("Đã copy lệnh cURL");
  } catch {
    toast.error("Không thể truy cập clipboard");
  }
}
</script>

<template>
  <div data-testid="vietqr-guide-tab" class="flex-1 min-h-0 overflow-y-auto space-y-3 pr-1 pb-4">
    <div class="rounded-xl border border-border bg-[#0B1120] p-4 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h3 class="text-xs font-bold uppercase tracking-wider text-foreground flex items-center gap-2">
          <BookOpen class="w-4 h-4 text-primary" />
          VietQR Callback Local Emulator API Reference
        </h3>
        <p class="text-[11px] font-mono text-muted-foreground mt-0.5">
          Chỉ cần đổi Base URL từ <code class="text-slate-300">https://dev.vietqr.org</code> sang
          <code class="text-primary">{{ props.serverBaseUrl }}</code> trong ứng dụng của bạn.
        </p>
      </div>
      <select
        v-if="props.projects.length > 0"
        v-model="selectedId"
        class="h-8 px-2.5 rounded-md bg-[#060A14] border border-border text-xs font-mono text-foreground"
      >
        <option v-for="p in props.projects" :key="p.id" :value="p.id">{{ p.name }}</option>
      </select>
    </div>

    <div class="rounded-xl border border-border bg-[#0B1120] p-4 space-y-4 text-xs">
      <div class="space-y-1.5">
        <div class="flex items-center justify-between">
          <span class="font-mono font-semibold text-primary">1. POST /vqr/api/token_generate (Basic Auth -> Bearer JWT)</span>
          <button type="button" class="text-[11px] font-mono text-muted-foreground hover:text-primary inline-flex items-center gap-1 cursor-pointer" @click="copyCode('s1', curlToken)">
            <Check v-if="copiedStep === 's1'" class="w-3 h-3 text-emerald-400" />
            <Copy v-else class="w-3 h-3" />
            Copy cURL
          </button>
        </div>
        <pre class="p-3 rounded-lg bg-[#060A14] border border-border font-mono text-[11px] text-slate-200 overflow-x-auto">{{ curlToken }}</pre>
      </div>

      <div class="space-y-1.5">
        <div class="flex items-center justify-between">
          <span class="font-mono font-semibold text-primary">2. POST /vqr/api/qr/generate-customer (Tạo mã QR động/tĩnh/bán động)</span>
          <button type="button" class="text-[11px] font-mono text-muted-foreground hover:text-primary inline-flex items-center gap-1 cursor-pointer" @click="copyCode('s2', curlGenerateQR)">
            <Check v-if="copiedStep === 's2'" class="w-3 h-3 text-emerald-400" />
            <Copy v-else class="w-3 h-3" />
            Copy cURL
          </button>
        </div>
        <pre class="p-3 rounded-lg bg-[#060A14] border border-border font-mono text-[11px] text-slate-200 overflow-x-auto">{{ curlGenerateQR }}</pre>
      </div>

      <div class="space-y-1.5">
        <div class="flex items-center justify-between">
          <span class="font-mono font-semibold text-primary">3. POST /vqr/bank/api/test/transaction-callback (Giả lập thanh toán &amp; bắn Webhook)</span>
          <button type="button" class="text-[11px] font-mono text-muted-foreground hover:text-primary inline-flex items-center gap-1 cursor-pointer" @click="copyCode('s3', curlTestCallback)">
            <Check v-if="copiedStep === 's3'" class="w-3 h-3 text-emerald-400" />
            <Copy v-else class="w-3 h-3" />
            Copy cURL
          </button>
        </div>
        <pre class="p-3 rounded-lg bg-[#060A14] border border-border font-mono text-[11px] text-slate-200 overflow-x-auto">{{ curlTestCallback }}</pre>
      </div>

      <div class="rounded-lg bg-[#060A14] border border-border/80 p-3 space-y-1.5 font-mono text-[11px]">
        <div class="text-emerald-400 font-semibold">4. Contract chiều Webhook (DevTool Local VietQR -&gt; App của bạn)</div>
        <div class="text-muted-foreground">
          • Bước A: <code class="text-foreground">POST &lt;callback_base_url&gt;{{ activeProj?.callback_token_path || "/api/token_generate" }}</code> (Basic Auth) → trả về <code class="text-foreground">{"access_token": "..."}</code>
        </div>
        <div class="text-muted-foreground">
          • Bước B: <code class="text-foreground">POST &lt;callback_base_url&gt;{{ activeProj?.callback_sync_path || "/bank/api/transaction-sync" }}</code> (Bearer Auth) → nhận JSON gồm <code class="text-foreground">bankaccount, amount, transType, content, transactionid, transactiontime, referencenumber, orderId</code>
        </div>
      </div>
    </div>
  </div>
</template>
