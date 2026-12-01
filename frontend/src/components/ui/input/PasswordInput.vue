<script setup lang="ts">
import { ref, type HTMLAttributes } from 'vue'
import { useVModel } from '@vueuse/core'
import { Eye, EyeOff } from 'lucide-vue-next'
import { cn } from 'cn'

defineOptions({
  inheritAttrs: false,
})

const props = defineProps<{
  defaultValue?: string | number
  modelValue?: string | number
  class?: HTMLAttributes['class']
  wrapperClass?: HTMLAttributes['class']
  disabled?: boolean
}>()

const emits = defineEmits<{
  (e: 'update:modelValue', payload: string | number): void
}>()

const modelValue = useVModel(props, 'modelValue', emits, {
  passive: true,
  defaultValue: props.defaultValue,
})

const showPassword = ref(false)
</script>

<template>
  <div :class="cn('relative w-full', props.wrapperClass)">
    <input
      v-bind="$attrs"
      v-model="modelValue"
      data-slot="password-input"
      :type="showPassword ? 'text' : 'password'"
      :disabled="props.disabled"
      :class="cn(
        'w-full min-w-0 h-8 px-2.5 pr-8 rounded-md bg-[#060A14] border border-border font-mono text-xs text-foreground placeholder:text-muted-foreground outline-none transition-colors focus:border-primary/50 focus-visible:border-primary/50 focus-visible:ring-2 focus-visible:ring-primary/25 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50',
        props.class,
      )"
    />
    <button
      type="button"
      data-slot="password-toggle"
      :disabled="props.disabled"
      :aria-label="showPassword ? 'Hide password' : 'Show password'"
      :aria-pressed="showPassword"
      :title="showPassword ? 'Hide password' : 'Show password'"
      class="absolute right-1.5 top-1/2 -translate-y-1/2 inline-flex items-center justify-center w-6 h-6 rounded text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:text-primary transition-colors cursor-pointer disabled:pointer-events-none disabled:opacity-50"
      @click="showPassword = !showPassword"
    >
      <EyeOff v-if="showPassword" class="w-3.5 h-3.5" />
      <Eye v-else class="w-3.5 h-3.5" />
    </button>
  </div>
</template>
