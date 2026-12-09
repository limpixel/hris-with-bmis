<template>
  <button
    :type="type"
    :disabled="disabled"
    class="inline-flex h-10 items-center justify-center gap-2 rounded-control px-4 text-sm font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
    :class="{
      'bg-brand text-white hover:bg-brand-strong active:bg-brand-deep': variant === 'primary',
      'border border-line bg-surface text-ink-body hover:bg-surface-subtle':
        variant === 'secondary',
      'text-ink-body hover:bg-surface-muted': variant === 'ghost',
    }"
  >
    <slot>{{ label }}</slot>
  </button>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    label?: string
    variant?: 'primary' | 'secondary' | 'ghost'
    type?: 'button' | 'submit' | 'reset'
    disabled?: boolean
    /** Accepted for existing call sites; icons come from the icon set used by each page. */
    icon?: unknown
  }>(),
  { variant: 'primary', type: 'button', disabled: false },
)
</script>
