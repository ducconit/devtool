<script setup lang="ts">
import { computed } from "vue";
import { Boxes, Sparkles, RefreshCw, Check } from "lucide-vue-next";
import { Card, CardHeader, CardDescription, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import type { ContainerEngineInfo } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  engineInfo: ContainerEngineInfo;
  isCheckingEngine: boolean;
}>();

const emit = defineEmits<{
  (e: "updateEngine", engine: string): void;
  (e: "refresh"): void;
}>();

const hasAnyEngine = computed(() => props.engineInfo.docker_found || props.engineInfo.podman_found);

function handleSelectEngine(mode: string) {
  if (mode === "auto" && !hasAnyEngine.value) return;
  if (mode === "podman" && !props.engineInfo.podman_found) return;
  if (mode === "docker" && !props.engineInfo.docker_found) return;
  emit("updateEngine", mode);
}
</script>

<template>
  <Card class="border-border/70 bg-card/50 backdrop-blur-sm" data-testid="settings-engine-card">
    <CardHeader class="pb-3">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2 text-primary font-semibold text-sm">
          <Boxes class="w-4 h-4" />
          <span>Engine Ảo Hoá Container (Docker / Podman)</span>
        </div>
        <Button
          size="sm"
          variant="ghost"
          class="h-7 text-xs text-muted-foreground hover:text-foreground cursor-pointer flex items-center gap-1.5"
          :disabled="isCheckingEngine"
          data-testid="refresh-engine-btn"
          @click="emit('refresh')"
        >
          <RefreshCw :class="['w-3.5 h-3.5', isCheckingEngine ? 'animate-spin' : '']" />
          Quét lại
        </Button>
      </div>
      <CardDescription class="text-xs">
        Lựa chọn công cụ quản lý các dịch vụ DevOps (Postgres, Redis, Mailpit, v.v.)
      </CardDescription>
    </CardHeader>
    <CardContent class="space-y-4 pt-1">
      <!-- Engine Mode Selection -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-3" data-testid="engine-mode-options">
        <!-- Auto Mode -->
        <div
          data-testid="engine-auto"
          role="button"
          :aria-disabled="!hasAnyEngine"
          :class="[
            'p-3.5 rounded-xl border transition-all select-none relative',
            !hasAnyEngine
              ? 'opacity-50 cursor-not-allowed bg-muted/10 border-border/40'
              : engineInfo.selected_engine === 'auto'
                ? 'border-primary/50 bg-primary/15 shadow-sm ring-1 ring-primary/40 cursor-pointer'
                : 'border-border/60 bg-muted/20 hover:bg-muted/40 cursor-pointer'
          ]"
          @click="handleSelectEngine('auto')"
        >
          <div class="flex items-center justify-between mb-1.5">
            <span class="text-xs font-bold text-foreground flex items-center gap-1.5">
              <Sparkles class="w-3.5 h-3.5 text-primary" /> Tự động (Auto)
            </span>
            <span
              v-if="hasAnyEngine && engineInfo.selected_engine === 'auto'"
              class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-primary/20 text-primary font-semibold"
            >
              Khuyên dùng
            </span>
            <span
              v-else-if="!hasAnyEngine"
              class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-400 border border-amber-500/30"
            >
              Chưa có engine
            </span>
          </div>
          <p class="text-[11px] text-muted-foreground leading-relaxed">
            Tự động nhận diện công cụ có sẵn trên máy trạm. <strong class="text-foreground/90">Ưu tiên Podman</strong> nếu có, fallback sang Docker.
          </p>
          <span v-if="!hasAnyEngine" class="text-[10px] text-amber-400/90 block mt-1.5">
            ⚠️ Không tìm thấy Docker hoặc Podman trên máy trạm
          </span>
        </div>

        <!-- Podman Mode -->
        <div
          data-testid="engine-podman"
          role="button"
          :aria-disabled="!engineInfo.podman_found"
          :class="[
            'p-3.5 rounded-xl border transition-all select-none relative',
            !engineInfo.podman_found
              ? 'opacity-50 cursor-not-allowed bg-muted/10 border-border/40'
              : engineInfo.selected_engine === 'podman'
                ? 'border-primary/50 bg-primary/15 shadow-sm ring-1 ring-primary/40 cursor-pointer'
                : 'border-border/60 bg-muted/20 hover:bg-muted/40 cursor-pointer'
          ]"
          @click="handleSelectEngine('podman')"
        >
          <div class="flex items-center justify-between mb-1.5">
            <span class="text-xs font-bold text-foreground flex items-center gap-1.5">
              <Boxes class="w-3.5 h-3.5 text-purple-400" /> Podman
            </span>
            <Check
              v-if="engineInfo.podman_found && engineInfo.selected_engine === 'podman'"
              class="w-3.5 h-3.5 text-primary"
            />
            <span
              v-else-if="!engineInfo.podman_found"
              class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-muted/70 text-muted-foreground/90 border border-border/60"
            >
              Chưa cài đặt
            </span>
          </div>
          <p class="text-[11px] text-muted-foreground leading-relaxed">
            Rootless container bảo mật cao, không cần daemon chạy nền, hoàn toàn tương thích OCI.
          </p>
          <span v-if="!engineInfo.podman_found" class="text-[10px] text-muted-foreground/80 block mt-1.5">
            Chưa cài đặt trên máy trạm (không thể chọn)
          </span>
        </div>

        <!-- Docker Mode -->
        <div
          data-testid="engine-docker"
          role="button"
          :aria-disabled="!engineInfo.docker_found"
          :class="[
            'p-3.5 rounded-xl border transition-all select-none relative',
            !engineInfo.docker_found
              ? 'opacity-50 cursor-not-allowed bg-muted/10 border-border/40'
              : engineInfo.selected_engine === 'docker'
                ? 'border-primary/50 bg-primary/15 shadow-sm ring-1 ring-primary/40 cursor-pointer'
                : 'border-border/60 bg-muted/20 hover:bg-muted/40 cursor-pointer'
          ]"
          @click="handleSelectEngine('docker')"
        >
          <div class="flex items-center justify-between mb-1.5">
            <span class="text-xs font-bold text-foreground flex items-center gap-1.5">
              <Boxes class="w-3.5 h-3.5 text-sky-400" /> Docker
            </span>
            <Check
              v-if="engineInfo.docker_found && engineInfo.selected_engine === 'docker'"
              class="w-3.5 h-3.5 text-primary"
            />
            <span
              v-else-if="!engineInfo.docker_found"
              class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-muted/70 text-muted-foreground/90 border border-border/60"
            >
              Chưa cài đặt
            </span>
          </div>
          <p class="text-[11px] text-muted-foreground leading-relaxed">
            Sử dụng Docker Engine daemon tiêu chuẩn có sẵn trên máy tính cá nhân.
          </p>
          <span v-if="!engineInfo.docker_found" class="text-[10px] text-muted-foreground/80 block mt-1.5">
            Chưa cài đặt trên máy trạm (không thể chọn)
          </span>
        </div>
      </div>

      <!-- Host Engine Detection Status -->
      <div class="rounded-xl border border-border/70 bg-card/60 p-3.5 space-y-2">
        <div class="text-xs font-semibold text-foreground flex items-center justify-between">
          <span>Trạng thái phát hiện engine trên máy trạm:</span>
          <span
            :class="[
              'text-[11px] font-mono px-2 py-0.5 rounded-full border flex items-center gap-1',
              engineInfo.active_engine === 'none'
                ? 'bg-amber-500/15 text-amber-400 border-amber-500/30'
                : 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
            ]"
            data-testid="active-engine-badge"
          >
            <span
              :class="[
                'w-1.5 h-1.5 rounded-full animate-pulse',
                engineInfo.active_engine === 'none' ? 'bg-amber-400' : 'bg-emerald-400'
              ]"
            ></span>
            Đang kích hoạt: {{ engineInfo.active_engine.toUpperCase() }}
          </span>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs pt-1">
          <!-- Podman Status -->
          <div class="flex items-center justify-between p-2 rounded-lg bg-muted/20 border border-border/50">
            <span class="text-muted-foreground">Podman:</span>
            <span v-if="engineInfo.podman_found" class="font-mono text-emerald-400 font-medium">
              {{ engineInfo.podman_version || "Đã cài đặt" }}
            </span>
            <span v-else class="text-muted-foreground/60 italic">Chưa cài đặt</span>
          </div>

          <!-- Docker Status -->
          <div class="flex items-center justify-between p-2 rounded-lg bg-muted/20 border border-border/50">
            <span class="text-muted-foreground">Docker:</span>
            <span v-if="engineInfo.docker_found" class="font-mono text-emerald-400 font-medium">
              {{ engineInfo.docker_version || "Đã cài đặt" }}
            </span>
            <span v-else class="text-muted-foreground/60 italic">Chưa cài đặt</span>
          </div>
        </div>
      </div>
    </CardContent>
  </Card>
</template>
