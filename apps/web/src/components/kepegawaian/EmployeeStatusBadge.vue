<script setup lang="ts">
import { computed } from 'vue';
import type { EmploymentStatusRef } from '../../types/employee';
import { statusTone } from '../../utils/employee';

const props = defineProps<{ status: EmploymentStatusRef }>();

const tone = computed(() => statusTone(props.status));

const badgeClass = computed(() => {
  if (tone.value === 'warn') return 'bg-amber-50 text-amber-700 border-amber-200';
  if (tone.value === 'off') return 'bg-slate-100 text-slate-600 border-slate-200';
  return 'bg-emerald-50 text-emerald-700 border-emerald-200';
});

const dotClass = computed(() => {
  if (tone.value === 'warn') return 'bg-amber-500';
  if (tone.value === 'off') return 'bg-slate-400';
  return 'bg-emerald-500';
});
</script>

<template>
  <span
    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border"
    :class="badgeClass"
  >
    <span class="w-1.5 h-1.5 rounded-full" :class="dotClass"></span>
    {{ status.name }}
  </span>
</template>
