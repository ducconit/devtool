<script setup lang="ts">
import { ref, computed, onMounted } from "vue";
import {
  Zap,
  Plus,
  X,
  Play,
  CornerDownLeft,
  Trash2,
  Search,
  SplitSquareHorizontal,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useSshTerminalStore } from "@/composables/useSshTerminalStore";
import {
  useSshSnippets,
  type SshSnippet,
  type SshSnippetCategory,
} from "@/composables/useSshSnippets";

const props = defineProps<{
  focusedPaneId: string;
  hasMultiplePanes: boolean;
  hasConnectedPane: boolean;
}>();

const emit = defineEmits<{
  (e: "close"): void;
}>();

const store = useSshTerminalStore();
const { allSnippets, loadCustomSnippets, addSnippet, deleteSnippet } = useSshSnippets();

const categories: Array<"Tất cả" | SshSnippetCategory> = [
  "Tất cả",
  "Performance",
  "CPU & RAM",
  "Disk I/O",
  "Network",
  "System",
  "Custom",
];

const selectedCategory = ref<"Tất cả" | SshSnippetCategory>("Tất cả");
const searchQuery = ref("");
const showCreateForm = ref(false);

const draft = ref({
  name: "",
  category: "Custom" as SshSnippetCategory,
  description: "",
  command: "",
});

const filteredSnippets = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  return allSnippets.value.filter((s) => {
    if (selectedCategory.value !== "Tất cả" && s.category !== selectedCategory.value) {
      return false;
    }
    if (!q) return true;
    return (
      s.name.toLowerCase().includes(q) ||
      s.description.toLowerCase().includes(q) ||
      s.command.toLowerCase().includes(q) ||
      s.category.toLowerCase().includes(q)
    );
  });
});

async function handleRun(snippet: SshSnippet, execute = true) {
  if (!props.focusedPaneId || !props.hasConnectedPane) {
    toast.error("Chưa có phiên SSH đang kết nối để gửi lệnh.");
    return;
  }
  const ok = await store.sendCommandToPane(props.focusedPaneId, snippet.command, execute);
  if (!ok) {
    toast.error("Pane hiện tại chưa kết nối SSH.");
    return;
  }
  toast.success(execute ? `Đã chạy "${snippet.name}"` : `Đã dán "${snippet.name}"`);
}

async function handleRunAll(snippet: SshSnippet) {
  if (!props.hasConnectedPane) {
    toast.error("Chưa có phiên SSH đang kết nối để gửi lệnh.");
    return;
  }
  const count = await store.sendCommandToActiveTab(snippet.command, true);
  if (count === 0) {
    toast.error("Không có pane nào đang kết nối SSH trong tab này.");
    return;
  }
  toast.success(`Đã chạy "${snippet.name}" trên ${count} panes`);
}

async function handleCreateSnippet() {
  if (!draft.value.name.trim() || !draft.value.command.trim()) {
    toast.error("Vui lòng nhập tên snippet và lệnh SSH.");
    return;
  }
  await addSnippet({
    name: draft.value.name,
    category: draft.value.category,
    description: draft.value.description,
    command: draft.value.command,
  });
  toast.success(`Đã lưu snippet "${draft.value.name.trim()}"`);
  draft.value = { name: "", category: "Custom", description: "", command: "" };
  showCreateForm.value = false;
  selectedCategory.value = "Tất cả";
}

async function handleDeleteSnippet(snippet: SshSnippet) {
  if (snippet.builtin) return;
  await deleteSnippet(snippet.id);
  toast.success(`Đã xóa snippet "${snippet.name}"`);
}

onMounted(() => {
  void loadCustomSnippets();
});
</script>

