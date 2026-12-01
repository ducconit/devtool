<script setup lang="ts">
import { Sliders, Power, Minimize2, Check, MonitorCheck } from "lucide-vue-next";
import { Card, CardHeader, CardDescription, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import type { GeneralSettings } from "../../../bindings/devtool/internal/domain/models";

defineProps<{
  settings: GeneralSettings;
  isLoading?: boolean;
}>();

const emit = defineEmits<{
  (e: "toggleAutostart"): void;
  (e: "toggleRunInBackground"): void;
}>();
</script>

<template>
  <Card class="border-border/70 bg-card/50 backdrop-blur-sm" data-testid="settings-general-card">
    <CardHeader class="pb-3">
      <div class="flex items-center gap-2 text-primary font-semibold text-sm">
        <Sliders class="w-4 h-4" />
        <span>Cài Đặt Chung (General Settings)</span>
      </div>
      <CardDescription class="text-xs">
        Cấu hình khởi động cùng hệ điều hành và chế độ chạy ngầm trên khay hệ thống (System Tray)
      </CardDescription>
    </CardHeader>

    <CardContent class="space-y-4 pt-1">
      <!-- 1. Autostart on Boot -->
      <div
        class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 p-4 rounded-xl border border-border/60 bg-muted/20 transition-all hover:bg-muted/30"
        data-testid="autostart-setting-item"
      >
        <div class="space-y-1">
          <div class="flex items-center gap-2">
            <Power class="w-4 h-4 text-primary shrink-0" />
            <span class="text-xs font-bold text-foreground">Tự động chạy khi khởi động máy tính</span>
            <span
              v-if="settings.autostart_enabled"
              class="text-[10px] font-mono px-1.5 py-0.2 rounded bg-primary/20 text-primary font-semibold"
            >
              Đang kích hoạt
            </span>
          </div>
          <p class="text-[11px] text-muted-foreground leading-relaxed">
            Tự động khởi động DevTool khi đăng nhập vào hệ điều hành (macOS, Windows, Linux) để luôn sẵn sàng phục vụ AI agents và các dịch vụ DevOps.
          </p>
        </div>

        <Button
          size="sm"
          data-testid="autostart-toggle"
          :variant="settings.autostart_enabled ? 'default' : 'outline'"
          class="cursor-pointer text-xs shrink-0 self-end sm:self-center"
          :disabled="isLoading"
          @click="emit('toggleAutostart')"
        >
          <Check v-if="settings.autostart_enabled" class="w-3.5 h-3.5 mr-1" />
          {{ settings.autostart_enabled ? "Đang Bật" : "Đang Tắt" }}
        </Button>
      </div>

      <!-- 2. Run in Background / System Tray Mode -->
      <div
        class="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 p-4 rounded-xl border border-border/60 bg-muted/20 transition-all hover:bg-muted/30"
        data-testid="run-in-background-setting-item"
      >
        <div class="space-y-1.5 flex-1 min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <Minimize2 class="w-4 h-4 text-emerald-400 shrink-0" />
            <span class="text-xs font-bold text-foreground">Chạy ngầm trong khay hệ thống (System Tray)</span>
            <span class="text-[10px] font-mono px-1.5 py-0.2 rounded bg-emerald-500/15 text-emerald-400 font-semibold border border-emerald-500/30">
              Khuyên dùng
            </span>
            <span
              class="text-[10px] font-mono px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 inline-flex items-center gap-1.5"
              data-testid="tray-status-badge"
            >
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
              Đang hoạt động
            </span>
          </div>
          <p class="text-[11px] text-muted-foreground leading-relaxed">
            Khi đóng cửa sổ (X), ứng dụng sẽ thu nhỏ vào khay hệ thống thay vì thoát hoàn toàn, giúp các tiến trình agent và DevOps tiếp tục chạy nền. Nếu bật tự động chạy khi mở máy, ứng dụng cũng sẽ tự động chạy ẩn dưới khay mà không bung cửa sổ lớn.
          </p>
          <p class="text-[10px] text-muted-foreground/80 flex items-center gap-1 pt-0.5">
            <MonitorCheck class="w-3 h-3 text-primary shrink-0" />
            <span>Click chuột trái vào icon khay để Mở / Ẩn cửa sổ • Click chuột phải để mở menu thao tác.</span>
          </p>
        </div>

        <Button
          size="sm"
          data-testid="run-in-background-toggle"
          :variant="settings.run_in_background ? 'default' : 'outline'"
          class="cursor-pointer text-xs shrink-0 self-end sm:self-center"
          :disabled="isLoading"
          @click="emit('toggleRunInBackground')"
        >
          <Check v-if="settings.run_in_background" class="w-3.5 h-3.5 mr-1" />
          {{ settings.run_in_background ? "Đang Bật" : "Đang Tắt" }}
        </Button>
      </div>
    </CardContent>
  </Card>
</template>
