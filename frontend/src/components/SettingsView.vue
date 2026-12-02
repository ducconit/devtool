<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from "vue";
import { Settings, Sliders, Palette, Boxes, Activity, Bell, Download } from "lucide-vue-next";
import { Events } from "@wailsio/runtime";
import { toast } from "vue-sonner";
import {
  GetAllSettings,
  SetSetting,
  GetContainerEngineInfo,
  GetTelemetryInfo,
  GetSystemFonts,
  GetGeneralSettings,
  SetAutostart,
  SetRunInBackground,
  SetStartMinimized,
  GetNotificationSettings,
  UpdateNotificationSettings,
  SendTestNotification,
  GetUpdateSettings,
  UpdateUpdateSettings,
  GetUpdateStatus,
  CheckForUpdates,
  ApplyUpdate,
} from "../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  ContainerEngineInfo,
  TelemetryInfo,
  GeneralSettings as GeneralSettingsModel,
  NotificationSettings as NotificationSettingsModel,
  UpdateSettings as UpdateSettingsModel,
  UpdateStatus as UpdateStatusModel,
} from "../../bindings/devtool/internal/domain/models";
import type { SettingsTabId, SettingsTabItem } from "./settings/types";
import { resolveFontCss } from "./settings/types";
import GeneralSettings from "./settings/GeneralSettings.vue";
import AppearanceSettings from "./settings/AppearanceSettings.vue";
import EngineSettings from "./settings/EngineSettings.vue";
import TelemetrySettings from "./settings/TelemetrySettings.vue";
import NotificationSettings from "./settings/NotificationSettings.vue";
import UpdateSettings from "./settings/UpdateSettings.vue";

const props = defineProps<{
  initialSubTab?: SettingsTabId;
}>();

const emit = defineEmits<{
  (e: "update-status-changed", status: UpdateStatusModel): void;
}>();

// -----------------------------------------------------------------------------
// 0. Vertical Tab Navigation State
// -----------------------------------------------------------------------------
const activeSubTab = ref<SettingsTabId>(props.initialSubTab ?? "general");

watch(
  () => props.initialSubTab,
  (next) => {
    if (next) {
      activeSubTab.value = next;
    }
  },
);

const settingsTabs = computed<SettingsTabItem[]>(() => [
  {
    id: "general",
    label: "Cài Đặt Chung",
    description: "Khởi động cùng hệ thống, chạy ngầm & khay",
    icon: Sliders,
  },
  {
    id: "appearance",
    label: "Giao Diện & Hiển Thị",
    description: "Chủ đề Midnight Ice, cỡ chữ & phông chữ",
    icon: Palette,
  },
  {
    id: "engine",
    label: "Engine Ảo Hoá",
    description: "Podman & Docker containers",
    icon: Boxes,
  },
  {
    id: "telemetry",
    label: "Telemetry & Chẩn Đoán",
    description: "Developer Observability (OTLP, pprof)",
    icon: Activity,
  },
  {
    id: "notifications",
    label: "Thông Báo & Cảnh Báo",
    description: "Chuông báo, desktop push & webhook",
    icon: Bell,
  },
  {
    id: "updates",
    label: "Cập Nhật Ứng Dụng",
    description: "Tự động kiểm tra, thông báo & nâng cấp",
    icon: Download,
  },
]);

// -----------------------------------------------------------------------------
// 0.5. General Settings State (Autostart, Run in background, Start Minimized)
// -----------------------------------------------------------------------------
const generalSettings = ref<GeneralSettingsModel>({
  autostart_enabled: false,
  run_in_background: true,
  start_minimized: false,
});

async function loadGeneralSettings() {
  try {
    const res = await GetGeneralSettings();
    if (res) {
      generalSettings.value = res;
    }
  } catch (err) {
    console.warn("Failed to load general settings:", err);
  }
}

async function toggleAutostart() {
  const next = !generalSettings.value.autostart_enabled;
  generalSettings.value.autostart_enabled = next;
  try {
    await SetAutostart(next);
  } catch (err) {
    generalSettings.value.autostart_enabled = !next;
    notifyError("Lỗi khi cập nhật tự động khởi động", err);
  }
}

async function toggleRunInBackground() {
  const next = !generalSettings.value.run_in_background;
  generalSettings.value.run_in_background = next;
  generalSettings.value.start_minimized = next;
  try {
    await SetRunInBackground(next);
    await SetStartMinimized(next);
  } catch (err) {
    generalSettings.value.run_in_background = !next;
    generalSettings.value.start_minimized = !next;
    notifyError("Lỗi khi cập nhật cài đặt chạy ngầm", err);
  }
}

