<script setup lang="ts">
import { computed } from "vue";
import {
  Download,
  RefreshCw,
  CheckCircle2,
  Sparkles,
  AlertCircle,
  Clock,
  ShieldCheck,
  ExternalLink,
  RotateCcw,
  Check,
  Loader2,
} from "lucide-vue-next";
import { Card, CardHeader, CardDescription, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import type { UpdateSettings as UpdateSettingsModel, UpdateStatus } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  settings: UpdateSettingsModel;
  status: UpdateStatus;
  checking?: boolean;
  applying?: boolean;
  saving?: boolean;
}>();

const emit = defineEmits<{
  (e: "update-settings", settings: UpdateSettingsModel): void;
  (e: "check-now"): void;
  (e: "apply-now"): void;
}>();

const intervalOptions = [1, 6, 12, 24] as const;

const isBusy = computed(
  () =>
    Boolean(props.checking) ||
    Boolean(props.applying) ||
    props.status.state === "checking" ||
    props.status.state === "downloading" ||
    props.status.state === "applying",
);

const hasUpdateAvailable = computed(() => Boolean(props.status.latest?.update_available));

const statusBadge = computed(() => {
  switch (props.status.state) {
    case "applied":
      return {
        label: "Cần khởi động lại",
        cls: "bg-emerald-500/15 text-emerald-300 border-emerald-500/40",
      };
    case "downloading":
      return {
        label: `Đang tải (${props.status.progress_percent}%)`,
        cls: "bg-primary/15 text-primary border-primary/40",
      };
    case "applying":
      return {
        label: "Đang cài đặt...",
        cls: "bg-primary/15 text-primary border-primary/40",
      };
    case "checking":
      return {
        label: "Đang kiểm tra...",
        cls: "bg-primary/15 text-primary border-primary/40",
      };
    case "available":
      return {
        label: `Có bản mới v${props.status.latest?.latest_version || ""}`,
        cls: "bg-emerald-500/15 text-emerald-300 border-emerald-500/40",
      };
    case "error":
      return {
        label: "Lỗi kiểm tra",
        cls: "bg-rose-500/15 text-rose-300 border-rose-500/40",
      };
    case "up_to_date":
      return {
        label: "Đã mới nhất",
        cls: "bg-secondary/70 text-emerald-300 border-emerald-500/30",
      };
    default:
      return {
        label: "Sẵn sàng",
        cls: "bg-muted/60 text-muted-foreground border-border/70",
      };
  }
});

const formattedLastChecked = computed(() => {
  const raw = props.status.last_checked_at || props.status.latest?.checked_at;
  if (!raw) return "Chưa kiểm tra";
  const d = new Date(raw);
  if (Number.isNaN(d.getTime())) return raw;
  return d.toLocaleString();
});

function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return "";
  const mb = bytes / (1024 * 1024);
  if (mb >= 1) return `${mb.toFixed(1)} MB`;
  return `${Math.round(bytes / 1024)} KB`;
}

function toggleAutoCheck() {
  const nextAutoCheck = !props.settings.auto_check;
  emit("update-settings", {
    ...props.settings,
    auto_check: nextAutoCheck,
    auto_update: nextAutoCheck ? props.settings.auto_update : false,
  });
}

function toggleAutoUpdate() {
  const nextAutoUpdate = !props.settings.auto_update;
  emit("update-settings", {
    ...props.settings,
    auto_update: nextAutoUpdate,
    auto_check: nextAutoUpdate ? true : props.settings.auto_check,
  });
}

function selectInterval(hours: number) {
  emit("update-settings", {
    ...props.settings,
    check_interval_hours: hours,
  });
}

function toggleIncludePrerelease() {
  emit("update-settings", {
    ...props.settings,
    include_prerelease: !props.settings.include_prerelease,
  });
}
</script>

