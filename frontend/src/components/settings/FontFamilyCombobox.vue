<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted } from "vue";
import { Type, ChevronsUpDown, Search, RefreshCw, Check } from "lucide-vue-next";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import {
  defaultFontFamilies,
  resolveFontCss,
  getDisplayFontName,
} from "./types";

const props = defineProps<{
  modelValue: string;
  systemFonts: string[];
  isLoadingFonts: boolean;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: string): void;
  (e: "reloadFonts"): void;
}>();

const isComboboxOpen = ref(false);
const comboboxRef = ref<HTMLElement | null>(null);
const fontSearchQuery = ref("");

const filteredDefaultFonts = computed(() => {
  const q = fontSearchQuery.value.trim().toLowerCase();
  if (!q) return defaultFontFamilies;
  return defaultFontFamilies.filter(
    (f) => f.label.toLowerCase().includes(q) || f.description.toLowerCase().includes(q)
  );
});

const filteredSystemFonts = computed(() => {
  const q = fontSearchQuery.value.trim().toLowerCase();
  if (!q) {
    return props.systemFonts.slice(0, 60);
  }
  return props.systemFonts.filter((f) => f.toLowerCase().includes(q)).slice(0, 80);
});

const canAddCustomFont = computed(() => {
  const q = fontSearchQuery.value.trim();
  if (!q) return false;
  const matchDefault = defaultFontFamilies.some(
    (f) => f.label.toLowerCase() === q.toLowerCase() || f.value.toLowerCase() === q.toLowerCase()
  );
  return !matchDefault;
});

function toggleCombobox() {
  isComboboxOpen.value = !isComboboxOpen.value;
  if (isComboboxOpen.value) {
    nextTick(() => {
      comboboxRef.value?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    });
  }
}

function selectFont(family: string) {
  emit("update:modelValue", family);
  fontSearchQuery.value = "";
  isComboboxOpen.value = false;
}

function selectCustomQueryFont() {
  const q = fontSearchQuery.value.trim();
  if (q) {
    emit("update:modelValue", q);
    fontSearchQuery.value = "";
    isComboboxOpen.value = false;
  }
}

function handleClickOutside(event: MouseEvent) {
  if (comboboxRef.value && !comboboxRef.value.contains(event.target as Node)) {
    isComboboxOpen.value = false;
  }
}

onMounted(() => {
  document.addEventListener("click", handleClickOutside);
});

onUnmounted(() => {
  document.removeEventListener("click", handleClickOutside);
});
</script>

