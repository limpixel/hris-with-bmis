<template>
  <div class="relative group">
    <select
      ref="select"
      :id="id"
      class="select w-full rounded-control bg-surface-subtle border border-line px-4 py-2.5 text-body pr-12"
    >
      <option
        v-for="(option, index) in options"
        :key="index"
        :value="option.value"
      >
        {{ option.label }}
      </option>
    </select>

    <!-- Chevron Icon -->
    <svg
      class="absolute right-3 top-1/2 -translate-y-1/2 text-ink-subtle"
      fill="none"
      stroke="currentColor"
      viewBox="0 0 24 24"
    >
      <path
        class="stroke-2"
        d="M3 12l2-2m6 2l2-2m7 2a9 9 0 11-18 0 9 9 0 0118 0zm-6 0a5 5 0 10-10 0 5 5 0 0110 0z"
      />
    </svg>
  </div>
</template>

<script setup>
defineProps({
  modelValue: {
    type: [String, Number],
    default: ''
  },
  'update:modelValue': {
    type: Function,
    required: true
  },
  options: {
    type: Array,
    required: true
  },
  label: {
    type: String,
    default: ''
  },
  id: {
    type: String,
    default: 'select'
  }
})

defineEmits(['update:modelValue', 'change'])
</script>