<script setup lang="ts">
import { Activity, ShieldCheck, Info } from "lucide-vue-next";
import { Card, CardHeader, CardDescription, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import type { TelemetryInfo } from "../../../bindings/devtool/internal/domain/models";

defineProps<{
  telemetryInfo: TelemetryInfo;
}>();

const emit = defineEmits<{
  (e: "toggleMaster"): void;
  (e: "toggleTracing"): void;
  (e: "toggleProfiling"): void;
  (e: "togglePprof"): void;
}>();
</script>

<template>
  <Card class="border-border/70 bg-card/50 backdrop-blur-sm" data-testid="settings-telemetry-card">
    <CardHeader class="pb-3">
      <div class="flex items-center gap-2 text-primary font-semibold text-sm">
        <Activity class="w-4 h-4" />
        <span>Telemetry & Chẩn Đoán (Developer Observability)</span>
      </div>
      <CardDescription class="text-xs">
        Cơ chế theo dõi hiệu năng dành riêng cho nhà phát triển (OpenTelemetry OTLP & Pyroscope)
      </CardDescription>
    </CardHeader>
    <CardContent class="space-y-4 pt-1">
      <!-- Case A: Production Release Build -->
      <div
        v-if="telemetryInfo.is_production_build"
        data-testid="telemetry-prod-banner"
        class="rounded-xl border border-emerald-500/30 bg-emerald-500/10 p-4 space-y-2 text-xs"
      >
        <div class="flex items-center gap-2 text-emerald-400 font-bold text-sm">
          <ShieldCheck class="w-5 h-5 text-emerald-400 shrink-0" />
          <span>Bản Phát Hành Chính Thức (Production Release)</span>
        </div>
        <p class="text-muted-foreground leading-relaxed">
          Theo nguyên tắc <strong class="text-foreground">Zero-Cloud & 100% Local Privacy</strong>, toàn bộ các cơ chế Telemetry,
          Tracing từ xa và Cloud Collector đều bị vô hiệu hoá vĩnh viễn trong bản phát hành này. Dữ liệu của bạn được bảo mật tuyệt đối tại máy trạm cá nhân.
        </p>
      </div>

      <!-- Case B: Development Build (Configurable) -->
      <div v-else class="space-y-4" data-testid="telemetry-dev-controls">
        <div class="rounded-xl border border-cyan-500/30 bg-cyan-500/10 p-3 text-xs text-muted-foreground flex items-start gap-2.5">
          <Info class="w-4 h-4 text-cyan-400 shrink-0 mt-0.5" />
          <div>
            <strong class="text-foreground">Bản Build Phát Triển (Development Build):</strong>
            Các tính năng bên dưới chỉ dùng nội bộ để đo lường độ trễ RPC và CPU flamegraph profiling trong quá trình debug. Mặc định vẫn luôn tắt.
          </div>
        </div>

        <!-- Master Toggle -->
        <div class="flex items-center justify-between p-3 rounded-xl border border-border/70 bg-muted/20">
          <div>
            <div class="text-xs font-bold text-foreground">Kích hoạt Developer Telemetry (Master Switch)</div>
            <div class="text-[11px] text-muted-foreground">Bật tổng thể cho các công cụ giám sát nội bộ</div>
          </div>
          <Button
            size="sm"
            data-testid="telemetry-master-toggle"
            :variant="telemetryInfo.master_enabled ? 'default' : 'outline'"
            class="cursor-pointer text-xs"
            @click="emit('toggleMaster')"
          >
            {{ telemetryInfo.master_enabled ? 'Đang Bật' : 'Đang Tắt' }}
          </Button>
        </div>

        <!-- Granular Toggles -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <!-- Tracing -->
          <div class="p-3 rounded-xl border border-border/60 bg-muted/10 space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-foreground">OTLP Tracing</span>
              <input
                type="checkbox"
                data-testid="telemetry-tracing-checkbox"
                class="rounded cursor-pointer accent-primary"
                :checked="telemetryInfo.tracing_enabled"
                @change="emit('toggleTracing')"
              />
            </div>
            <div class="text-[10px] text-muted-foreground">OpenTelemetry gRPC traces (Port 4317)</div>
          </div>

          <!-- Profiling -->
          <div class="p-3 rounded-xl border border-border/60 bg-muted/10 space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-foreground">Pyroscope Profiling</span>
              <input
                type="checkbox"
                data-testid="telemetry-profiling-checkbox"
                class="rounded cursor-pointer accent-primary"
                :checked="telemetryInfo.profiling_enabled"
                @change="emit('toggleProfiling')"
              />
            </div>
            <div class="text-[10px] text-muted-foreground">Continuous CPU / Heap profiling (Port 4040)</div>
          </div>

          <!-- pprof -->
          <div class="p-3 rounded-xl border border-border/60 bg-muted/10 space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-foreground">Go net/http/pprof</span>
              <input
                type="checkbox"
                data-testid="telemetry-pprof-checkbox"
                class="rounded cursor-pointer accent-primary"
                :checked="telemetryInfo.pprof_enabled"
                @change="emit('togglePprof')"
              />
            </div>
            <div class="text-[10px] text-muted-foreground">Live heap/goroutine debugging (Port 6060)</div>
          </div>
        </div>
      </div>
    </CardContent>
  </Card>
</template>