<template>
  <div class="space-y-6" data-testid="update-settings-tab">
    <!-- Card 1: Current Version & Update Status -->
    <Card class="border-border/70 bg-card/50 backdrop-blur-sm" data-testid="settings-updates-card">
      <CardHeader class="pb-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="space-y-1">
            <div class="flex items-center gap-2 text-primary font-semibold text-sm">
              <Download class="w-4 h-4" />
              <span>Cập Nhật Ứng Dụng (Auto-Update)</span>
            </div>
            <CardDescription class="text-xs">
              Kiểm tra phát hành từ GitHub Releases, thông báo bản mới và nâng cấp nhị phân an toàn với SHA-256.
            </CardDescription>
          </div>

          <Badge
            variant="outline"
            data-testid="update-status-badge"
            :class="['font-mono text-[11px] px-2.5 py-0.5', statusBadge.cls]"
          >
            {{ statusBadge.label }}
          </Badge>
        </div>
      </CardHeader>

      <CardContent class="space-y-4 pt-1">
        <!-- Current Version & Actions -->
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-4 rounded-xl border border-border/60 bg-[#060A14]/70">
          <div class="space-y-1 min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-xs font-bold text-foreground">Phiên bản hiện tại:</span>
              <span
                data-testid="update-current-version"
                class="px-2 py-0.5 rounded bg-primary/15 border border-primary/30 font-mono text-xs font-bold text-primary"
              >
                v{{ props.status.current_version || "0.1.0" }}
              </span>
            </div>
            <p class="text-[11px] text-muted-foreground font-mono flex items-center gap-1.5">
              <Clock class="w-3 h-3 text-muted-foreground/80 shrink-0" />
              <span>Kiểm tra gần nhất: {{ formattedLastChecked }}</span>
            </p>
            <p v-if="props.status.message" class="text-[11px] text-slate-300">
              {{ props.status.message }}
            </p>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <Button
              type="button"
              size="sm"
              variant="outline"
              data-testid="update-check-now-btn"
              :disabled="isBusy"
              class="cursor-pointer text-xs font-mono border-border hover:border-primary/40 hover:text-primary"
              @click="emit('check-now')"
            >
              <Loader2 v-if="props.checking || props.status.state === 'checking'" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
              <RefreshCw v-else class="w-3.5 h-3.5 mr-1.5" />
              Kiểm tra ngay
            </Button>

            <Button
              v-if="hasUpdateAvailable && props.status.state !== 'applied'"
              type="button"
              size="sm"
              data-testid="update-apply-now-btn"
              :disabled="isBusy"
              class="cursor-pointer text-xs font-semibold bg-emerald-600 text-white hover:bg-emerald-500"
              @click="emit('apply-now')"
            >
              <Loader2 v-if="props.applying || props.status.state === 'downloading' || props.status.state === 'applying'" class="w-3.5 h-3.5 mr-1.5 animate-spin" />
              <Download v-else class="w-3.5 h-3.5 mr-1.5" />
              Cập nhật ngay
            </Button>
          </div>
        </div>

        <!-- Download / Apply Progress Bar -->
        <div
          v-if="props.status.state === 'downloading' || props.status.state === 'applying'"
          data-testid="update-progress-bar"
          class="space-y-1.5 px-1"
        >
          <div class="flex items-center justify-between text-[11px] font-mono text-muted-foreground">
            <span>{{ props.status.message }}</span>
            <span class="tabular-nums text-primary">{{ props.status.progress_percent }}%</span>
          </div>
          <div class="w-full h-2 rounded-full bg-[#060A14] border border-border overflow-hidden">
            <div
              class="h-full bg-primary transition-all duration-200"
              :style="{ width: `${Math.max(4, Math.min(100, props.status.progress_percent))}%` }"
            ></div>
          </div>
        </div>

        <!-- Restart Required Banner -->
        <div
          v-if="props.status.state === 'applied'"
          data-testid="update-restart-banner"
          class="p-3.5 rounded-xl border border-emerald-500/40 bg-emerald-500/10 flex items-start gap-3"
        >
          <RotateCcw class="w-4 h-4 text-emerald-400 shrink-0 mt-0.5" />
          <div class="space-y-1 text-xs">
            <p class="font-semibold text-emerald-300">
              Cập nhật hoàn tất — Khởi động lại DevTool để áp dụng phiên bản mới
            </p>
            <p class="text-[11px] text-emerald-200/80">
              Nhị phân mới đã được xác thực và thay thế an toàn. Dữ liệu dự án và SQLite được giữ nguyên vẹn.
            </p>
          </div>
        </div>

        <!-- Error Banner -->
        <div
          v-else-if="props.status.state === 'error' && props.status.last_error"
          data-testid="update-error-banner"
          class="p-3 rounded-xl border border-rose-500/40 bg-rose-500/10 flex items-start gap-2.5 text-xs text-rose-200"
        >
          <AlertCircle class="w-4 h-4 text-rose-400 shrink-0 mt-0.5" />
          <div class="space-y-0.5 min-w-0">
            <p class="font-semibold">Không thể hoàn tất thao tác cập nhật</p>
            <p class="font-mono text-[11px] text-rose-200/80 break-all">{{ props.status.last_error }}</p>
          </div>
        </div>

        <!-- Latest Available Release Notes -->
        <div
          v-if="props.status.latest && props.status.latest.update_available"
          data-testid="update-release-details"
          class="p-4 rounded-xl border border-emerald-500/30 bg-[#060A14]/80 space-y-2.5"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <Sparkles class="w-4 h-4 text-emerald-400 shrink-0" />
              <span class="text-xs font-bold text-foreground">
                {{ props.status.latest.release_name || `DevTool v${props.status.latest.latest_version}` }}
              </span>
              <Badge variant="outline" class="font-mono text-[10px] border-emerald-500/40 text-emerald-300">
                v{{ props.status.latest.latest_version }}
              </Badge>
              <span v-if="props.status.latest.asset_size" class="text-[10px] font-mono text-muted-foreground">
                {{ formatBytes(props.status.latest.asset_size) }}
              </span>
            </div>

            <a
              v-if="props.status.latest.release_url"
              :href="props.status.latest.release_url"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center gap-1 text-[11px] font-mono text-primary hover:underline"
            >
              <span>GitHub Release</span>
              <ExternalLink class="w-3 h-3" />
            </a>
          </div>

          <pre
            v-if="props.status.latest.release_notes"
            class="p-2.5 rounded-lg bg-[#0B1120] border border-border/70 text-[11px] font-mono text-slate-300 whitespace-pre-wrap max-h-40 overflow-y-auto leading-relaxed"
          >{{ props.status.latest.release_notes }}</pre>
        </div>
      </CardContent>
    </Card>

    <!-- Card 2: Auto-Check & Auto-Update Policies -->
    <Card class="border-border/70 bg-card/50 backdrop-blur-sm" data-testid="settings-updates-config-card">
      <CardHeader class="pb-3">
        <div class="flex items-center gap-2 text-primary font-semibold text-sm">
          <ShieldCheck class="w-4 h-4" />
          <span>Cấu Hình Tự Động Kiểm Tra & Cập Nhật</span>
        </div>
        <CardDescription class="text-xs">
          Tùy chỉnh chu kỳ kiểm tra nền, thông báo khi có bản phát hành mới và tự động cài đặt an toàn.
        </CardDescription>
      </CardHeader>

      <CardContent class="space-y-3.5 pt-1">
        <!-- 1. Auto-Check & Notify -->
        <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 p-4 rounded-xl border border-border/60 bg-muted/20">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <span class="text-xs font-bold text-foreground">Tự động kiểm tra cập nhật & gửi thông báo</span>
              <span
                v-if="props.settings.auto_check"
                class="text-[10px] font-mono px-1.5 py-0.2 rounded bg-primary/20 text-primary font-semibold"
              >
                Khuyên dùng
              </span>
            </div>
            <p class="text-[11px] text-muted-foreground leading-relaxed">
              Kiểm tra bản phát hành mới theo chu kỳ ở nền và hiển thị thông báo trên desktop + biểu tượng chuông.
            </p>
          </div>

          <Button
            type="button"
            size="sm"
            data-testid="update-auto-check-toggle"
            :variant="props.settings.auto_check ? 'default' : 'outline'"
            :disabled="props.saving"
            class="cursor-pointer text-xs shrink-0"
            @click="toggleAutoCheck"
          >
            <Check v-if="props.settings.auto_check" class="w-3.5 h-3.5 mr-1" />
            {{ props.settings.auto_check ? "Đang Bật" : "Đang Tắt" }}
          </Button>
        </div>

        <!-- 2. Auto-Update -->
        <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 p-4 rounded-xl border border-border/60 bg-muted/20">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <span class="text-xs font-bold text-foreground">Tự động tải & cài đặt bản cập nhật</span>
              <span
                v-if="props.settings.auto_update"
                class="text-[10px] font-mono px-1.5 py-0.2 rounded bg-emerald-500/15 text-emerald-300 border border-emerald-500/30 font-semibold"
              >
                Tự động
              </span>
            </div>
            <p class="text-[11px] text-muted-foreground leading-relaxed">
              Khi phát hiện phiên bản mới, DevTool tự tải gói cài đặt, kiểm tra SHA-256 và chuẩn bị sẵn cho lần khởi động lại kế tiếp.
            </p>
          </div>

          <Button
            type="button"
            size="sm"
            data-testid="update-auto-update-toggle"
            :variant="props.settings.auto_update ? 'default' : 'outline'"
            :disabled="props.saving"
            class="cursor-pointer text-xs shrink-0"
            @click="toggleAutoUpdate"
          >
            <Check v-if="props.settings.auto_update" class="w-3.5 h-3.5 mr-1" />
            {{ props.settings.auto_update ? "Đang Bật" : "Đang Tắt" }}
          </Button>
        </div>

        <!-- 3. Check Interval -->
        <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 p-4 rounded-xl border border-border/60 bg-muted/20">
          <div class="space-y-1">
            <span class="text-xs font-bold text-foreground block">Chu kỳ kiểm tra nền</span>
            <p class="text-[11px] text-muted-foreground">
              Khoảng thời gian tối thiểu giữa hai lần kiểm tra tự động với GitHub Releases.
            </p>
          </div>

          <div class="flex items-center gap-1.5 shrink-0">
            <button
              v-for="hr in intervalOptions"
              :key="hr"
              type="button"
              :data-testid="`update-interval-${hr}`"
              :disabled="props.saving"
              :class="[
                'px-2.5 py-1 rounded-md border font-mono text-xs transition-colors cursor-pointer',
                props.settings.check_interval_hours === hr
                  ? 'bg-primary text-primary-foreground border-primary font-semibold'
                  : 'bg-[#060A14] border-border text-muted-foreground hover:text-foreground hover:border-primary/40'
              ]"
              @click="selectInterval(hr)"
            >
              {{ hr }}h
            </button>
          </div>
        </div>

        <!-- 4. Pre-release Channel -->
        <div class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 p-4 rounded-xl border border-border/60 bg-muted/20">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <CheckCircle2 class="w-3.5 h-3.5 text-amber-400 shrink-0" />
              <span class="text-xs font-bold text-foreground">Nhận bản thử nghiệm (Pre-release)</span>
            </div>
            <p class="text-[11px] text-muted-foreground">
              Bao gồm các phiên bản beta / rc để trải nghiệm tính năng sớm hơn kênh ổn định.
            </p>
          </div>

          <Button
            type="button"
            size="sm"
            data-testid="update-prerelease-toggle"
            :variant="props.settings.include_prerelease ? 'default' : 'outline'"
            :disabled="props.saving"
            class="cursor-pointer text-xs shrink-0"
            @click="toggleIncludePrerelease"
          >
            <Check v-if="props.settings.include_prerelease" class="w-3.5 h-3.5 mr-1" />
            {{ props.settings.include_prerelease ? "Đang Bật" : "Đang Tắt" }}
          </Button>
        </div>
      </CardContent>
    </Card>
  </div>
</template>
