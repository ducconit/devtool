<script setup lang="ts">
import { ref, watch, onMounted, onBeforeUnmount } from "vue";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import { Events } from "@wailsio/runtime";
import {
  Columns2,
  Rows2,
  RotateCw,
  X,
  ShieldAlert,
  KeyRound,
  Zap,
  Save,
} from "lucide-vue-next";
import { Button } from "@/components/ui/button";
import { PasswordInput } from "@/components/ui/input";
import {
  useSshTerminalStore,
  type TerminalPaneState,
} from "@/composables/useSshTerminalStore";
import { encodeBase64Utf8, decodeBase64Bytes } from "@/lib/base64";
import {
  WriteSSHTerminalSession,
  ResizeSSHTerminalSession,
  PollSSHTerminalOutput,
} from "../../../bindings/devtool/internal/bridge/devtoolservice";
import type { SSHTerminalOutputChunk } from "../../../bindings/devtool/internal/domain/models";

const props = defineProps<{
  pane: TerminalPaneState;
  focused: boolean;
}>();

const store = useSshTerminalStore();

const hostEl = ref<HTMLElement | null>(null);
const oneTimePassword = ref("");

let term: Terminal | null = null;
let fitAddon: FitAddon | null = null;
let resizeObserver: ResizeObserver | null = null;
let resizeTimer: ReturnType<typeof setTimeout> | null = null;
let pollTimer: ReturnType<typeof setInterval> | null = null;
let unwatchOutputEvent: (() => void) | null = null;
let lastSeq = 0;
let pollingBusy = false;

function applyChunk(chunk: SSHTerminalOutputChunk) {
  if (!chunk || chunk.session_id !== props.pane.sessionId) return;
  if (chunk.seq <= lastSeq) return;
  lastSeq = chunk.seq;

  if (chunk.data_base64 && term) {
    term.write(decodeBase64Bytes(chunk.data_base64));
  }
  if (chunk.closed) {
    store.markPaneDisconnected(props.pane.id, chunk.exit_error || "");
    if (term) {
      term.writeln(
        chunk.exit_error
          ? `\r\n\x1b[31m[SSH disconnected: ${chunk.exit_error}]\x1b[0m`
          : `\r\n\x1b[33m[SSH session closed]\x1b[0m`,
      );
    }
    stopPolling();
  }
}

async function pollOnce() {
  const sessionId = props.pane.sessionId;
  if (!sessionId || pollingBusy) return;
  pollingBusy = true;
  try {
    const res = await PollSSHTerminalOutput(sessionId, lastSeq);
    if (res && Array.isArray(res.chunks)) {
      for (const ch of res.chunks) {
        applyChunk(ch);
      }
    }
    if (res?.closed) {
      store.markPaneDisconnected(props.pane.id, res.exit_error || "");
      stopPolling();
    }
  } catch {
    // Ignore transient poll errors while closing
  } finally {
    pollingBusy = false;
  }
}

function startPolling() {
  stopPolling();
  void pollOnce();
  pollTimer = setInterval(() => {
    void pollOnce();
  }, 150);
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
}

function fitAndNotifyBackend() {
  if (!term || !fitAddon || !hostEl.value) return;
  if (hostEl.value.clientWidth <= 0 || hostEl.value.clientHeight <= 0) return;

  try {
    fitAddon.fit();
  } catch {
    return;
  }

  const cols = term.cols;
  const rows = term.rows;
  if (cols <= 0 || rows <= 0) return;
  store.updatePaneSize(props.pane.id, cols, rows);

  const sessionId = props.pane.sessionId;
  if (!sessionId || props.pane.status !== "connected") return;

  if (resizeTimer) clearTimeout(resizeTimer);
  resizeTimer = setTimeout(() => {
    void ResizeSSHTerminalSession(sessionId, cols, rows).catch(() => {});
  }, 80);
}

function focusTerminal() {
  store.focusPane(props.pane.id);
  term?.focus();
}

