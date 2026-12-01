<script setup lang="ts">
import { ref, reactive } from "vue";
import {
  KeyRound,
  Plus,
  Pencil,
  Trash2,
  Eye,
  EyeOff,
  Copy,
  Check,
  Sparkles,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import type { SockudoApp } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  apps: SockudoApp[];
  selectedAppId: string;
  httpPort: number;
  busy?: boolean;
}>();

const emit = defineEmits<{
  (e: "select", appId: string): void;
  (e: "create", app: SockudoApp): void;
  (e: "update", app: SockudoApp): void;
  (e: "delete", appId: string): void;
}>();

const dialogOpen = ref(false);
const editingMode = ref<"create" | "edit">("create");
const revealedSecrets = ref<Record<string, boolean>>({});
const copiedBadgeId = ref<string | null>(null);

const form = reactive({
  id: "",
  name: "",
  key: "",
  secret: "",
  enabled: true,
  maxConnections: 100000,
  maxClientEventsPerSecond: 1000,
  enableClientMessages: true,
  enableUserAuthentication: true,
  allowedOriginsText: "*",
});

function randomHex(len: number): string {
  const bytes = new Uint8Array(Math.ceil(len / 2));
  if (typeof crypto !== "undefined" && crypto.getRandomValues) {
    crypto.getRandomValues(bytes);
  } else {
    for (let i = 0; i < bytes.length; i += 1) {
      bytes[i] = Math.floor(Math.random() * 256);
    }
  }
  return Array.from(bytes, (b) => b.toString(16).padStart(2, "0"))
    .join("")
    .slice(0, len);
}

function generateCredentials() {
  if (editingMode.value === "create" && !form.id.trim()) {
    form.id = `app-${randomHex(6)}`;
  }
  form.key = `key_${randomHex(16)}`;
  form.secret = `sec_${randomHex(24)}`;
}

function openCreateDialog() {
  editingMode.value = "create";
  form.id = "";
  form.name = "";
  form.key = `key_${randomHex(16)}`;
  form.secret = `sec_${randomHex(24)}`;
  form.enabled = true;
  form.maxConnections = 100000;
  form.maxClientEventsPerSecond = 1000;
  form.enableClientMessages = true;
  form.enableUserAuthentication = true;
  form.allowedOriginsText = "*";
  dialogOpen.value = true;
}

function openEditDialog(app: SockudoApp) {
  editingMode.value = "edit";
  form.id = app.id;
  form.name = app.name;
  form.key = app.key;
  form.secret = app.secret;
  form.enabled = app.enabled;
  form.maxConnections = app.max_connections || 100000;
  form.maxClientEventsPerSecond = app.max_client_events_per_second || 1000;
  form.enableClientMessages = app.enable_client_messages;
  form.enableUserAuthentication = app.enable_user_authentication;
  form.allowedOriginsText = (app.allowed_origins && app.allowed_origins.length > 0)
    ? app.allowed_origins.join(", ")
    : "*";
  dialogOpen.value = true;
}

function handleSaveDialog() {
  const origins = form.allowedOriginsText
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);

  const payload: SockudoApp = {
    id: form.id.trim(),
    name: form.name.trim() || form.id.trim(),
    key: form.key.trim(),
    secret: form.secret.trim(),
    enabled: form.enabled,
    max_connections: Number(form.maxConnections) || 100000,
    max_client_events_per_second: Number(form.maxClientEventsPerSecond) || 1000,
    enable_client_messages: form.enableClientMessages,
    enable_user_authentication: form.enableUserAuthentication,
    allowed_origins: origins.length > 0 ? origins : ["*"],
  };

  if (!payload.id || !payload.key || !payload.secret) {
    toast.error("App ID, Key, and Secret are required");
    return;
  }

  dialogOpen.value = false;
  if (editingMode.value === "create") {
    emit("create", payload);
  } else {
    emit("update", payload);
  }
}

function toggleReveal(appId: string) {
  revealedSecrets.value = {
    ...revealedSecrets.value,
    [appId]: !revealedSecrets.value[appId],
  };
}

async function copyEnvSnippet(app: SockudoApp) {
  const snippet = [
    `PUSHER_APP_ID=${app.id}`,
    `PUSHER_APP_KEY=${app.key}`,
    `PUSHER_APP_SECRET=${app.secret}`,
    `PUSHER_HOST=127.0.0.1`,
    `PUSHER_PORT=${props.httpPort}`,
    `PUSHER_SCHEME=http`,
  ].join("\n");

  try {
    await navigator.clipboard.writeText(snippet);
    copiedBadgeId.value = app.id;
    toast.success(`Copied .env snippet for ${app.name || app.id}`);
    setTimeout(() => {
      if (copiedBadgeId.value === app.id) copiedBadgeId.value = null;
    }, 1500);
  } catch {
    toast.info(snippet);
  }
}
</script>

