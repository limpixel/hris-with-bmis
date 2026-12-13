<script setup lang="ts">
defineProps<{
  title: string;
  fields: { label: string; value: string; wide?: boolean }[];
}>();
</script>

<template>
  <section class="bg-white rounded-2xl border border-slate-200 shadow-xs p-5">
    <h2 class="text-sm font-bold text-slate-800 mb-3">{{ title }}</h2>
    <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-3">
      <div v-for="field in fields" :key="field.label" :class="field.wide ? 'sm:col-span-2' : ''">
        <dt class="text-[11px] font-semibold uppercase tracking-wide text-slate-400">
          {{ field.label }}
        </dt>
        <dd class="text-xs text-slate-800 mt-0.5 break-words">{{ field.value || '-' }}</dd>
      </div>
    </dl>
  </section>
</template>
