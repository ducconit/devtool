import { ref, computed } from "vue";
import { toast } from "vue-sonner";
import { useWorkspaceStore } from "./useWorkspaceStore";
import { encodeBase64Utf8 } from "@/lib/base64";
import {
  OpenSSHTerminalSession,
  WriteSSHTerminalSession,
  CloseSSHTerminalSession,
  TrustSSHHostKey,
} from "../../bindings/devtool/internal/bridge/devtoolservice";
import type {
  ServerItem,
  SSHHostKeyPrompt,
} from "../../bindings/devtool/internal/domain/models";

export type TerminalSplitDirection = "horizontal" | "vertical";

export type TerminalPaneStatus =
  | "idle"
  | "connecting"
  | "connected"
  | "disconnected"
  | "error"
  | "host_key_required"
  | "password_required";

export interface TerminalPaneState {
  id: string;
  tabId: string;
  serverId: string;
  serverName: string;
  host: string;
  port: number;
  user: string;
  authType: string;
  sessionId: string;
  status: TerminalPaneStatus;
  errorMessage: string;
  hostKeyPrompt: SSHHostKeyPrompt | null;
  cols: number;
  rows: number;
}

export type TerminalLayoutNode =
  | {
      type: "pane";
      id: string;
      paneId: string;
    }
  | {
      type: "split";
      id: string;
      direction: TerminalSplitDirection;
      ratio: number;
      first: TerminalLayoutNode;
      second: TerminalLayoutNode;
    };

export interface TerminalTabState {
  id: string;
  title: string;
  root: TerminalLayoutNode;
  focusedPaneId: string;
}

let seqCounter = 0;
function nextUid(prefix: string): string {
  seqCounter += 1;
  return `${prefix}_${Date.now().toString(36)}_${seqCounter}`;
}

export function countLayoutPanes(node: TerminalLayoutNode): number {
  if (node.type === "pane") return 1;
  return countLayoutPanes(node.first) + countLayoutPanes(node.second);
}

export function collectPaneIds(node: TerminalLayoutNode): string[] {
  if (node.type === "pane") return [node.paneId];
  return [...collectPaneIds(node.first), ...collectPaneIds(node.second)];
}

function splitLayoutNode(
  node: TerminalLayoutNode,
  targetPaneId: string,
  newPaneId: string,
  direction: TerminalSplitDirection,
): TerminalLayoutNode {
  if (node.type === "pane") {
    if (node.paneId !== targetPaneId) return node;
    return {
      type: "split",
      id: nextUid("split"),
      direction,
      ratio: 0.5,
      first: node,
      second: {
        type: "pane",
        id: nextUid("leaf"),
        paneId: newPaneId,
      },
    };
  }
  return {
    ...node,
    first: splitLayoutNode(node.first, targetPaneId, newPaneId, direction),
    second: splitLayoutNode(node.second, targetPaneId, newPaneId, direction),
  };
}

function removePaneFromLayout(
  node: TerminalLayoutNode,
  targetPaneId: string,
): TerminalLayoutNode | null {
  if (node.type === "pane") {
    return node.paneId === targetPaneId ? null : node;
  }
  const nextFirst = removePaneFromLayout(node.first, targetPaneId);
  const nextSecond = removePaneFromLayout(node.second, targetPaneId);
  if (!nextFirst && !nextSecond) return null;
  if (!nextFirst) return nextSecond;
  if (!nextSecond) return nextFirst;
  return {
    ...node,
    first: nextFirst,
    second: nextSecond,
  };
}

function updateSplitRatioInLayout(
  node: TerminalLayoutNode,
  splitId: string,
  ratio: number,
): TerminalLayoutNode {
  if (node.type === "pane") return node;
  const clamped = Math.min(0.8, Math.max(0.2, ratio));
  if (node.id === splitId) {
    return { ...node, ratio: clamped };
  }
  return {
    ...node,
    first: updateSplitRatioInLayout(node.first, splitId, ratio),
    second: updateSplitRatioInLayout(node.second, splitId, ratio),
  };
}