<template>
  <Card data-testid="sockudo-apps-card" class="bg-card border-border overflow-hidden py-0 gap-0">
    <CardHeader class="px-5 py-3 border-b border-border/80 bg-[#0B1120]/70 flex flex-row flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2.5 min-w-0">
        <KeyRound class="w-4 h-4 text-primary shrink-0" />
        <div>
          <CardTitle class="text-xs font-bold uppercase tracking-wider flex items-center gap-2">
            <span>Sockudo Apps ({{ apps.length }})</span>
            <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground">
              /app/config/config.json
            </Badge>
          </CardTitle>
          <CardDescription class="text-[11px] font-mono">
            Manage multi-tenant Pusher credentials. Selecting an app scopes Channels, Event Tester &amp; WS Inspector.
          </CardDescription>
        </div>
      </div>

      <Button
        type="button"
        size="sm"
        data-testid="sockudo-new-app-btn"
        :disabled="busy"
        class="h-7 px-2.5 bg-primary text-primary-foreground hover:bg-primary/90 text-xs font-semibold cursor-pointer disabled:opacity-50"
        @click="openCreateDialog"
      >
        <Plus class="w-3.5 h-3.5 mr-1" />
        New App
      </Button>
    </CardHeader>

    <CardContent class="p-3 bg-[#060A14]/40 space-y-2">
      <div
        v-for="app in apps"
        :key="app.id"
        :data-testid="`sockudo-app-row-${app.id}`"
        :class="[
          'rounded-lg border px-3 py-2.5 transition-colors flex flex-col lg:flex-row lg:items-center justify-between gap-2.5',
          selectedAppId === app.id
            ? 'bg-primary/10 border-primary/50'
            : 'bg-[#060A14] border-border hover:border-primary/30'
        ]"
      >
        <button
          type="button"
          class="flex-1 min-w-0 text-left cursor-pointer space-y-1"
          @click="emit('select', app.id)"
        >
          <div class="flex flex-wrap items-center gap-2">
            <span class="text-xs font-bold text-foreground truncate">{{ app.name || app.id }}</span>
            <Badge variant="outline" class="font-mono text-[10px] border-border text-muted-foreground px-1.5 py-0">
              id: {{ app.id }}
            </Badge>
            <Badge
              v-if="selectedAppId === app.id"
              variant="outline"
              class="font-mono text-[10px] border-primary/50 bg-primary/15 text-primary px-1.5 py-0"
            >
              Active
            </Badge>
            <Badge
              variant="outline"
              :class="[
                'font-mono text-[10px] px-1.5 py-0',
                app.enabled
                  ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-400'
                  : 'border-rose-500/40 bg-rose-500/10 text-rose-400'
              ]"
            >
              {{ app.enabled ? "Enabled" : "Disabled" }}
            </Badge>
          </div>

          <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] font-mono text-muted-foreground">
            <span>key: <code class="text-foreground">{{ app.key }}</code></span>
            <span class="inline-flex items-center gap-1">
              secret:
              <code class="text-foreground">{{ revealedSecrets[app.id] ? app.secret : "••••••••••••" }}</code>
            </span>
            <span>max conn: {{ app.max_connections }}</span>
            <span>events/s: {{ app.max_client_events_per_second }}</span>
          </div>
        </button>

        <div class="flex items-center gap-1.5 shrink-0">
          <button
            type="button"
            class="h-7 px-2 rounded border border-border bg-[#0B1120] hover:border-primary/40 text-[11px] font-mono text-muted-foreground hover:text-foreground inline-flex items-center gap-1 cursor-pointer"
            :title="revealedSecrets[app.id] ? 'Hide secret' : 'Reveal secret'"
            @click.stop="toggleReveal(app.id)"
          >
            <EyeOff v-if="revealedSecrets[app.id]" class="w-3 h-3" />
            <Eye v-else class="w-3 h-3" />
          </button>

          <button
            type="button"
            class="h-7 px-2 rounded border border-border bg-[#0B1120] hover:border-primary/40 text-[11px] font-mono text-muted-foreground hover:text-foreground inline-flex items-center gap-1 cursor-pointer"
            title="Copy .env snippet"
            @click.stop="copyEnvSnippet(app)"
          >
            <Check v-if="copiedBadgeId === app.id" class="w-3 h-3 text-emerald-400" />
            <Copy v-else class="w-3 h-3" />
            <span>.env</span>
          </button>

          <button
            type="button"
            :data-testid="`sockudo-app-edit-${app.id}`"
            :disabled="busy"
            class="h-7 px-2 rounded border border-border bg-[#0B1120] hover:border-primary/40 text-[11px] font-mono text-muted-foreground hover:text-foreground inline-flex items-center gap-1 cursor-pointer disabled:opacity-50"
            title="Edit app"
            @click.stop="openEditDialog(app)"
          >
            <Pencil class="w-3 h-3" />
            <span>Edit</span>
          </button>

          <button
            type="button"
            :data-testid="`sockudo-app-delete-${app.id}`"
            :disabled="busy || apps.length <= 1"
            class="h-7 px-2 rounded border border-rose-500/30 bg-[#0B1120] hover:bg-rose-500/10 text-[11px] font-mono text-rose-400 inline-flex items-center gap-1 cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
            :title="apps.length <= 1 ? 'At least one app must remain configured' : 'Delete app'"
            @click.stop="emit('delete', app.id)"
          >
            <Trash2 class="w-3 h-3" />
          </button>
        </div>
      </div>
    </CardContent>

    <!-- Create / Edit App Dialog -->
    <Dialog v-model:open="dialogOpen">
      <DialogContent data-testid="sockudo-app-dialog" class="sm:max-w-lg bg-card border-border text-foreground">
        <DialogHeader>
          <DialogTitle class="text-base font-bold flex items-center gap-2">
            <KeyRound class="w-4 h-4 text-primary" />
            {{ editingMode === "create" ? "Create Sockudo App" : `Edit App: ${form.id}` }}
          </DialogTitle>
          <DialogDescription class="text-xs font-mono">
            Saved to SQLite and synced into Sockudo's config.json automatically.
          </DialogDescription>
        </DialogHeader>

        <form class="space-y-3" @submit.prevent="handleSaveDialog">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">App Name</label>
              <input
                v-model="form.name"
                data-testid="sockudo-app-name-input"
                type="text"
                placeholder="Shop Realtime"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>

            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">App ID</label>
              <input
                v-model="form.id"
                data-testid="sockudo-app-id-input"
                type="text"
                :disabled="editingMode === 'edit'"
                placeholder="shop-rt"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50 disabled:opacity-60"
              />
            </div>
          </div>

          <div class="space-y-1">
            <div class="flex items-center justify-between">
              <label class="text-[11px] font-mono text-muted-foreground">App Key</label>
              <button
                type="button"
                class="text-[11px] font-mono text-primary hover:underline inline-flex items-center gap-1 cursor-pointer"
                @click="generateCredentials"
              >
                <Sparkles class="w-3 h-3" />
                Generate Key &amp; Secret
              </button>
            </div>
            <input
              v-model="form.key"
              data-testid="sockudo-app-key-input"
              type="text"
              placeholder="shop-key-01"
              class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
            />
          </div>

          <div class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">App Secret</label>
            <input
              v-model="form.secret"
              data-testid="sockudo-app-secret-input"
              type="text"
              placeholder="shop-secret-01"
              class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Max Connections</label>
              <input
                v-model.number="form.maxConnections"
                type="number"
                min="1"
                max="1000000"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>

            <div class="space-y-1">
              <label class="text-[11px] font-mono text-muted-foreground block">Max Client Events / sec</label>
              <input
                v-model.number="form.maxClientEventsPerSecond"
                type="number"
                min="1"
                max="100000"
                class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
              />
            </div>
          </div>

          <div class="space-y-1">
            <label class="text-[11px] font-mono text-muted-foreground block">Allowed Origins (comma-separated)</label>
            <input
              v-model="form.allowedOriginsText"
              type="text"
              placeholder="*, http://localhost:5173"
              class="w-full h-8 px-2.5 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-2 pt-1">
            <label class="flex items-center justify-between rounded-md bg-[#060A14] border border-border px-2.5 py-2 text-[11px] font-mono cursor-pointer">
              <span>Enabled</span>
              <Switch v-model="form.enabled" />
            </label>
            <label class="flex items-center justify-between rounded-md bg-[#060A14] border border-border px-2.5 py-2 text-[11px] font-mono cursor-pointer">
              <span>Client Events</span>
              <Switch v-model="form.enableClientMessages" />
            </label>
            <label class="flex items-center justify-between rounded-md bg-[#060A14] border border-border px-2.5 py-2 text-[11px] font-mono cursor-pointer">
              <span>User Auth</span>
              <Switch v-model="form.enableUserAuthentication" />
            </label>
          </div>

          <DialogFooter class="pt-2">
            <Button
              type="button"
              variant="outline"
              class="border-border font-mono text-xs cursor-pointer"
              @click="dialogOpen = false"
            >
              Cancel
            </Button>
            <Button
              type="submit"
              data-testid="sockudo-app-save-btn"
              class="bg-primary text-primary-foreground hover:bg-primary/90 text-xs font-semibold cursor-pointer"
            >
              {{ editingMode === "create" ? "Create App" : "Save Changes" }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </Card>
</template>
