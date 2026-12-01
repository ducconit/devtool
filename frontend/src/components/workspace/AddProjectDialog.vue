<script setup lang="ts">
import { ref, watch } from "vue";
import { FolderGit2 } from "lucide-vue-next";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { AddProjectInput } from "@/composables/useWorkspaceStore";

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  (e: "update:open", value: boolean): void;
  (e: "create", payload: AddProjectInput): void;
}>();

const name = ref("");
const code = ref("");
const domain = ref("");
const path = ref("");
const branch = ref("main");
const runtime = ref("Go 1.27");
const errorMsg = ref("");

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      name.value = "";
      code.value = "";
      domain.value = "";
      path.value = "";
      branch.value = "main";
      runtime.value = "Go 1.27";
      errorMsg.value = "";
    }
  },
);

function handleSubmit() {
  if (!name.value.trim()) {
    errorMsg.value = "Project name is required.";
    return;
  }
  emit("create", {
    name: name.value,
    code: code.value,
    domain: domain.value,
    path: path.value,
    branch: branch.value,
    runtime: runtime.value,
  });
  emit("update:open", false);
}
</script>

<template>
  <Dialog :open="props.open" @update:open="(v) => emit('update:open', v)">
    <DialogContent class="sm:max-w-[460px] bg-card border-border">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2 text-base">
          <FolderGit2 class="w-4 h-4 text-primary" />
          New Isolated Project Workspace
        </DialogTitle>
        <DialogDescription class="text-xs text-muted-foreground">
          Each project isolates its own local stack, `.test` domain, AI agent panes, and VPS targets.
        </DialogDescription>
      </DialogHeader>

      <form class="space-y-3.5 py-2" @submit.prevent="handleSubmit">
        <div class="grid grid-cols-3 gap-3">
          <div class="col-span-2 space-y-1.5">
            <Label for="proj-name" class="text-xs">Project Name</Label>
            <Input
              id="proj-name"
              v-model="name"
              data-testid="new-project-name-input"
              placeholder="billing-core"
              class="h-8 text-xs font-mono bg-[#060A14] border-border"
            />
          </div>
          <div class="space-y-1.5">
            <Label for="proj-code" class="text-xs">Rail Code</Label>
            <Input
              id="proj-code"
              v-model="code"
              data-testid="new-project-code-input"
              placeholder="BC"
              maxlength="3"
              class="h-8 text-xs font-mono uppercase bg-[#060A14] border-border"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <Label for="proj-domain" class="text-xs">Local Domain</Label>
            <Input
              id="proj-domain"
              v-model="domain"
              placeholder="https://billing.devtool.test"
              class="h-8 text-xs font-mono bg-[#060A14] border-border"
            />
          </div>
          <div class="space-y-1.5">
            <Label for="proj-branch" class="text-xs">Git Branch</Label>
            <Input
              id="proj-branch"
              v-model="branch"
              placeholder="main"
              class="h-8 text-xs font-mono bg-[#060A14] border-border"
            />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <Label for="proj-path" class="text-xs">Workspace Path</Label>
            <Input
              id="proj-path"
              v-model="path"
              placeholder="~/Workspace/billing-core"
              class="h-8 text-xs font-mono bg-[#060A14] border-border"
            />
          </div>
          <div class="space-y-1.5">
            <Label for="proj-runtime" class="text-xs">Primary Runtime</Label>
            <Input
              id="proj-runtime"
              v-model="runtime"
              placeholder="Go 1.27"
              class="h-8 text-xs font-mono bg-[#060A14] border-border"
            />
          </div>
        </div>

        <p v-if="errorMsg" class="text-xs text-destructive font-mono">{{ errorMsg }}</p>

        <DialogFooter class="pt-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            class="cursor-pointer"
            @click="emit('update:open', false)"
          >
            Cancel
          </Button>
          <Button
            type="submit"
            size="sm"
            data-testid="create-project-submit-btn"
            class="bg-primary text-primary-foreground hover:bg-primary/90 font-semibold cursor-pointer"
          >
            Create Workspace
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