<template>
  <div class="p-4 rounded-xl border border-border/60 bg-muted/20 space-y-3">
    <div class="flex items-center justify-between pb-0.5">
      <label class="text-xs font-semibold text-foreground/90 flex items-center gap-1.5">
        <Type class="w-3.5 h-3.5 text-primary shrink-0" />
        <span>Phông chữ hiển thị (Font Family)</span>
      </label>
      <span class="text-[11px] font-mono text-muted-foreground">
        Đang dùng: <span class="text-primary font-semibold">{{ getDisplayFontName(modelValue) }}</span>
      </span>
    </div>

    <!-- Select-Combobox Component Container -->
    <div ref="comboboxRef" class="relative w-full" data-testid="font-family-combobox">
      <!-- Combobox Trigger Bar -->
      <div
        data-testid="font-combobox-trigger"
        :class="[
          'w-full flex items-center justify-between gap-2 px-3 py-2 rounded-xl border bg-card/70 transition-all cursor-pointer select-none text-xs',
          isComboboxOpen
            ? 'border-primary/50 ring-2 ring-primary/20 shadow-md'
            : 'border-border/70 hover:border-primary/40 hover:bg-card/90'
        ]"
        @click="toggleCombobox"
      >
        <div class="flex items-center gap-2.5 min-w-0 flex-1">
          <Type class="w-4 h-4 text-primary shrink-0" />
          <span
            class="font-semibold text-foreground truncate text-xs"
            :style="{ fontFamily: resolveFontCss(modelValue) }"
          >
            {{ getDisplayFontName(modelValue) }}
          </span>
          <span class="text-[10px] text-muted-foreground truncate hidden sm:inline">
            — {{ defaultFontFamilies.find(f => f.value.toLowerCase() === modelValue.toLowerCase())?.description || 'Phông tùy biến' }}
          </span>
        </div>

        <div class="flex items-center gap-1.5 shrink-0 text-muted-foreground">
          <ChevronsUpDown class="w-4 h-4 text-muted-foreground" />
        </div>
      </div>

      <!-- Combobox Popover Dropdown Panel (Lazy rendered with v-if for performance) -->
      <div
        v-if="isComboboxOpen"
        data-testid="font-combobox-dropdown"
        class="mt-2 w-full z-30 rounded-xl border border-border bg-[#21222c] shadow-2xl p-2.5 space-y-3 max-h-96 overflow-y-auto"
      >
        <!-- Search inside combobox -->
        <div class="relative">
          <Search class="w-3.5 h-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-muted-foreground pointer-events-none" />
          <Input
            v-model="fontSearchQuery"
            data-testid="font-combobox-search-input"
            placeholder="Tìm phông mặc định hoặc phông trên máy tính..."
            class="h-8 text-xs bg-muted/30 border-border/60 pl-8 pr-3"
            @click.stop
          />
        </div>

        <!-- Option: Custom font input matching current query -->
        <div v-if="canAddCustomFont" class="p-1">
          <button
            type="button"
            data-testid="font-custom-apply-btn"
            class="w-full flex items-center justify-between p-2 rounded-lg bg-primary/10 border border-primary/30 text-primary text-xs hover:bg-primary/20 cursor-pointer"
            @click="selectCustomQueryFont"
          >
            <span class="truncate">Áp dụng phông tùy chỉnh: <strong>"{{ fontSearchQuery }}"</strong></span>
            <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-primary/20">Chọn</span>
          </button>
        </div>

        <!-- Group 1: 4 Phông chữ mặc định -->
        <div class="space-y-1">
          <div class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground px-2 py-0.5">
            Phông chữ mặc định
          </div>
          <div class="space-y-1" data-testid="default-fonts-list">
            <button
              v-for="font in filteredDefaultFonts"
              :key="font.id"
              :data-testid="`default-font-${font.id}`"
              type="button"
              :class="[
                'w-full flex items-center justify-between px-2.5 py-1.5 rounded-lg border text-left transition-all cursor-pointer select-none',
                modelValue.toLowerCase() === font.value.toLowerCase() || (modelValue === 'default' && font.id === 'sans-serif')
                  ? 'border-primary/50 bg-primary/15 text-foreground ring-1 ring-primary/30'
                  : 'border-transparent hover:bg-muted/30 text-foreground/90'
              ]"
              @click="selectFont(font.value)"
            >
              <div class="flex items-center gap-2.5 min-w-0">
                <span class="text-xs font-semibold" :style="{ fontFamily: font.font }">
                  {{ font.label }}
                </span>
                <span class="text-[10px] px-1.5 py-0.2 rounded bg-muted text-muted-foreground">
                  {{ font.tag }}
                </span>
                <span class="text-[11px] text-muted-foreground hidden xl:inline" :style="{ fontFamily: font.font }">
                  Aa Bb Gg 012
                </span>
              </div>
              <Check
                v-if="modelValue.toLowerCase() === font.value.toLowerCase() || (modelValue === 'default' && font.id === 'sans-serif')"
                class="w-3.5 h-3.5 text-primary shrink-0"
              />
            </button>
          </div>
        </div>

        <!-- Group 2: Phông chữ hệ thống máy trạm (System Fonts) -->
        <div class="space-y-1 pt-1 border-t border-border/50">
          <div class="flex items-center justify-between px-2 py-0.5">
            <span class="text-[10px] font-mono uppercase tracking-wider text-muted-foreground">
              Phông chữ hệ thống máy trạm ({{ systemFonts.length }})
            </span>
            <Button
              size="sm"
              variant="ghost"
              class="h-5 px-1.5 text-[10px] text-muted-foreground hover:text-foreground cursor-pointer flex items-center gap-1"
              :disabled="isLoadingFonts"
              @click.stop="emit('reloadFonts')"
            >
              <RefreshCw :class="['w-2.5 h-2.5', isLoadingFonts ? 'animate-spin' : '']" />
              Quét lại
            </Button>
          </div>

          <div v-if="filteredSystemFonts.length === 0" class="text-center py-3 text-xs text-muted-foreground italic">
            {{ isLoadingFonts ? "Đang quét danh sách font trên máy..." : "Không tìm thấy font phù hợp" }}
          </div>
          <div v-else class="space-y-1" data-testid="system-fonts-combobox-list">
            <button
              v-for="font in filteredSystemFonts"
              :key="font"
              :data-testid="`system-font-item-${font}`"
              type="button"
              :class="[
                'w-full flex items-center justify-between p-2 rounded-lg border text-left transition-all cursor-pointer select-none',
                modelValue === font
                  ? 'border-primary/50 bg-primary/15 text-foreground ring-1 ring-primary/30'
                  : 'border-transparent hover:bg-muted/30 text-foreground/90'
              ]"
              @click="selectFont(font)"
            >
              <div class="flex items-center gap-2.5 min-w-0">
                <span class="text-xs truncate font-medium" :style="{ fontFamily: font }">
                  {{ font }}
                </span>
                <span class="text-[11px] text-muted-foreground/70 truncate hidden xl:inline" :style="{ fontFamily: font }">
                  Aa Bb Gg 012
                </span>
              </div>
              <Check v-if="modelValue === font" class="w-3.5 h-3.5 text-primary shrink-0" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
