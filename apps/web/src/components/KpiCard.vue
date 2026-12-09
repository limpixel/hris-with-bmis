<template>
  <div
    class="w-full rounded-card border border-line bg-surface p-6 shadow-card min-h-[198px] flex flex-col gap-4"
  >
    <div class="flex items-baseline gap-2">
      <div
        class="flex h-16 w-16 items-center justify-center rounded-chip border border-brand-ring bg-brand-soft"
      >
        <slot name="icon" />
      </div>
      <div>
        <p class="text-overline uppercase text-ink-subtle">{{ label }}</p>
        <p class="text-display text-ink-heading">{{ value }}</p>
      </div>
    </div>

    <p v-if="subtitle" class="text-caption text-ink-subtle">{{ subtitle }}</p>

    <div class="mt-auto flex justify-between text-caption text-ink-subtle">
      <slot name="footer-left" />
      <slot name="footer-right" />
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps({
  value: {
    type: String,
    default: '0',
  },
  label: {
    type: String,
    default: 'Label',
  },
  subtitle: {
    type: String,
    default: '',
  },
})
</script>
