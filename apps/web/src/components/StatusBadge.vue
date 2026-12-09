<template>
  <span
    class="inline-flex items-center rounded-full px-8 py-2.5 text-caption font-semibold"
  >
    <span
      v-if="status"
      class="w-1.5 h-1.5 rounded-full mr-2"
      :class="[
        'bg-' + status,
        status === 'success' && 'dot-success',
        status === 'warning' && 'dot-warning',
        status === 'danger' && 'dot-danger',
        status === 'info' && 'dot-info',
        status === 'neutral' && 'dot-neutral'
      ]"
    ></span>
    {{ statusText }}
  </span>
</template>

<script setup>
defineProps({
  status: {
    type: String,
    required: true
  },
  statusText: {
    type: String,
    required: true
  }
})
</script>