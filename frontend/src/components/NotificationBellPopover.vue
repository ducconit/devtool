<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import {
  Bell,
  BellRing,
  Check,
  CheckCheck,
  Trash2,
  AlertCircle,
  AlertTriangle,
  Info,
  CheckCircle2,
  RefreshCw,
  Send,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  ListNotifications,
  GetUnreadNotificationCount,
  MarkNotificationAsRead,
  MarkAllNotificationsAsRead,
  DeleteNotification,
  ClearAllNotifications,
  SendTestNotification,
} from "../../bindings/devtool/internal/bridge/devtoolservice";
import type { Notification } from "../../bindings/devtool/internal/domain/models";

const emit = defineEmits<{
  (e: "navigate-tab", tabId: string): void;
}>();

const isOpen = ref(false);
const notifications = ref<Notification[]>([]);
const unreadCount = ref(0);
const loading = ref(false);
const sendingTest = ref(false);
const activeFilter = ref<"all" | "unread">("all");

// Format friendly relative time (e.g. "Vừa xong", "5m trước")
function formatTime(isoString: string | any): string {
  if (!isoString) return "";
  const date = new Date(isoString);
  if (isNaN(date.getTime())) return "";
  const now = new Date();
  const diffSec = Math.floor((now.getTime() - date.getTime()) / 1000);
  if (diffSec < 60) return "Vừa xong";
  if (diffSec < 3600) return `${Math.floor(diffSec / 60)}m trước`;
  if (diffSec < 86400) return `${Math.floor(diffSec / 3600)}h trước`;
  return `${Math.floor(diffSec / 86400)}d trước`;
}

async function fetchUnreadCount() {
  try {
    const count = await GetUnreadNotificationCount();
    unreadCount.value = count || 0;
  } catch (err) {
    console.warn("Failed to get unread notification count:", err);
  }
}

async function loadNotifications() {
  loading.value = true;
  try {
    const items = await ListNotifications(50, activeFilter.value === "unread");
    notifications.value = items || [];
    await fetchUnreadCount();
  } catch (err) {
    console.warn("Failed to load notifications:", err);
  } finally {
    loading.value = false;
  }
}

function toggleOpen() {
  isOpen.value = !isOpen.value;
  if (isOpen.value) {
    loadNotifications();
  }
}

function close() {
  isOpen.value = false;
}

// Click outside handler
function handleClickOutside(e: MouseEvent) {
  const target = e.target as HTMLElement;
  if (!target.closest("[data-notification-container]")) {
    close();
  }
}

onMounted(() => {
  fetchUnreadCount();
  window.addEventListener("click", handleClickOutside);
});

onUnmounted(() => {
  window.removeEventListener("click", handleClickOutside);
});

async function handleMarkAsRead(notif: Notification, e?: Event) {
  if (e) e.stopPropagation();
  if (notif.is_read) return;
  try {
    await MarkNotificationAsRead(notif.id);
    notif.is_read = true;
    if (unreadCount.value > 0) unreadCount.value--;
  } catch (err) {
    toast.error("Không thể đánh dấu đã đọc");
  }
}

async function handleMarkAllAsRead() {
  try {
    await MarkAllNotificationsAsRead();
    notifications.value.forEach((n) => (n.is_read = true));
    unreadCount.value = 0;
    toast.success("Đã đánh dấu tất cả là đã đọc");
  } catch (err) {
    toast.error("Thao tác thất bại");
  }
}

async function handleDelete(id: string, e?: Event) {
  if (e) e.stopPropagation();
  try {
    await DeleteNotification(id);
    notifications.value = notifications.value.filter((n) => n.id !== id);
    await fetchUnreadCount();
  } catch (err) {
    toast.error("Không thể xóa thông báo");
  }
}

async function handleClearAll() {
  if (notifications.value.length === 0) return;
  try {
    await ClearAllNotifications();
    notifications.value = [];
    unreadCount.value = 0;
    toast.success("Đã xóa toàn bộ lịch sử thông báo");
  } catch (err) {
    toast.error("Không thể xóa thông báo");
  }
}

async function triggerTestNotification() {
  sendingTest.value = true;
  try {
    const levels = ["info", "success", "warning", "error"];
    const randomLevel = levels[Math.floor(Math.random() * levels.length)];
    const res = await SendTestNotification(
      `Thử nghiệm thông báo (${randomLevel.toUpperCase()})`,
      `DevTool đã gửi thông báo thử nghiệm thành công lúc ${new Date().toLocaleTimeString()}`,
      randomLevel,
      "system"
    );
    if (res) {
      notifications.value.unshift(res);
      unreadCount.value++;
      toast.success("Đã gửi thông báo thử nghiệm!");
    }
  } catch (err) {
    toast.error("Lỗi khi gửi thông báo thử nghiệm");
  } finally {
    sendingTest.value = false;
  }
}