function handleSubmitPassword(savePassword = false) {
  const pw = oneTimePassword.value;
  if (!pw) return;
  oneTimePassword.value = "";
  void store.openPaneSession(props.pane.id, { password: pw, savePassword });
}

watch(
  () => props.pane.sessionId,
  (newId, oldId) => {
    if (newId !== oldId) {
      lastSeq = 0;
      if (newId) {
        if (term) {
          term.writeln(`\x1b[36mConnected to ${props.pane.user}@${props.pane.host}:${props.pane.port}\x1b[0m`);
        }
        startPolling();
        setTimeout(() => fitAndNotifyBackend(), 40);
      } else {
        stopPolling();
      }
    }
  },
);

watch(
  () => props.focused,
  (isFocused) => {
    if (isFocused) {
      setTimeout(() => term?.focus(), 20);
    }
  },
);

onMounted(() => {
  term = new Terminal({
    cursorBlink: true,
    fontSize: 13,
    fontFamily: '"JetBrains Mono", "Fira Code", ui-monospace, SFMono-Regular, monospace',
    theme: {
      background: "#060A14",
      foreground: "#E2E8F0",
      cursor: "#38BDF8",
      selectionBackground: "#1E3A5F",
      black: "#0F172A",
      red: "#F87171",
      green: "#34D399",
      yellow: "#FBBF24",
      blue: "#60A5FA",
      magenta: "#C084FC",
      cyan: "#38BDF8",
      white: "#E2E8F0",
    },
    scrollback: 5000,
    convertEol: false,
  });

  fitAddon = new FitAddon();
  term.loadAddon(fitAddon);

  if (hostEl.value) {
    term.open(hostEl.value);
    fitAndNotifyBackend();
  }

  term.onData((data: string) => {
    const sessId = props.pane.sessionId;
    if (!sessId || props.pane.status !== "connected") return;
    const b64 = encodeBase64Utf8(data);
    void WriteSSHTerminalSession(sessId, b64).catch(() => {});
  });

  try {
    unwatchOutputEvent = Events.On("ssh:output", (ev: unknown) => {
      const payload = (ev as { data?: SSHTerminalOutputChunk[] })?.data?.[0] ?? (ev as SSHTerminalOutputChunk);
      applyChunk(payload);
    });
  } catch {
    // Running without Wails native runtime (browser dev/test fallback uses polling)
  }

  if (typeof ResizeObserver !== "undefined" && hostEl.value) {
    resizeObserver = new ResizeObserver(() => {
      fitAndNotifyBackend();
    });
    resizeObserver.observe(hostEl.value);
  }

  if (props.pane.sessionId) {
    startPolling();
  }
});

onBeforeUnmount(() => {
  stopPolling();
  if (resizeTimer) clearTimeout(resizeTimer);
  resizeObserver?.disconnect();
  resizeObserver = null;
  if (unwatchOutputEvent) {
    unwatchOutputEvent();
    unwatchOutputEvent = null;
  }
  term?.dispose();
  term = null;
  fitAddon = null;
});
</script>

