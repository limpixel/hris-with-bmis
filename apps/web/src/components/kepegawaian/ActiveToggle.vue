<script setup lang="ts">
defineProps<{
  modelValue: boolean;
  label: string;
  description?: string;
  disabled?: boolean;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void;
}>();
</script>

<template>
  <div class="flex items-center justify-between gap-4 rounded-xl border border-slate-200 p-4">
    <div>
      <p class="text-xs font-bold text-slate-700">{{ label }}</p>
      <p v-if="description" class="text-[11px] text-slate-500 mt-0.5">{{ description }}</p>
    </div>
    <button
      type="button"
      role="switch"
      :aria-checked="modelValue"
      :aria-label="label"
      :disabled="disabled"
      class="relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors cursor-pointer focus:outline-none focus-visible:ring-2 focus-visible:ring-bmis-primary focus-visible:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed"
      :class="modelValue ? 'bg-bmis-primary' : 'bg-slate-300'"
      @click="emit('update:modelValue', !modelValue)"
    >
      <span
        class="inline-block h-4 w-4 rounded-full bg-white shadow-sm transition-transform"
        :class="modelValue ? 'translate-x-6' : 'translate-x-1'"
      />
    </button>
  </div>
</template>