function handleNotificationClick(notif: Notification) {
  handleMarkAsRead(notif);
  if (notif.action_type === "navigate" && notif.action_payload) {
    emit("navigate-tab", notif.action_payload);
    close();
  }
}

// Icon and color mapper
function getLevelIcon(level: string) {
  switch (level) {
    case "error":
      return AlertCircle;
    case "warning":
      return AlertTriangle;
    case "success":
      return CheckCircle2;
    default:
      return Info;
  }
}

function getLevelBadgeClass(level: string): string {
  switch (level) {
    case "error":
      return "text-red-400 bg-red-500/10 border-red-500/30";
    case "warning":
      return "text-amber-400 bg-amber-500/10 border-amber-500/30";
    case "success":
      return "text-emerald-400 bg-emerald-500/10 border-emerald-500/30";
    default:
      return "text-cyan-400 bg-cyan-500/10 border-cyan-500/30";
  }
}

// Expose refresh for external caller
defineExpose({
  fetchUnreadCount,
  loadNotifications,
});
</script>

<template>
  <div class="relative inline-flex items-center" data-notification-container>
    <!-- Bell Trigger Button with Unread Badge -->
    <button
      type="button"
      data-testid="header-notification-btn"
      :class="[
        'relative h-7 w-7 rounded-md flex items-center justify-center border transition-colors cursor-pointer',
        isOpen
          ? 'bg-primary/20 text-primary border-primary/30 shadow-2xs'
          : 'border-border/40 text-muted-foreground hover:text-foreground hover:bg-muted/50'
      ]"
      @click="toggleOpen"
      title="Trung Tâm Thông Báo"
    >
      <component :is="unreadCount > 0 ? BellRing : Bell" class="w-3.5 h-3.5" />
      <span
        v-if="unreadCount > 0"
        data-testid="notification-unread-badge"
        class="absolute -top-1 -right-1 min-w-[15px] h-[15px] px-0.5 rounded-full bg-red-500 text-white text-[10px] font-bold flex items-center justify-center shadow-xs animate-in zoom-in-50"
      >
        {{ unreadCount > 99 ? "99+" : unreadCount }}
      </span>
    </button>

    <!-- Notification Center Popover Dropdown -->
    <div
      v-if="isOpen"
      data-testid="notification-popover"
      class="absolute right-0 top-full mt-2 w-80 md:w-96 rounded-xl border border-border/70 bg-card/95 backdrop-blur-md shadow-2xl z-50 overflow-hidden flex flex-col text-xs animate-in fade-in-0 zoom-in-95 duration-100"
    >
      <!-- Header -->
      <div class="p-3 border-b border-border/60 flex items-center justify-between bg-muted/20">
        <div class="flex items-center gap-2">
          <span class="font-semibold text-foreground text-sm flex items-center gap-1.5">
            <Bell class="w-4 h-4 text-primary" />
            Thông Báo
          </span>
          <span
            v-if="unreadCount > 0"
            class="px-1.5 py-0.5 rounded-full text-[10px] font-semibold bg-primary/20 text-primary border border-primary/30"
          >
            {{ unreadCount }} mới
          </span>
        </div>

        <div class="flex items-center gap-1">
          <button
            type="button"
            data-testid="notification-test-btn"
            class="h-6 px-2 rounded flex items-center gap-1 text-[11px] text-muted-foreground hover:text-foreground hover:bg-muted/60 transition-colors cursor-pointer"
            :disabled="sendingTest"
            @click="triggerTestNotification"
            title="Gửi thông báo thử nghiệm"
          >
            <Send class="w-3 h-3 text-cyan-400" />
            <span>Thử</span>
          </button>

          <button
            type="button"
            data-testid="notification-mark-all-read-btn"
            class="h-6 px-2 rounded flex items-center gap-1 text-[11px] text-muted-foreground hover:text-foreground hover:bg-muted/60 transition-colors cursor-pointer disabled:opacity-40"
            :disabled="unreadCount === 0"
            @click="handleMarkAllAsRead"
            title="Đánh dấu tất cả đã đọc"
          >
            <CheckCheck class="w-3 h-3 text-emerald-400" />
            <span>Đã đọc</span>
          </button>

          <button
            type="button"
            data-testid="notification-clear-all-btn"
            class="h-6 w-6 rounded flex items-center justify-center text-muted-foreground hover:text-red-400 hover:bg-red-500/10 transition-colors cursor-pointer disabled:opacity-40"
            :disabled="notifications.length === 0"
            @click="handleClearAll"
            title="Xóa tất cả thông báo"
          >
            <Trash2 class="w-3 h-3" />
          </button>
        </div>
      </div>

      <!-- Filter Tabs -->
      <div class="px-3 py-1.5 border-b border-border/40 flex items-center gap-2 bg-muted/10 text-[11px]">
        <button
          type="button"
          :class="[
            'px-2 py-0.5 rounded-md font-medium transition-colors cursor-pointer',
            activeFilter === 'all'
              ? 'bg-primary/20 text-primary border border-primary/30'
              : 'text-muted-foreground hover:text-foreground'
          ]"
          @click="activeFilter = 'all'; loadNotifications()"
        >
          Tất cả ({{ notifications.length }})
        </button>
        <button
          type="button"
          :class="[
            'px-2 py-0.5 rounded-md font-medium transition-colors cursor-pointer',
            activeFilter === 'unread'
              ? 'bg-primary/20 text-primary border border-primary/30'
              : 'text-muted-foreground hover:text-foreground'
          ]"
          @click="activeFilter = 'unread'; loadNotifications()"
        >
          Chưa đọc ({{ unreadCount }})
        </button>
      </div>

      <!-- List -->
      <div class="max-h-80 overflow-y-auto divide-y divide-border/30">
        <div v-if="loading" class="py-8 flex flex-col items-center justify-center text-muted-foreground gap-2">
          <RefreshCw class="w-4 h-4 animate-spin text-primary" />
          <span class="text-xs">Đang tải thông báo...</span>
        </div>

        <div
          v-else-if="notifications.length === 0"
          data-testid="notification-empty"
          class="py-10 flex flex-col items-center justify-center text-muted-foreground gap-2 text-center px-4"
        >
          <Bell class="w-8 h-8 opacity-20" />
          <p class="font-medium text-xs text-foreground/80">Không có thông báo nào</p>
          <p class="text-[11px] opacity-60">Các cảnh báo từ AI agents, devops và server sẽ hiển thị tại đây.</p>
        </div>

        <div
          v-for="notif in notifications"
          :key="notif.id"
          data-testid="notification-item"
          :class="[
            'group relative p-3 flex gap-2.5 items-start hover:bg-muted/40 transition-colors cursor-pointer select-none',
            !notif.is_read ? 'bg-primary/[0.04]' : 'opacity-85'
          ]"
          @click="handleNotificationClick(notif)"
        >
          <!-- Level Icon -->
          <div
            :class="[
              'p-1.5 rounded-lg border shrink-0 mt-0.5',
              getLevelBadgeClass(notif.level)
            ]"
          >
            <component :is="getLevelIcon(notif.level)" class="w-3.5 h-3.5" />
          </div>

          <!-- Body -->
          <div class="flex-1 min-w-0 pr-6">
            <div class="flex items-center gap-1.5 mb-0.5">
              <span class="font-semibold text-foreground truncate max-w-[200px]">
                {{ notif.title }}
              </span>
              <span
                v-if="!notif.is_read"
                class="w-1.5 h-1.5 rounded-full bg-primary shrink-0"
              />
            </div>
            <p class="text-muted-foreground line-clamp-2 text-[11px] leading-relaxed">
              {{ notif.message }}
            </p>
            <div class="flex items-center gap-2 mt-1.5 text-[10px] text-muted-foreground/70">
              <span class="uppercase tracking-wider font-mono font-medium">{{ notif.category }}</span>
              <span>•</span>
              <span>{{ formatTime(notif.created_at) }}</span>
            </div>
          </div>

          <!-- Actions hover -->
          <div class="absolute right-2 top-2.5 flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
            <button
              v-if="!notif.is_read"
              type="button"
              class="h-5 w-5 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-muted cursor-pointer"
              @click="handleMarkAsRead(notif, $event)"
              title="Đánh dấu đã đọc"
            >
              <Check class="w-3 h-3 text-emerald-400" />
            </button>
            <button
              type="button"
              class="h-5 w-5 rounded flex items-center justify-center text-muted-foreground hover:text-red-400 hover:bg-red-500/10 cursor-pointer"
              @click="handleDelete(notif.id, $event)"
              title="Xóa"
            >
              <Trash2 class="w-3 h-3" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
