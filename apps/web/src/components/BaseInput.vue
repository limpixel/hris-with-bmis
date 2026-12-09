<template>
  <input
    v-bind="$attrs"
    :id="id"
    :type="type"
    :value="modelValue"
    :placeholder="placeholder"
    :disabled="disabled"
    class="h-10 w-full rounded-control border bg-surface-subtle px-4 text-sm text-ink-body transition-colors placeholder:text-ink-subtle focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:bg-surface-muted disabled:text-ink-subtle"
    :class="
      invalid
        ? 'border-danger focus:border-danger focus:ring-danger/30'
        : 'border-line focus:border-brand focus:ring-brand-ring'
    "
    @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
  />
</template>

<script setup lang="ts">
defineOptions({ inheritAttrs: false })

withDefaults(
  defineProps<{
    modelValue?: string
    id?: string
    type?: string
    placeholder?: string
    disabled?: boolean
    invalid?: boolean
  }>(),
  { modelValue: '', type: 'text', placeholder: '' },
)

const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
</script>