<template>
  <aside
    data-testid="ssh-snippets-panel"
    class="w-[330px] shrink-0 border-l border-border bg-[#0B1120] flex flex-col min-h-0"
  >
    <!-- Header -->
    <div class="h-10 px-3 border-b border-border/80 flex items-center justify-between gap-2 shrink-0">
      <div class="flex items-center gap-1.5 text-xs font-semibold text-foreground">
        <Zap class="w-3.5 h-3.5 text-primary" />
        <span>SSH Snippets</span>
      </div>
      <div class="flex items-center gap-1">
        <Button
          type="button"
          size="sm"
          variant="outline"
          data-testid="ssh-snippet-add-btn"
          class="h-6 px-2 text-[11px] font-mono border-primary/40 text-primary hover:bg-primary/10 cursor-pointer"
          @click="showCreateForm = !showCreateForm"
        >
          <Plus class="w-3 h-3 mr-1" />
          {{ showCreateForm ? "Đóng" : "Thêm" }}
        </Button>
        <button
          type="button"
          title="Đóng Snippets"
          class="w-6 h-6 inline-flex items-center justify-center rounded text-muted-foreground hover:text-foreground hover:bg-white/5 cursor-pointer"
          @click="emit('close')"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <!-- Inline Create Custom Snippet Form -->
    <form
      v-if="showCreateForm"
      class="p-3 border-b border-border/80 bg-[#060A14] space-y-2 shrink-0"
      @submit.prevent="handleCreateSnippet"
    >
      <input
        v-model="draft.name"
        data-testid="ssh-snippet-name-input"
        type="text"
        placeholder="Tên snippet (vd: Tail Nginx Error)"
        class="w-full h-7 px-2 rounded bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
      />
      <div class="grid grid-cols-1 gap-2">
        <Select v-model="draft.category">
          <SelectTrigger class="w-full h-7 text-xs font-mono bg-card">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="Custom" class="text-xs font-mono">Custom</SelectItem>
            <SelectItem value="Performance" class="text-xs font-mono">Performance</SelectItem>
            <SelectItem value="CPU &amp; RAM" class="text-xs font-mono">CPU &amp; RAM</SelectItem>
            <SelectItem value="Disk I/O" class="text-xs font-mono">Disk I/O</SelectItem>
            <SelectItem value="Network" class="text-xs font-mono">Network</SelectItem>
            <SelectItem value="System" class="text-xs font-mono">System</SelectItem>
          </SelectContent>
        </Select>
        <input
          v-model="draft.description"
          data-testid="ssh-snippet-desc-input"
          type="text"
          placeholder="Mô tả ngắn (tùy chọn)"
          class="w-full h-7 px-2 rounded bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50"
        />
        <textarea
          v-model="draft.command"
          data-testid="ssh-snippet-cmd-input"
          rows="3"
          placeholder="tail -n 50 /var/log/nginx/error.log"
          class="w-full p-2 rounded bg-card border border-border font-mono text-xs text-foreground outline-none focus:border-primary/50 resize-y"
        ></textarea>
      </div>
      <div class="flex justify-end">
        <Button
          type="submit"
          size="sm"
          data-testid="ssh-snippet-save-btn"
          class="h-7 px-3 text-xs bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
        >
          Lưu Snippet
        </Button>
      </div>
    </form>

    <!-- Search & Category Filter -->
    <div class="p-2.5 border-b border-border/80 space-y-2 shrink-0">
      <div class="relative flex items-center">
        <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2 pointer-events-none" />
        <input
          v-model="searchQuery"
          data-testid="ssh-snippet-search"
          type="text"
          placeholder="Tìm lệnh đo CPU, RAM, I/O..."
          class="w-full h-7 pl-7 pr-2 rounded-md bg-[#060A14] border border-border font-mono text-[11px] text-foreground placeholder:text-muted-foreground/60 outline-none focus:border-primary/50"
        />
      </div>

      <div class="flex items-center gap-1 overflow-x-auto no-scrollbar pb-0.5">
        <button
          v-for="cat in categories"
          :key="cat"
          type="button"
          :class="[
            'h-6 px-2 rounded-md font-mono text-[10px] shrink-0 border transition-colors cursor-pointer',
            selectedCategory === cat
              ? 'border-primary/50 bg-primary/15 text-primary font-semibold'
              : 'border-border/70 bg-[#060A14]/70 text-muted-foreground hover:text-foreground'
          ]"
          @click="selectedCategory = cat"
        >
          {{ cat }}
        </button>
      </div>
    </div>

    <!-- Snippets List -->
    <div class="flex-1 min-h-0 overflow-y-auto p-2.5 space-y-2">
      <div
        v-if="filteredSnippets.length === 0"
        class="p-4 text-center text-xs font-mono text-muted-foreground"
      >
        Không tìm thấy snippet phù hợp.
      </div>

      <div
        v-for="s in filteredSnippets"
        :key="s.id"
        :data-testid="`ssh-snippet-card-${s.id}`"
        class="rounded-lg border border-border/80 bg-[#060A14]/85 p-2.5 space-y-2 hover:border-primary/40 transition-colors"
      >
        <div class="flex items-start justify-between gap-2">
          <div class="min-w-0 space-y-0.5">
            <div class="text-xs font-semibold text-foreground leading-snug">
              {{ s.name }}
            </div>
            <div class="flex items-center gap-1.5">
              <Badge variant="outline" class="font-mono text-[9px] h-4 px-1.5 border-primary/30 text-primary">
                {{ s.category }}
              </Badge>
              <span v-if="s.builtin" class="font-mono text-[9px] text-muted-foreground">Built-in</span>
            </div>
          </div>

          <button
            v-if="!s.builtin"
            type="button"
            :data-testid="`ssh-snippet-delete-${s.id}`"
            title="Xóa snippet"
            class="w-5 h-5 inline-flex items-center justify-center rounded text-muted-foreground hover:text-rose-300 cursor-pointer shrink-0"
            @click="handleDeleteSnippet(s)"
          >
            <Trash2 class="w-3 h-3" />
          </button>
        </div>

        <p v-if="s.description" class="text-[11px] text-muted-foreground leading-snug">
          {{ s.description }}
        </p>

        <pre class="rounded bg-[#0B1120] border border-border/60 px-2 py-1.5 font-mono text-[10px] text-slate-300 overflow-x-auto line-clamp-2 whitespace-pre-wrap break-all">{{ s.command }}</pre>

        <div class="flex flex-wrap items-center gap-1.5 pt-0.5">
          <Button
            type="button"
            size="sm"
            variant="default"
            :data-testid="`ssh-snippet-run-${s.id}`"
            class="h-6 px-2 text-[11px] font-mono bg-primary text-primary-foreground hover:bg-primary/90 cursor-pointer"
            @click="handleRun(s, true)"
          >
            <Play class="w-2.5 h-2.5 mr-1" />
            Chạy
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            :data-testid="`ssh-snippet-paste-${s.id}`"
            class="h-6 px-2 text-[11px] font-mono border-border hover:border-primary/40 cursor-pointer"
            @click="handleRun(s, false)"
          >
            <CornerDownLeft class="w-2.5 h-2.5 mr-1 text-primary" />
            Dán
          </Button>
          <Button
            v-if="props.hasMultiplePanes"
            type="button"
            size="sm"
            variant="outline"
            :data-testid="`ssh-snippet-run-all-${s.id}`"
            title="Chạy trên tất cả các pane đang mở trong tab này"
            class="h-6 px-2 text-[11px] font-mono border-border hover:border-primary/40 cursor-pointer"
            @click="handleRunAll(s)"
          >
            <SplitSquareHorizontal class="w-2.5 h-2.5 mr-1 text-primary" />
            Tất cả
          </Button>
        </div>
      </div>
    </div>
  </aside>
</template>