// -----------------------------------------------------------------------------
// 0.6. Notification Settings State
// -----------------------------------------------------------------------------
const notificationSettings = ref<NotificationSettingsModel>({
  desktop_enabled: true,
  sound_enabled: true,
  min_level: "all",
  webhook_url: "",
});
const isSavingNotifications = ref(false);

async function loadNotificationSettings() {
  try {
    const res = await GetNotificationSettings();
    if (res) {
      notificationSettings.value = res;
    }
  } catch (err) {
    console.warn("Failed to load notification settings:", err);
  }
}

async function handleUpdateNotificationSettings(updated: NotificationSettingsModel) {
  notificationSettings.value = updated;
  if (!isWailsRuntimeAvailable()) return;
  isSavingNotifications.value = true;
  try {
    await UpdateNotificationSettings(updated);
    toast.success("Đã cập nhật cài đặt thông báo");
  } catch (err) {
    notifyError("Không thể lưu cài đặt thông báo", err);
  } finally {
    isSavingNotifications.value = false;
  }
}

async function handleSendTestNotification(level: string) {
  if (!isWailsRuntimeAvailable()) {
    toast.success("Đã phát thông báo thử nghiệm (mock)!");
    return;
  }
  try {
    await SendTestNotification(
      `Thử Nghiệm Thông Báo (${level.toUpperCase()})`,
      `DevTool đã gửi thông báo thử nghiệm thành công lúc ${new Date().toLocaleTimeString()}`,
      level,
      "system"
    );
    toast.success("Đã phát thông báo thử nghiệm!");
  } catch (err) {
    notifyError("Lỗi khi gửi thông báo thử nghiệm", err);
  }
}

// -----------------------------------------------------------------------------
// 0.7. Auto-Update Settings & Status State
// -----------------------------------------------------------------------------
const appVersionFallback = typeof __APP_VERSION__ !== "undefined" ? __APP_VERSION__.replace(/^v/i, "") : "0.1.0";
const updateSettings = ref<UpdateSettingsModel>({
  auto_check: true,
  auto_update: false,
  check_interval_hours: 6,
  include_prerelease: false,
});
const updateStatus = ref<UpdateStatusModel>({
  state: "idle",
  current_version: appVersionFallback,
  progress_percent: 0,
  message: "Sẵn sàng kiểm tra cập nhật",
});
const isCheckingUpdates = ref(false);
const isApplyingUpdate = ref(false);
const isSavingUpdateSettings = ref(false);
let unwatchUpdateStatusEvent: (() => void) | null = null;

function setUpdateStatus(next: UpdateStatusModel) {
  updateStatus.value = next;
  emit("update-status-changed", next);
}

async function loadUpdateState() {
  try {
    const [cfg, st] = await Promise.all([GetUpdateSettings(), GetUpdateStatus()]);
    if (cfg) updateSettings.value = cfg;
    if (st && typeof st.state === "string") setUpdateStatus(st);
  } catch (err) {
    console.warn("Failed to load update settings/status:", err);
  }
}

async function handleUpdateUpdateSettings(updated: UpdateSettingsModel) {
  const prev = { ...updateSettings.value };
  updateSettings.value = updated;
  isSavingUpdateSettings.value = true;
  try {
    const saved = await UpdateUpdateSettings(updated);
    if (saved) updateSettings.value = saved;
    toast.success("Đã lưu cấu hình cập nhật");
  } catch (err) {
    if (!isWailsRuntimeAvailable()) {
      toast.success("Đã lưu cấu hình cập nhật");
      return;
    }
    updateSettings.value = prev;
    notifyError("Không thể lưu cấu hình cập nhật", err);
  } finally {
    isSavingUpdateSettings.value = false;
  }
}