const tabs = ref<TerminalTabState[]>([]);
const activeTabId = ref<string>("");
const panes = ref<Record<string, TerminalPaneState>>({});
const maximized = ref(false);
const viewMode = ref<"hosts" | "terminal">("hosts");
const snippetsOpen = ref(true);
const passwordSavedRevision = ref(0);
const pendingCredentials = new Map<string, { password: string; savePassword: boolean }>();

export function useSshTerminalStore() {
  const { recordAuditLog } = useWorkspaceStore();

  const activeTab = computed(
    () => tabs.value.find((t) => t.id === activeTabId.value) ?? tabs.value[0] ?? null,
  );
  const totalPaneCount = computed(() => Object.keys(panes.value).length);

  function setViewMode(mode: "hosts" | "terminal") {
    viewMode.value = mode;
  }

  function toggleMaximized() {
    maximized.value = !maximized.value;
  }

  function setSnippetsOpen(open: boolean) {
    snippetsOpen.value = open;
  }

  function toggleSnippets() {
    snippetsOpen.value = !snippetsOpen.value;
  }

  function openSnippetsForPane(paneId?: string) {
    if (paneId) {
      focusPane(paneId);
    }
    viewMode.value = "terminal";
    snippetsOpen.value = true;
  }

  function selectTab(tabId: string) {
    if (tabs.value.some((t) => t.id === tabId)) {
      activeTabId.value = tabId;
    }
  }

  function focusPane(paneId: string) {
    const pane = panes.value[paneId];
    if (!pane) return;
    tabs.value = tabs.value.map((t) =>
      t.id === pane.tabId ? { ...t, focusedPaneId: paneId } : t,
    );
    activeTabId.value = pane.tabId;
  }

  function updateSplitRatio(tabId: string, splitId: string, ratio: number) {
    tabs.value = tabs.value.map((t) =>
      t.id === tabId ? { ...t, root: updateSplitRatioInLayout(t.root, splitId, ratio) } : t,
    );
  }

  function createPaneRecord(tabId: string, srv: ServerItem): TerminalPaneState {
    return {
      id: nextUid("pane"),
      tabId,
      serverId: srv.id,
      serverName: srv.name,
      host: srv.host,
      port: Number(srv.port) || 22,
      user: srv.user || "root",
      authType: srv.auth_type || "ssh_key",
      sessionId: "",
      status: "connecting",
      errorMessage: "",
      hostKeyPrompt: null,
      cols: 120,
      rows: 32,
    };
  }

  async function openPaneSession(
    paneId: string,
    opts?: { password?: string; savePassword?: boolean; passphrase?: string; strictHostKey?: boolean },
  ) {
    const cur = panes.value[paneId];
    if (!cur) return;

    if (cur.sessionId) {
      const oldSessionId = cur.sessionId;
      panes.value[paneId] = { ...cur, sessionId: "" };
      try {
        await CloseSSHTerminalSession(oldSessionId);
      } catch {
        // Ignore cleanup failures on prior dead session
      }
    }

    const latest = panes.value[paneId];
    if (!latest) return;

    panes.value[paneId] = {
      ...latest,
      status: "connecting",
      errorMessage: "",
      hostKeyPrompt: null,
    };

    try {
      const res = await OpenSSHTerminalSession({
        server_id: latest.serverId,
        cols: latest.cols || 120,
        rows: latest.rows || 32,
        password: opts?.password,
        save_password: opts?.savePassword,
        passphrase: opts?.passphrase,
        strict_host_key: opts?.strictHostKey,
      });

      const after = panes.value[paneId];
      if (!after) {
        pendingCredentials.delete(paneId);
        if (res?.session_id) {
          void CloseSSHTerminalSession(res.session_id);
        }
        return;
      }

      if (res?.status === "host_key_required" && res.host_key_prompt) {
        if (opts?.password) {
          pendingCredentials.set(paneId, {
            password: opts.password,
            savePassword: Boolean(opts.savePassword),
          });
        }
        panes.value[paneId] = {
          ...after,
          status: "host_key_required",
          hostKeyPrompt: res.host_key_prompt,
          errorMessage: res.error || "Unknown SSH host key fingerprint",
        };
        return;
      }

      pendingCredentials.delete(paneId);

      panes.value[paneId] = {
        ...after,
        sessionId: res.session_id,
        status: "connected",
        errorMessage: "",
        hostKeyPrompt: null,
      };

      if (res.password_saved) {
        passwordSavedRevision.value++;
        toast.success(`Đã mã hóa và lưu mật khẩu SSH cho "${after.serverName}"`);
        recordAuditLog({
          category: "vps",
          severity: "success",
          action: "vps.password_save",
          target: after.serverName,
          summary: `Saved encrypted SSH password for ${after.user}@${after.host}:${after.port}`,
        });
      }

      recordAuditLog({
        category: "vps",
        severity: "success",
        action: "vps.ssh_connect",
        target: after.serverName,
        summary: `Opened SSH shell ${after.user}@${after.host}:${after.port}`,
      });
    } catch (err) {
      pendingCredentials.delete(paneId);
      const msg = err instanceof Error ? err.message : String(err);
      const after = panes.value[paneId];
      if (!after) return;

      const lower = msg.toLowerCase();
      if (
        lower.includes("password is required") ||
        (after.authType === "password" && lower.includes("unable to authenticate"))
      ) {
        panes.value[paneId] = {
          ...after,
          status: "password_required",
          errorMessage: msg,
        };
        return;
      }

      panes.value[paneId] = {
        ...after,
        status: "error",
        errorMessage: msg,
      };
    }
  }

  async function trustHostKeyAndReconnect(paneId: string) {
    const pane = panes.value[paneId];
    if (!pane || !pane.hostKeyPrompt) return;
    const pending = pendingCredentials.get(paneId);
    pendingCredentials.delete(paneId);
    try {
      await TrustSSHHostKey(pane.hostKeyPrompt.host, pane.hostKeyPrompt.public_key);
      await openPaneSession(paneId, {
        strictHostKey: true,
        password: pending?.password,
        savePassword: pending?.savePassword,
      });
    } catch (err) {
      const cur = panes.value[paneId];
      if (cur) {
        panes.value[paneId] = {
          ...cur,
          status: "error",
          errorMessage: err instanceof Error ? err.message : String(err),
        };
      }
    }
  }

  async function openServerInNewTab(srv: ServerItem): Promise<string> {
    const tabId = nextUid("tab");
    const pane = createPaneRecord(tabId, srv);
    panes.value[pane.id] = pane;

    const newTab: TerminalTabState = {
      id: tabId,
      title: srv.name || `${srv.user}@${srv.host}`,
      root: {
        type: "pane",
        id: nextUid("leaf"),
        paneId: pane.id,
      },
      focusedPaneId: pane.id,
    };

    tabs.value = [...tabs.value, newTab];
    activeTabId.value = tabId;
    viewMode.value = "terminal";

    await openPaneSession(pane.id);
    return pane.id;
  }

  async function splitPane(
    targetPaneId: string,
    direction: TerminalSplitDirection,
    serverOverride?: ServerItem,
  ): Promise<string> {
    const target = panes.value[targetPaneId];
    if (!target) return "";
    const tab = tabs.value.find((t) => t.id === target.tabId);
    if (!tab) return "";

    const srv: ServerItem = serverOverride ?? {
      id: target.serverId,
      name: target.serverName,
      host: target.host,
      port: target.port,
      user: target.user,
      auth_type: target.authType,
      key_path: "",
      has_password: false,
      status: "unknown",
      tags: "",
      created_at: "",
      updated_at: "",
    };

    const newPane = createPaneRecord(tab.id, srv);
    panes.value[newPane.id] = newPane;

    tabs.value = tabs.value.map((t) =>
      t.id === tab.id
        ? {
            ...t,
            root: splitLayoutNode(t.root, targetPaneId, newPane.id, direction),
            focusedPaneId: newPane.id,
          }
        : t,
    );
    activeTabId.value = tab.id;

    await openPaneSession(newPane.id);
    return newPane.id;
  }

  function updatePaneSize(paneId: string, cols: number, rows: number) {
    const cur = panes.value[paneId];
    if (!cur) return;
    if (cur.cols === cols && cur.rows === rows) return;
    panes.value[paneId] = { ...cur, cols, rows };
  }

  function markPaneDisconnected(paneId: string, exitError = "") {
    const cur = panes.value[paneId];
    if (!cur) return;
    panes.value[paneId] = {
      ...cur,
      status: exitError ? "error" : "disconnected",
      errorMessage: exitError,
    };
  }

  async function closePane(paneId: string) {
    pendingCredentials.delete(paneId);
    const pane = panes.value[paneId];
    if (!pane) return;

    const sessId = pane.sessionId;
    const label = `${pane.user}@${pane.host}:${pane.port}`;
    const name = pane.serverName;

    delete panes.value[paneId];

    const tab = tabs.value.find((t) => t.id === pane.tabId);
    if (tab) {
      const nextRoot = removePaneFromLayout(tab.root, paneId);
      if (!nextRoot) {
        const remaining = tabs.value.filter((t) => t.id !== tab.id);
        tabs.value = remaining;
        if (activeTabId.value === tab.id) {
          activeTabId.value = remaining[0]?.id ?? "";
        }
      } else {
        const remainingPaneIds = collectPaneIds(nextRoot);
        const nextFocus = remainingPaneIds.includes(tab.focusedPaneId)
          ? tab.focusedPaneId
          : remainingPaneIds[0] ?? "";
        tabs.value = tabs.value.map((t) =>
          t.id === tab.id ? { ...t, root: nextRoot, focusedPaneId: nextFocus } : t,
        );
      }
    }

    if (sessId) {
      try {
        await CloseSSHTerminalSession(sessId);
      } catch {
        // Ignore already-closed sessions
      }
      recordAuditLog({
        category: "vps",
        severity: "info",
        action: "vps.ssh_disconnect",
        target: name,
        summary: `Closed SSH shell ${label}`,
      });
    }
  }

  async function closeTab(tabId: string) {
    const tab = tabs.value.find((t) => t.id === tabId);
    if (!tab) return;
    const ids = collectPaneIds(tab.root);
    for (const pid of ids) {
      pendingCredentials.delete(pid);
      await closePane(pid);
    }
  }

  async function sendCommandToPane(
    paneId: string,
    command: string,
    execute = true,
  ): Promise<boolean> {
    const pane = panes.value[paneId];
    if (!pane || pane.status !== "connected" || !pane.sessionId) {
      return false;
    }
    const trimmed = command.replace(/\r?\n$/, "");
    if (!trimmed) return false;
    const payload = execute ? `${trimmed}\n` : trimmed;
    await WriteSSHTerminalSession(pane.sessionId, encodeBase64Utf8(payload));
    return true;
  }

  async function sendCommandToActiveTab(
    command: string,
    execute = true,
  ): Promise<number> {
    const curTab = activeTab.value;
    if (!curTab) return 0;
    const paneIds = collectPaneIds(curTab.root);
    let sent = 0;
    for (const pid of paneIds) {
      try {
        if (await sendCommandToPane(pid, command, execute)) {
          sent += 1;
        }
      } catch {
        // Continue delivering to remaining split panes
      }
    }
    return sent;
  }

  return {
    tabs,
    activeTabId,
    activeTab,
    panes,
    maximized,
    viewMode,
    snippetsOpen,
    passwordSavedRevision,
    totalPaneCount,
    setViewMode,
    toggleMaximized,
    setSnippetsOpen,
    toggleSnippets,
    openSnippetsForPane,
    selectTab,
    focusPane,
    updateSplitRatio,
    openServerInNewTab,
    splitPane,
    openPaneSession,
    trustHostKeyAndReconnect,
    updatePaneSize,
    markPaneDisconnected,
    closePane,
    closeTab,
    sendCommandToPane,
    sendCommandToActiveTab,
  };
}
