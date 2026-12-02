<script setup lang="ts">
import { ref, onBeforeUnmount } from "vue";
import {
  useSshTerminalStore,
  type TerminalLayoutNode,
  type TerminalPaneState,
} from "@/composables/useSshTerminalStore";
import SshTerminalPane from "./SshTerminalPane.vue";

defineOptions({
  name: "SshTerminalSplitNode",
});

const props = defineProps<{
  node: TerminalLayoutNode;
  tabId: string;
  focusedPaneId: string;
  panes: Record<string, TerminalPaneState>;
}>();

const store = useSshTerminalStore();
const containerEl = ref<HTMLElement | null>(null);
let dragging = false;

function startDrag(ev: MouseEvent) {
  if (props.node.type !== "split" || !containerEl.value) return;
  ev.preventDefault();
  dragging = true;

  const splitNode = props.node;
  const onMove = (moveEv: MouseEvent) => {
    if (!dragging || !containerEl.value) return;
    const rect = containerEl.value.getBoundingClientRect();
    const rawRatio =
      splitNode.direction === "horizontal"
        ? (moveEv.clientX - rect.left) / Math.max(1, rect.width)
        : (moveEv.clientY - rect.top) / Math.max(1, rect.height);
    store.updateSplitRatio(props.tabId, splitNode.id, rawRatio);
  };

  const onUp = () => {
    dragging = false;
    window.removeEventListener("mousemove", onMove);
    window.removeEventListener("mouseup", onUp);
  };

  window.addEventListener("mousemove", onMove);
  window.addEventListener("mouseup", onUp);
}

onBeforeUnmount(() => {
  dragging = false;
});
</script>

<template>
  <SshTerminalPane
    v-if="props.node.type === 'pane' && props.panes[props.node.paneId]"
    :pane="props.panes[props.node.paneId]"
    :focused="props.node.paneId === props.focusedPaneId"
  />

  <div
    v-else-if="props.node.type === 'split'"
    ref="containerEl"
    :class="[
      'flex w-full h-full min-h-0 min-w-0 gap-0',
      props.node.direction === 'horizontal' ? 'flex-row' : 'flex-col'
    ]"
  >
    <div
      class="min-w-0 min-h-0 overflow-hidden"
      :style="{
        flexGrow: props.node.ratio,
        flexShrink: 1,
        flexBasis: '0%',
      }"
    >
      <SshTerminalSplitNode
        :node="props.node.first"
        :tab-id="props.tabId"
        :focused-pane-id="props.focusedPaneId"
        :panes="props.panes"
      />
    </div>

    <div
      role="separator"
      :aria-orientation="props.node.direction === 'horizontal' ? 'vertical' : 'horizontal'"
      :class="[
        'shrink-0 bg-border/60 hover:bg-primary/60 transition-colors',
        props.node.direction === 'horizontal' ? 'w-1.5 cursor-col-resize mx-0.5 rounded-full' : 'h-1.5 cursor-row-resize my-0.5 rounded-full'
      ]"
      @mousedown="startDrag"
    ></div>

    <div
      class="min-w-0 min-h-0 overflow-hidden"
      :style="{
        flexGrow: 1 - props.node.ratio,
        flexShrink: 1,
        flexBasis: '0%',
      }"
    >
      <SshTerminalSplitNode
        :node="props.node.second"
        :tab-id="props.tabId"
        :focused-pane-id="props.focusedPaneId"
        :panes="props.panes"
      />
    </div>
  </div>
</template>