async function handleCheckUpdatesNow() {
  isCheckingUpdates.value = true;
  setUpdateStatus({
    ...updateStatus.value,
    state: "checking",
    last_error: "",
    message: "Đang kiểm tra phiên bản mới...",
  });
  try {
    const res = await CheckForUpdates();
    if (res) {
      const nextStatus: UpdateStatusModel = {
        state: res.update_available ? "available" : "up_to_date",
        current_version: res.current_version || updateStatus.value.current_version,
        progress_percent: 0,
        last_error: "",
        last_checked_at: res.checked_at,
        latest: res,
        message: res.update_available
          ? `Có bản cập nhật mới: v${res.latest_version}`
          : `Bạn đang dùng phiên bản mới nhất (v${res.current_version || updateStatus.value.current_version})`,
      };
      setUpdateStatus(nextStatus);
      if (res.update_available) {
        toast.info(`Có bản cập nhật mới: DevTool v${res.latest_version}`);
      } else {
        toast.success("DevTool đang ở phiên bản mới nhất");
      }
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : "Không thể kiểm tra cập nhật";
    setUpdateStatus({
      ...updateStatus.value,
      state: "error",
      last_error: msg,
      message: "Không thể kiểm tra cập nhật",
    });
    notifyError("Lỗi khi kiểm tra cập nhật", err);
  } finally {
    isCheckingUpdates.value = false;
  }
}

async function handleApplyUpdateNow() {
  isApplyingUpdate.value = true;
  setUpdateStatus({
    ...updateStatus.value,
    state: "applying",
    progress_percent: 85,
    last_error: "",
    message: "Đang tải và cài đặt bản cập nhật...",
  });
  try {
    const res = await ApplyUpdate();
    if (res && res.success) {
      setUpdateStatus({
        ...updateStatus.value,
        state: "applied",
        progress_percent: 100,
        last_error: "",
        message: res.message || `Đã cập nhật lên DevTool v${res.new_version}. Khởi động lại để sử dụng.`,
      });
      toast.success(res.message || "Đã cập nhật thành công!");
    }
  } catch (err) {
    const msg = err instanceof Error ? err.message : "Cập nhật thất bại";
    setUpdateStatus({
      ...updateStatus.value,
      state: "error",
      last_error: msg,
      message: "Cập nhật thất bại",
    });
    notifyError("Lỗi khi cài đặt bản cập nhật", err);
  } finally {
    isApplyingUpdate.value = false;
  }
}

// -----------------------------------------------------------------------------
// 1. Appearance Settings State
// -----------------------------------------------------------------------------
const selectedTheme = ref("midnight-ice");
const selectedFontSize = ref("system");
const customFontSizeInput = ref("16");
const selectedFontFamily = ref("sans-serif");
const systemFonts = ref<string[]>([]);
const isLoadingFonts = ref(false);

function isWailsRuntimeAvailable(): boolean {
  if (typeof window === "undefined") return false;
  const port = window.location.port;
  if (port === "4173" || port === "5173" || port === "3000") return false;
  return true;
}

function notifyError(title: string, err: any) {
  console.warn(title, err);
  if (!isWailsRuntimeAvailable()) {
    return;
  }
  const str = String(err?.message || err || "");
  if (
    str.includes("runtime") ||
    str.includes("not available") ||
    str.includes("call") ||
    str.includes("undefined") ||
    str.includes("404") ||
    str.includes("<!DOCTYPE")
  ) {
    return;
  }
  toast.error(title);
}

function getSystemBaseFontSize(): number {
  if (typeof window === "undefined") return 16;
  const computed = parseFloat(window.getComputedStyle(document.documentElement).fontSize) || 16;
  return Math.round(computed);
}

function applyFontSizeLocally(size: string | number) {
  if (!size || size === "system" || size === "default") {
    selectedFontSize.value = "system";
    document.documentElement.style.fontSize = "";
    const sysPx = getSystemBaseFontSize();
    customFontSizeInput.value = String(sysPx);
    return "system";
  }

  let num = typeof size === "number" ? size : parseFloat(String(size));
  if (isNaN(num)) {
    return applyFontSizeLocally("system");
  }
  if (num < 10) num = 10;
  if (num > 24) num = 24;

  const formatted = `${num}px`;
  selectedFontSize.value = formatted;
  customFontSizeInput.value = String(num);
  document.documentElement.style.fontSize = formatted;
  return formatted;
}

async function applyFontSize(size: string | number) {
  const formatted = applyFontSizeLocally(size);
  if (formatted === "system") {
    localStorage.removeItem("devtool_font_size");
  } else {
    localStorage.setItem("devtool_font_size", formatted);
  }
  try {
    await SetSetting("font_size", formatted);
  } catch (err) {
    notifyError("Lỗi khi lưu thiết lập cỡ chữ", err);
  }
}

function handleFontSizeInput() {
  const val = parseFloat(customFontSizeInput.value);
  if (!isNaN(val) && val >= 10 && val <= 24) {
    applyFontSizeLocally(val);
  }
}

function handleFontSizeBlur() {
  let val = parseFloat(customFontSizeInput.value);
  if (isNaN(val)) val = getSystemBaseFontSize();
  if (val < 10) val = 10;
  if (val > 24) val = 24;
  applyFontSize(val);
}

function adjustFontSize(delta: number) {
  const current = parseFloat(customFontSizeInput.value) || getSystemBaseFontSize();
  let next = current + delta;
  if (next < 10) next = 10;
  if (next > 24) next = 24;
  applyFontSize(next);
}

function resetFontSize() {
  applyFontSize("system");
}

function applyFontFamilyLocally(family: string) {
  selectedFontFamily.value = family;
  const cssFont = resolveFontCss(family);
  document.documentElement.style.setProperty("--app-font-family", cssFont);
  if (family !== "sans-serif" && family !== "default") {
    document.body.style.fontFamily = cssFont;
  } else {
    document.body.style.fontFamily = "";
  }
}

async function applyFontFamily(family: string) {
  applyFontFamilyLocally(family);
  localStorage.setItem("devtool_font_family", family);
  try {
    await SetSetting("font_family", family);
  } catch (err) {
    notifyError("Lỗi khi lưu thiết lập phông chữ", err);
  }
}

async function loadSystemFonts() {
  isLoadingFonts.value = true;
  try {
    const list = await GetSystemFonts();
    if (list && list.length > 0) {
      systemFonts.value = list;
    }
  } catch (err) {
    console.warn("Failed to load system fonts:", err);
  } finally {
    isLoadingFonts.value = false;
  }
}

// -----------------------------------------------------------------------------
// 2. Container Engine State
// -----------------------------------------------------------------------------
const engineInfo = ref<ContainerEngineInfo>({
  selected_engine: "auto",
  active_engine: "docker",
  docker_found: true,
  docker_version: "Docker version 29.7.2",
  podman_found: false,
  podman_version: "",
});

const isCheckingEngine = ref(false);

async function loadEngineInfo() {
  isCheckingEngine.value = true;
  try {
    const res = await GetContainerEngineInfo();
    if (res) {
      engineInfo.value = res;
    }
  } catch (err) {
    console.warn("Failed to load engine info:", err);
  } finally {
    isCheckingEngine.value = false;
  }
}

async function setContainerEngine(engine: string) {
  if (engine === "podman" && !engineInfo.value.podman_found) {
    return;
  }
  if (engine === "docker" && !engineInfo.value.docker_found) {
    return;
  }
  engineInfo.value.selected_engine = engine;
  try {
    await SetSetting("container_engine", engine);
    await loadEngineInfo();
  } catch (err) {
    notifyError("Lỗi khi lưu cấu hình engine", err);
  }
}

// -----------------------------------------------------------------------------
// 3. Telemetry State
// -----------------------------------------------------------------------------
const telemetryInfo = ref<TelemetryInfo>({
  is_production_build: false,
  master_enabled: false,
  tracing_enabled: false,
  profiling_enabled: false,
  pprof_enabled: false,
  otlp_endpoint: "localhost:4317",
  pyroscope_server: "http://localhost:4040",
  pprof_addr: "localhost:6060",
});

async function loadTelemetryInfo() {
  try {
    const res = await GetTelemetryInfo();
    if (res) {
      telemetryInfo.value = res;
    }
  } catch (err) {
    console.warn("Failed to load telemetry info:", err);
  }
}

async function saveTelemetrySetting(key: string, val: string) {
  try {
    await SetSetting(key, val);
    await loadTelemetryInfo();
  } catch (err) {
    notifyError("Lỗi khi lưu thiết lập telemetry", err);
  }
}

function toggleTelemetryMaster() {
  if (telemetryInfo.value.is_production_build) return;
  const next = !telemetryInfo.value.master_enabled;
  saveTelemetrySetting("telemetry_master", next ? "true" : "false");
}

function toggleTelemetryTracing() {
  if (telemetryInfo.value.is_production_build) return;
  const next = !telemetryInfo.value.tracing_enabled;
  saveTelemetrySetting("telemetry_tracing", next ? "true" : "false");
}

function toggleTelemetryProfiling() {
  if (telemetryInfo.value.is_production_build) return;
  const next = !telemetryInfo.value.profiling_enabled;
  saveTelemetrySetting("telemetry_profiling", next ? "true" : "false");
}

function toggleTelemetryPprof() {
  if (telemetryInfo.value.is_production_build) return;
  const next = !telemetryInfo.value.pprof_enabled;
  saveTelemetrySetting("telemetry_pprof", next ? "true" : "false");
}

// -----------------------------------------------------------------------------
// 4. Initial Bootstrap
// -----------------------------------------------------------------------------
onMounted(async () => {
  const localSavedSize = localStorage.getItem("devtool_font_size");
  if (localSavedSize) {
    applyFontSizeLocally(localSavedSize);
  } else {
    applyFontSizeLocally("system");
  }

  const localSavedFont = localStorage.getItem("devtool_font_family");
  if (localSavedFont) {
    applyFontFamilyLocally(localSavedFont);
  }

  try {
    const settings = await GetAllSettings();
    if (settings) {
      if (settings.theme) selectedTheme.value = settings.theme;
      if (settings.font_size) applyFontSizeLocally(settings.font_size);
      if (settings.font_family) applyFontFamilyLocally(settings.font_family);
      if (settings.container_engine) engineInfo.value.selected_engine = settings.container_engine;
    }
  } catch (err) {
    console.warn("Could not load backend settings (using defaults):", err);
  }

  await Promise.allSettled([
    loadGeneralSettings(),
    loadNotificationSettings(),
    loadUpdateState(),
    loadEngineInfo(),
    loadTelemetryInfo(),
    loadSystemFonts(),
  ]);

  try {
    if (typeof Events?.On === "function") {
      unwatchUpdateStatusEvent = Events.On("update:status", (ev: any) => {
        if (ev?.data && typeof ev.data.state === "string") {
          setUpdateStatus(ev.data as UpdateStatusModel);
        }
      });
    }
  } catch {
    // Ignore when running outside Wails WebView
  }
});

onUnmounted(() => {
  if (unwatchUpdateStatusEvent) {
    unwatchUpdateStatusEvent();
  }
});
</script>

<template>
  <div class="h-full w-full flex flex-col overflow-hidden" data-testid="settings-view">
    <!-- Header with Frameless Alignment & Drag Exclusion -->
    <div class="flex items-center justify-between pb-4 border-b border-border/70 shrink-0">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-primary/10 border border-primary/30 flex items-center justify-center text-primary">
          <Settings class="w-5 h-5" />
        </div>
        <div>
          <h1 class="text-lg font-bold text-foreground flex items-center gap-2">
            Cài Đặt Hệ Thống
            <span class="text-xs font-mono font-normal px-2 py-0.5 rounded-full bg-muted/60 text-muted-foreground border border-border/70">
              Ctrl+,
            </span>
          </h1>
          <p class="text-xs text-muted-foreground">
            Tùy biến giao diện, chọn engine ảo hoá container và cấu hình chẩn đoán máy trạm
          </p>
        </div>
      </div>
    </div>

    <!-- Vertical Tabs Container -->
    <div class="flex-1 min-h-0 flex flex-col lg:flex-row gap-6 pt-4">
      <!-- Left Column: Vertical Sub-Navigation Tabs -->
      <nav class="w-full lg:w-64 shrink-0 overflow-y-auto space-y-1.5 pr-1 max-h-full" data-testid="settings-vertical-tabs">
        <button
          v-for="tab in settingsTabs"
          :key="tab.id"
          type="button"
          :data-testid="`settings-tab-${tab.id}`"
          :class="[
            'w-full flex items-start gap-3 p-3 rounded-xl border text-left transition-all cursor-pointer select-none group',
            activeSubTab === tab.id
              ? 'border-primary/40 bg-primary/15 text-foreground shadow-sm ring-1 ring-primary/30'
              : 'border-border/50 bg-card/40 text-muted-foreground hover:bg-muted/30 hover:text-foreground'
          ]"
          @click="activeSubTab = tab.id"
        >
          <div
            :class="[
              'w-8 h-8 rounded-lg flex items-center justify-center shrink-0 transition-colors mt-0.5',
              activeSubTab === tab.id
                ? 'bg-primary/20 text-primary border border-primary/30'
                : 'bg-muted/40 text-muted-foreground group-hover:text-foreground group-hover:bg-muted/70'
            ]"
          >
            <component :is="tab.icon" class="w-4 h-4" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="flex items-center justify-between gap-1">
              <span
                :class="[
                  'text-xs font-semibold truncate',
                  activeSubTab === tab.id ? 'text-primary' : 'text-foreground/90 group-hover:text-foreground'
                ]"
              >
                {{ tab.label }}
              </span>
              <span
                v-if="tab.id === 'engine' && engineInfo.active_engine"
                :class="[
                  'text-[9px] font-mono px-1.5 py-0.2 rounded uppercase border',
                  engineInfo.active_engine === 'none'
                    ? 'bg-amber-500/15 text-amber-400 border-amber-500/30'
                    : 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
                ]"
              >
                {{ engineInfo.active_engine }}
              </span>
              <span
                v-else-if="tab.id === 'telemetry'"
                class="text-[9px] font-mono px-1.5 py-0.2 rounded bg-primary/15 text-primary border border-primary/25"
              >
                {{ telemetryInfo.is_production_build ? 'Offline' : 'Dev' }}
              </span>
              <span
                v-else-if="tab.id === 'updates' && updateStatus.latest?.update_available"
                class="text-[9px] font-mono px-1.5 py-0.2 rounded bg-emerald-500/15 text-emerald-300 border border-emerald-500/35"
              >
                Mới
              </span>
            </div>
            <p class="text-[11px] text-muted-foreground line-clamp-1 mt-0.5">
              {{ tab.description }}
            </p>
          </div>
        </button>
      </nav>

      <!-- Right Column: Active Tab Content Area (Scrollable Tab Body) -->
      <div class="flex-1 min-w-0 h-full overflow-y-auto pr-3 pb-16 space-y-6" data-testid="settings-tab-content">
        <!-- 0. Cài Đặt Chung (General) -->
        <div v-show="activeSubTab === 'general'">
          <GeneralSettings
            :settings="generalSettings"
            @toggle-autostart="toggleAutostart"
            @toggle-run-in-background="toggleRunInBackground"
          />
        </div>

        <!-- 1. Giao Diện (Appearance) -->
        <div v-show="activeSubTab === 'appearance'">
          <AppearanceSettings
            :selected-theme="selectedTheme"
            :selected-font-size="selectedFontSize"
            :custom-font-size-input="customFontSizeInput"
            :selected-font-family="selectedFontFamily"
            :system-fonts="systemFonts"
            :is-loading-fonts="isLoadingFonts"
            @update:font-size="applyFontSize"
            @update:custom-font-size-input="(v) => customFontSizeInput = v"
            @update:font-family="applyFontFamily"
            @adjust-font-size="adjustFontSize"
            @reset-font-size="resetFontSize"
            @handle-font-size-input="handleFontSizeInput"
            @handle-font-size-blur="handleFontSizeBlur"
            @reload-fonts="loadSystemFonts"
          />
        </div>

        <!-- 2. Engine Ảo Hoá (Virtualization Engine) -->
        <div v-show="activeSubTab === 'engine'">
          <EngineSettings
            :engine-info="engineInfo"
            :is-checking-engine="isCheckingEngine"
            @update-engine="setContainerEngine"
            @refresh="loadEngineInfo"
          />
        </div>

        <!-- 3. Telemetry & Chẩn Đoán (Developer Observability) -->
        <div v-show="activeSubTab === 'telemetry'">
          <TelemetrySettings
            :telemetry-info="telemetryInfo"
            @toggle-master="toggleTelemetryMaster"
            @toggle-tracing="toggleTelemetryTracing"
            @toggle-profiling="toggleTelemetryProfiling"
            @toggle-pprof="toggleTelemetryPprof"
          />
        </div>

        <!-- 4. Thông Báo & Cảnh Báo (Notifications) -->
        <div v-show="activeSubTab === 'notifications'">
          <NotificationSettings
            :settings="notificationSettings"
            :saving="isSavingNotifications"
            @update="handleUpdateNotificationSettings"
            @send-test="handleSendTestNotification"
          />
        </div>

        <!-- 5. Cập Nhật Ứng Dụng (Auto-Update) -->
        <div v-show="activeSubTab === 'updates'">
          <UpdateSettings
            :settings="updateSettings"
            :status="updateStatus"
            :checking="isCheckingUpdates"
            :applying="isApplyingUpdate"
            :saving="isSavingUpdateSettings"
            @update-settings="handleUpdateUpdateSettings"
            @check-now="handleCheckUpdatesNow"
            @apply-now="handleApplyUpdateNow"
          />
        </div>
      </div>
    </div>
  </div>
</template>