<template>
  <div
    :data-testid="`ssh-terminal-pane-${props.pane.id}`"
    :class="[
      'relative flex flex-col w-full h-full min-h-[160px] min-w-[180px] rounded-md overflow-hidden border bg-[#060A14] transition-colors',
      props.focused ? 'border-primary/60' : 'border-border/80'
    ]"
    @mousedown="focusTerminal"
  >
    <!-- 28px Pane Header -->
    <div
      class="h-7 px-2.5 flex items-center justify-between gap-2 border-b border-border/80 bg-[#0B1120] select-none shrink-0"
    >
      <div class="flex items-center gap-1.5 min-w-0">
        <span
          :class="[
            'w-2 h-2 rounded-full shrink-0',
            props.pane.status === 'connected'
              ? 'bg-emerald-400'
              : props.pane.status === 'connecting'
                ? 'bg-amber-400 animate-pulse'
                : props.pane.status === 'error' || props.pane.status === 'host_key_required'
                  ? 'bg-rose-400'
                  : 'bg-slate-500'
          ]"
        ></span>
        <span class="text-[11px] font-semibold text-foreground truncate">{{ props.pane.serverName }}</span>
        <span class="font-mono text-[10px] text-muted-foreground truncate hidden sm:inline">
          {{ props.pane.user }}@{{ props.pane.host }}:{{ props.pane.port }}
        </span>
      </div>

      <div class="flex items-center gap-0.5 shrink-0">
        <button
          type="button"
          :data-testid="`terminal-pane-snippets-${props.pane.id}`"
          title="Chèn / Chạy Snippet"
          class="w-5 h-5 inline-flex items-center justify-center rounded text-primary/80 hover:text-primary hover:bg-primary/10 cursor-pointer"
          @click.stop="store.openSnippetsForPane(props.pane.id)"
        >
          <Zap class="w-3 h-3" />
        </button>
        <button
          type="button"
          :data-testid="`terminal-split-horizontal-${props.pane.id}`"
          title="Split Right"
          class="w-5 h-5 inline-flex items-center justify-center rounded text-muted-foreground hover:text-primary hover:bg-white/5 cursor-pointer"
          @click.stop="store.splitPane(props.pane.id, 'horizontal')"
        >
          <Columns2 class="w-3 h-3" />
        </button>
        <button
          type="button"
          :data-testid="`terminal-split-vertical-${props.pane.id}`"
          title="Split Down"
          class="w-5 h-5 inline-flex items-center justify-center rounded text-muted-foreground hover:text-primary hover:bg-white/5 cursor-pointer"
          @click.stop="store.splitPane(props.pane.id, 'vertical')"
        >
          <Rows2 class="w-3 h-3" />
        </button>
        <button
          type="button"
          :data-testid="`terminal-reconnect-pane-${props.pane.id}`"
          title="Reconnect"
          class="w-5 h-5 inline-flex items-center justify-center rounded text-muted-foreground hover:text-primary hover:bg-white/5 cursor-pointer"
          @click.stop="store.openPaneSession(props.pane.id)"
        >
          <RotateCw :class="['w-3 h-3', props.pane.status === 'connecting' && 'animate-spin']" />
        </button>
        <button
          type="button"
          :data-testid="`terminal-close-pane-${props.pane.id}`"
          title="Close Pane"
          class="w-5 h-5 inline-flex items-center justify-center rounded text-muted-foreground hover:text-rose-300 hover:bg-white/5 cursor-pointer"
          @click.stop="store.closePane(props.pane.id)"
        >
          <X class="w-3 h-3" />
        </button>
      </div>
    </div>

    <!-- xterm.js Canvas Container -->
    <div ref="hostEl" class="flex-1 min-h-0 p-1.5 overflow-hidden"></div>

    <!-- Host Key Verification Overlay -->
    <div
      v-if="props.pane.status === 'host_key_required' && props.pane.hostKeyPrompt"
      :data-testid="`terminal-hostkey-overlay-${props.pane.id}`"
      class="absolute inset-x-0 bottom-0 top-7 bg-[#060A14]/95 backdrop-blur-xs flex items-center justify-center p-4 z-10"
      @click.stop
    >
      <div class="max-w-md w-full rounded-xl border border-amber-500/40 bg-[#0B1120] p-4 space-y-3">
        <div class="flex items-center gap-2 text-amber-300 text-xs font-semibold">
          <ShieldAlert class="w-4 h-4 shrink-0" />
          <span>
            {{ props.pane.hostKeyPrompt.mismatch ? "Cảnh báo SSH Host Key đã thay đổi!" : "Xác minh SSH Host Key lần đầu" }}
          </span>
        </div>
        <div class="font-mono text-[11px] text-slate-300 space-y-1 break-all">
          <div>Host: {{ props.pane.hostKeyPrompt.host }}</div>
          <div>Type: {{ props.pane.hostKeyPrompt.key_type }}</div>
          <div>SHA256: {{ props.pane.hostKeyPrompt.fingerprint }}</div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-1">
          <Button
            type="button"
            size="sm"
            variant="ghost"
            class="h-7 text-xs cursor-pointer"
            @click="store.closePane(props.pane.id)"
          >
            Hủy
          </Button>
          <Button
            type="button"
            size="sm"
            :data-testid="`terminal-trust-hostkey-${props.pane.id}`"
            class="h-7 text-xs bg-amber-500 text-slate-950 hover:bg-amber-400 font-semibold cursor-pointer"
            @click="store.trustHostKeyAndReconnect(props.pane.id)"
          >
            Trust &amp; Connect
          </Button>
        </div>
      </div>
    </div>

    <!-- One-Time Password Prompt Overlay -->
    <div
      v-else-if="props.pane.status === 'password_required'"
      :data-testid="`terminal-password-overlay-${props.pane.id}`"
      class="absolute inset-x-0 bottom-0 top-7 bg-[#060A14]/95 backdrop-blur-xs flex items-center justify-center p-4 z-10"
      @click.stop
    >
      <form
        class="max-w-sm w-full rounded-xl border border-primary/40 bg-[#0B1120] p-4 space-y-3"
        @submit.prevent="handleSubmitPassword(false)"
      >
        <div class="flex items-center gap-2 text-primary text-xs font-semibold">
          <KeyRound class="w-4 h-4 shrink-0" />
          <span>Nhập mật khẩu SSH cho {{ props.pane.user }}@{{ props.pane.host }}</span>
        </div>
        <div
          v-if="props.pane.errorMessage && !props.pane.errorMessage.toLowerCase().includes('password is required')"
          :data-testid="`terminal-password-error-${props.pane.id}`"
          class="text-[11px] font-mono text-rose-300 bg-rose-950/50 border border-rose-500/30 rounded-md px-2.5 py-1.5 break-all"
        >
          {{ props.pane.errorMessage }}
        </div>
        <PasswordInput
          v-model="oneTimePassword"
          :data-testid="`terminal-password-input-${props.pane.id}`"
          autocomplete="current-password"
          placeholder="SSH password..."
        />
        <div class="flex justify-end gap-2">
          <Button type="button" size="sm" variant="ghost" class="h-7 text-xs cursor-pointer" @click="store.closePane(props.pane.id)">
            Đóng
          </Button>
          <Button
            type="submit"
            size="sm"
            variant="outline"
            :data-testid="`terminal-submit-password-${props.pane.id}`"
            :disabled="!oneTimePassword"
            class="h-7 text-xs border-border hover:border-primary/40 cursor-pointer"
          >
            Connect
          </Button>
          <Button
            type="button"
            size="sm"
            :data-testid="`terminal-save-connect-password-${props.pane.id}`"
            :disabled="!oneTimePassword"
            class="h-7 text-xs bg-primary text-primary-foreground font-semibold cursor-pointer"
            @click="handleSubmitPassword(true)"
          >
            <Save class="w-3.5 h-3.5 mr-1" />
            Save &amp; Connect
          </Button>
        </div>
      </form>
    </div>

    <!-- Error / Disconnected Overlay Banner -->
    <div
      v-else-if="(props.pane.status === 'error' || props.pane.status === 'disconnected') && props.pane.errorMessage"
      class="px-3 py-1.5 bg-rose-950/70 border-t border-rose-500/30 flex items-center justify-between gap-2 text-[11px] font-mono text-rose-200 shrink-0"
      @click.stop
    >
      <span class="truncate">{{ props.pane.errorMessage }}</span>
      <Button
        type="button"
        size="sm"
        variant="outline"
        :data-testid="`terminal-overlay-reconnect-${props.pane.id}`"
        class="h-6 px-2 text-[10px] border-rose-400/40 text-rose-200 hover:bg-rose-500/20 shrink-0 cursor-pointer"
        @click="store.openPaneSession(props.pane.id)"
      >
        Reconnect
      </Button>
    </div>
  </div>
</template>
