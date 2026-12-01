<script setup lang="ts">
import { ref, watch } from "vue";
import {
  Bell,
  Volume2,
  VolumeX,
  ShieldAlert,
  Send,
  Globe,
  CheckCircle2,
  AlertTriangle,
  AlertCircle,
  Info,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import type { NotificationSettings as NotificationSettingsModel } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  settings: NotificationSettingsModel;
  saving?: boolean;
}>();

const emit = defineEmits<{
  (e: "update", settings: NotificationSettingsModel): void;
  (e: "send-test", level: string): void;
}>();

const testLevel = ref<string>("info");
const webhookInput = ref(props.settings.webhook_url || "");

watch(
  () => props.settings.webhook_url,
  (val) => {
    webhookInput.value = val || "";
  },
  { immediate: true }
);

function handleToggleDesktop() {
  const updated = {
    ...props.settings,
    desktop_enabled: !props.settings.desktop_enabled,
  };
  emit("update", updated);
}

function handleToggleSound() {
  const updated = {
    ...props.settings,
    sound_enabled: !props.settings.sound_enabled,
  };
  emit("update", updated);
}

function handleLevelChange(level: string) {
  const updated = {
    ...props.settings,
    min_level: level,
  };
  emit("update", updated);
}

function handleSaveWebhook() {
  if (webhookInput.value.toLowerCase().includes("ntfy.sh")) {
    toast.error("Không hỗ trợ ntfy.sh theo chính sách hệ thống!");
    webhookInput.value = "";
    return;
  }
  const updated = {
    ...props.settings,
    webhook_url: webhookInput.value.trim(),
  };
  emit("update", updated);
  toast.success("Đã lưu cấu hình Webhook");
}

function handleSendTest() {
  emit("send-test", testLevel.value);
}
</script>

