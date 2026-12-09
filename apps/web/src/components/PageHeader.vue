<template>
  <header class="mb-8">
    <nav
      v-if="$slots.breadcrumb"
      class="mb-4 flex items-center gap-2 text-xs"
      aria-label="Breadcrumb"
    >
      <slot name="breadcrumb" />
    </nav>

    <div class="flex flex-wrap items-start gap-4">
      <div>
        <h1 class="text-h1 text-ink-heading">{{ title }}</h1>
        <p v-if="description" class="text-sm text-ink-muted">{{ description }}</p>
      </div>
      <slot name="badge" />
    </div>

    <div v-if="$slots.actions" class="mt-6 flex gap-2">
      <slot name="actions" />
    </div>
  </header>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  description?: string
}>()
</script>
