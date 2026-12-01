<script setup lang="ts">
import { Palette, Check, Minus, Plus, RotateCcw } from "lucide-vue-next";
import { Card, CardHeader, CardDescription, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import FontFamilyCombobox from "./FontFamilyCombobox.vue";

const props = defineProps<{
  selectedTheme: string;
  selectedFontSize: string;
  customFontSizeInput: string;
  selectedFontFamily: string;
  systemFonts: string[];
  isLoadingFonts: boolean;
}>();

const emit = defineEmits<{
  (e: "update:fontSize", value: string): void;
  (e: "update:customFontSizeInput", value: string): void;
  (e: "update:fontFamily", value: string): void;
  (e: "adjustFontSize", delta: number): void;
  (e: "resetFontSize"): void;
  (e: "handleFontSizeInput"): void;
  (e: "handleFontSizeBlur"): void;
  (e: "reloadFonts"): void;
}>();
</script>

<template>
  <Card class="border-border/70 bg-card/50 backdrop-blur-sm" data-testid="settings-appearance-card">
    <CardHeader class="pb-3">
      <div class="flex items-center gap-2 text-primary font-semibold text-sm">
        <Palette class="w-4 h-4" />
        <span>Giao Diện & Hiển Thị (Appearance)</span>
      </div>
      <CardDescription class="text-xs">
        Tùy chỉnh chủ đề màu sắc, cỡ chữ và kiểu phông chữ cho toàn bộ ứng dụng
      </CardDescription>
    </CardHeader>
    <CardContent class="space-y-6 pt-2">
      <!-- Top Row: Theme & Font Size (2 Columns Grid) -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
        <!-- 1. Theme Selector -->
        <div class="p-4 rounded-xl border border-border/60 bg-muted/20 space-y-3">
          <div class="flex items-center justify-between">
            <label class="text-xs font-semibold text-foreground/90 flex items-center gap-1.5">
              <Palette class="w-3.5 h-3.5 text-primary" />
              Chủ đề màu sắc (Theme)
            </label>
            <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-primary/20 text-primary font-semibold">
              Midnight Ice
            </span>
          </div>
          <div
            data-testid="theme-midnight-ice-option"
            class="flex items-center justify-between gap-3 p-3 rounded-xl border border-primary/40 bg-primary/10 shadow-sm cursor-pointer select-none"
          >
            <div class="flex items-center gap-2.5 min-w-0">
              <div class="w-6 h-6 rounded-lg bg-[#090E1A] border border-[#1E293B] flex items-center justify-center shrink-0">
                <div class="w-2.5 h-2.5 rounded-full bg-[#93C5FD]"></div>
              </div>
              <div class="min-w-0">
                <div class="text-xs font-semibold text-foreground truncate">Midnight Ice (Baby Blue)</div>
                <div class="text-[10px] text-muted-foreground truncate">Chủ đề tối mặc định chuẩn AAA</div>
              </div>
            </div>
            <span class="text-primary text-xs font-bold flex items-center gap-1 shrink-0">
              <Check class="w-3.5 h-3.5" /> Mặc định
            </span>
          </div>
        </div>

        <!-- 2. Font Size (Live instant update) -->
        <div class="p-4 rounded-xl border border-border/60 bg-muted/20 space-y-3">
          <div class="flex items-center justify-between pb-0.5">
            <label class="text-xs font-semibold text-foreground/90 block">
              Cỡ chữ ứng dụng (Font Size)
            </label>
            <span class="text-[11px] font-mono text-muted-foreground">
              Đang dùng: <span class="text-primary font-semibold">{{ selectedFontSize === 'system' ? `Theo hệ thống (${customFontSizeInput}px)` : selectedFontSize }}</span>
            </span>
          </div>

          <div class="flex flex-wrap items-center gap-3 pt-0.5">
            <!-- Ô điền cỡ chữ (Input & Stepper - áp dụng ngay) -->
            <div class="flex items-center gap-1.5 bg-card/70 border border-border/70 rounded-lg p-1" data-testid="font-size-input-container">
              <span class="text-[11px] text-muted-foreground pl-2 pr-0.5 select-none font-medium">Điền cỡ:</span>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                class="h-7 w-7 p-0 text-muted-foreground hover:text-foreground hover:bg-muted/50 rounded cursor-pointer"
                title="Giảm 1px"
                data-testid="decrease-font-size-btn"
                @click="emit('adjustFontSize', -1)"
              >
                <Minus class="w-3.5 h-3.5" />
              </Button>
              <div class="relative w-16">
                <Input
                  :model-value="customFontSizeInput"
                  data-testid="custom-font-size-input"
                  type="number"
                  min="10"
                  max="24"
                  step="1"
                  class="h-7 text-xs text-center font-mono bg-muted/40 border-border/60 px-1 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                  @update:model-value="(v) => emit('update:customFontSizeInput', String(v))"
                  @input="emit('handleFontSizeInput')"
                  @blur="emit('handleFontSizeBlur')"
                  @keydown.enter="emit('handleFontSizeBlur')"
                />
                <span class="absolute right-1.5 top-1/2 -translate-y-1/2 text-[10px] text-muted-foreground pointer-events-none">px</span>
              </div>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                class="h-7 w-7 p-0 text-muted-foreground hover:text-foreground hover:bg-muted/50 rounded cursor-pointer"
                title="Tăng 1px"
                data-testid="increase-font-size-btn"
                @click="emit('adjustFontSize', 1)"
              >
                <Plus class="w-3.5 h-3.5" />
              </Button>
            </div>

            <!-- Nút khôi phục cỡ chữ mặc định theo hệ thống -->
            <Button
              v-if="selectedFontSize !== 'system'"
              type="button"
              size="sm"
              variant="outline"
              class="h-8 text-xs border-border/60 hover:bg-muted/30 text-muted-foreground hover:text-foreground cursor-pointer flex items-center gap-1.5"
              data-testid="reset-font-size-btn"
              @click="emit('resetFontSize')"
            >
              <RotateCcw class="w-3.5 h-3.5" />
              Theo hệ thống
            </Button>
          </div>
        </div>
      </div>

      <!-- Bottom Row: Font Family Combobox -->
      <div class="pt-3 border-t border-border/50">
        <FontFamilyCombobox
          :model-value="selectedFontFamily"
          :system-fonts="systemFonts"
          :is-loading-fonts="isLoadingFonts"
          @update:model-value="(v) => emit('update:fontFamily', v)"
          @reload-fonts="emit('reloadFonts')"
        />
      </div>
    </CardContent>
  </Card>
</template>