<template>
  <div class="space-y-6" data-testid="notification-settings-tab">
    <!-- Header -->
    <div class="space-y-1">
      <h3 class="text-base font-semibold text-foreground flex items-center gap-2">
        <Bell class="w-4 h-4 text-primary" />
        Cài Đặt Thông Báo & Cảnh Báo
      </h3>
      <p class="text-xs text-muted-foreground leading-relaxed">
        Quản lý cách DevTool gửi thông báo native trên hệ điều hành, âm thanh chuông báo và webhook cảnh báo.
      </p>
    </div>

    <!-- 1. Native Desktop Notifications Card -->
    <div class="p-4 rounded-xl border border-border/70 bg-card/60 backdrop-blur-xs space-y-4">
      <div class="flex items-start justify-between gap-4">
        <div class="space-y-1">
          <div class="flex items-center gap-2">
            <span class="text-sm font-medium text-foreground">
              Thông báo màn hình (Desktop OS Push)
            </span>
            <span
              :class="[
                'text-[10px] font-semibold px-2 py-0.5 rounded-full border',
                settings.desktop_enabled
                  ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
                  : 'bg-muted text-muted-foreground border-border/50'
              ]"
            >
              {{ settings.desktop_enabled ? "Đang Bật" : "Đang Tắt" }}
            </span>
          </div>
          <p class="text-xs text-muted-foreground leading-relaxed">
            Hiển thị banner thông báo native góc màn hình (Linux D-Bus / macOS / Windows Toast) ngay cả khi DevTool đang thu nhỏ hoặc chạy ngầm dưới khay hệ thống.
          </p>
        </div>

        <button
          type="button"
          data-testid="toggle-desktop-notifications"
          :class="[
            'px-3 py-1.5 rounded-lg text-xs font-medium border transition-colors cursor-pointer shrink-0',
            settings.desktop_enabled
              ? 'bg-primary text-primary-foreground border-primary hover:bg-primary/90'
              : 'border-border/60 hover:bg-muted text-muted-foreground hover:text-foreground'
          ]"
          @click="handleToggleDesktop"
        >
          {{ settings.desktop_enabled ? "Đang Bật" : "Bật Thông Báo" }}
        </button>
      </div>

      <!-- Sound Toggle Sub-option -->
      <div class="pt-3 border-t border-border/40 flex items-center justify-between gap-4">
        <div class="flex items-center gap-2.5">
          <component
            :is="settings.sound_enabled ? Volume2 : VolumeX"
            :class="[
              'w-4 h-4',
              settings.sound_enabled ? 'text-cyan-400' : 'text-muted-foreground'
            ]"
          />
          <div class="space-y-0.5">
            <span class="text-xs font-medium text-foreground">Âm thanh chuông báo</span>
            <p class="text-[11px] text-muted-foreground">Phát âm thanh thông báo hệ thống khi có sự kiện quan trọng</p>
          </div>
        </div>

        <button
          type="button"
          data-testid="toggle-sound-notifications"
          :disabled="!settings.desktop_enabled"
          :class="[
            'px-2.5 py-1 rounded-md text-xs font-medium border transition-colors cursor-pointer disabled:opacity-40',
            settings.sound_enabled
              ? 'bg-cyan-500/20 text-cyan-300 border-cyan-500/40 hover:bg-cyan-500/30'
              : 'border-border/60 hover:bg-muted text-muted-foreground'
          ]"
          @click="handleToggleSound"
        >
          {{ settings.sound_enabled ? "Bật Chuông" : "Tắt Chuông" }}
        </button>
      </div>
    </div>

    <!-- 2. Notification Level Threshold Filter -->
    <div class="p-4 rounded-xl border border-border/70 bg-card/60 backdrop-blur-xs space-y-3">
      <div class="space-y-1">
        <span class="text-sm font-medium text-foreground flex items-center gap-1.5">
          <ShieldAlert class="w-4 h-4 text-amber-400" />
          Ngưỡng Mức Độ Cảnh Báo (Level Filter)
        </span>
        <p class="text-xs text-muted-foreground">
          Chỉ gửi thông báo native ra màn hình khi mức độ nghiêm trọng đạt ngưỡng đã chọn.
        </p>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5 pt-1">
        <!-- All -->
        <button
          type="button"
          data-testid="filter-level-all"
          :class="[
            'p-3 rounded-lg border text-left transition-all cursor-pointer flex flex-col gap-1',
            settings.min_level === 'all' || !settings.min_level
              ? 'bg-primary/10 border-primary text-foreground shadow-2xs'
              : 'border-border/50 hover:bg-muted/40 text-muted-foreground hover:text-foreground'
          ]"
          @click="handleLevelChange('all')"
        >
          <div class="flex items-center gap-1.5 font-medium text-xs">
            <Info class="w-3.5 h-3.5 text-cyan-400" />
            <span>Tất cả sự kiện</span>
          </div>
          <span class="text-[11px] opacity-75">Bao gồm thông tin, tiến trình, thành công và lỗi</span>
        </button>

        <!-- Warning & Error -->
        <button
          type="button"
          data-testid="filter-level-warning"
          :class="[
            'p-3 rounded-lg border text-left transition-all cursor-pointer flex flex-col gap-1',
            settings.min_level === 'warning'
              ? 'bg-amber-500/10 border-amber-500 text-foreground shadow-2xs'
              : 'border-border/50 hover:bg-muted/40 text-muted-foreground hover:text-foreground'
          ]"
          @click="handleLevelChange('warning')"
        >
          <div class="flex items-center gap-1.5 font-medium text-xs">
            <AlertTriangle class="w-3.5 h-3.5 text-amber-400" />
            <span>Cảnh báo & Lỗi</span>
          </div>
          <span class="text-[11px] opacity-75">Chỉ thông báo khi có bất thường hoặc lỗi xảy ra</span>
        </button>

        <!-- Error Only -->
        <button
          type="button"
          data-testid="filter-level-error"
          :class="[
            'p-3 rounded-lg border text-left transition-all cursor-pointer flex flex-col gap-1',
            settings.min_level === 'error'
              ? 'bg-red-500/10 border-red-500 text-foreground shadow-2xs'
              : 'border-border/50 hover:bg-muted/40 text-muted-foreground hover:text-foreground'
          ]"
          @click="handleLevelChange('error')"
        >
          <div class="flex items-center gap-1.5 font-medium text-xs">
            <AlertCircle class="w-3.5 h-3.5 text-red-400" />
            <span>Chỉ lỗi nghiêm trọng</span>
          </div>
          <span class="text-[11px] opacity-75">Tối giản, chỉ báo khi agent/service gặp sự cố crash</span>
        </button>
      </div>
    </div>

    <!-- 3. Remote Webhook (Optional Discord / Telegram / Slack - Strictly NO ntfy.sh) -->
    <div class="p-4 rounded-xl border border-border/70 bg-card/60 backdrop-blur-xs space-y-3">
      <div class="space-y-1">
        <span class="text-sm font-medium text-foreground flex items-center gap-1.5">
          <Globe class="w-4 h-4 text-cyan-400" />
          Kênh Webhook Báo Tin Từ Xa (Tùy chọn)
        </span>
        <p class="text-xs text-muted-foreground">
          Gửi bản tin JSON webhook tới Discord, Telegram Bot hoặc kênh riêng khi bạn không ngồi trước máy tính.
        </p>
      </div>

      <div class="flex gap-2">
        <input
          v-model="webhookInput"
          type="url"
          data-testid="webhook-url-input"
          placeholder="https://discord.com/api/webhooks/... hoặc https://api.telegram.org/..."
          class="flex-1 px-3 py-1.5 rounded-lg border border-border/70 bg-background text-xs text-foreground placeholder:text-muted-foreground/60 focus:outline-hidden focus:border-primary font-mono"
        />
        <button
          type="button"
          data-testid="save-webhook-btn"
          class="px-3 py-1.5 rounded-lg text-xs font-medium bg-primary text-primary-foreground hover:bg-primary/90 transition-colors cursor-pointer"
          @click="handleSaveWebhook"
        >
          Lưu URL
        </button>
      </div>
      <p class="text-[11px] text-muted-foreground/75 italic">
        * Lưu ý: Vì lý do bảo mật và bảo vệ quyền riêng tư, hệ thống nghiêm cấm và không hỗ trợ ntfy.sh.
      </p>
    </div>

    <!-- 4. Test Notification Trigger -->
    <div class="p-4 rounded-xl border border-border/70 bg-muted/20 space-y-3">
      <div class="flex items-center justify-between gap-4">
        <div class="space-y-0.5">
          <span class="text-xs font-semibold text-foreground flex items-center gap-1.5">
            <Send class="w-3.5 h-3.5 text-primary" />
            Kiểm Thử Thông Báo Trực Quan
          </span>
          <p class="text-[11px] text-muted-foreground">
            Bắn thử một thông báo để kiểm tra banner màn hình và âm thanh hệ thống.
          </p>
        </div>

        <div class="flex items-center gap-2">
          <Select v-model="testLevel">
            <SelectTrigger size="sm" class="h-7 min-w-24 px-2 font-mono text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="info">Info</SelectItem>
              <SelectItem value="success">Success</SelectItem>
              <SelectItem value="warning">Warning</SelectItem>
              <SelectItem value="error">Error</SelectItem>
            </SelectContent>
          </Select>

          <button
            type="button"
            data-testid="send-test-notification-btn"
            class="px-3 py-1 rounded-md text-xs font-medium bg-primary/20 text-primary border border-primary/40 hover:bg-primary/30 transition-colors cursor-pointer flex items-center gap-1.5"
            @click="handleSendTest"
          >
            <Send class="w-3 h-3" />
            <span>Gửi Thử</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
