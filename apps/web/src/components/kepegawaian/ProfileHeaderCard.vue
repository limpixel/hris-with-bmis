<script setup lang="ts">
import { computed } from 'vue';
import type { EmployeeDetail } from '../../types/employee';
import { displayAssignment, displayName } from '../../utils/employee';
import EmployeeStatusBadge from './EmployeeStatusBadge.vue';

const props = defineProps<{ employee: EmployeeDetail }>();

const name = computed(() => displayName(props.employee.person));
const initials = computed(() =>
  name.value
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join(''),
);
const current = computed(() => displayAssignment(props.employee.assignments));
const unitLabel = computed(() => {
  const assignment = current.value;
  if (!assignment) return '-';
  return assignment.parentUnitName
    ? `${assignment.parentUnitName} / ${assignment.unitName}`
    : assignment.unitName;
});
</script>

<template>
  <section class="bg-white rounded-2xl border border-slate-200 shadow-xs p-5">
    <div class="flex flex-wrap items-center gap-4">
      <div class="w-16 h-16 rounded-2xl bg-bmis-primary text-white flex items-center justify-center text-xl font-bold shadow-sm">
        {{ initials }}
      </div>
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-lg font-bold text-slate-900">{{ name }}</h2>
          <EmployeeStatusBadge :status="employee.employmentStatus" />
        </div>
        <p class="text-xs text-slate-500 mt-0.5 font-mono">{{ employee.employeeNumber }}</p>
        <p class="text-xs text-slate-700 mt-1 font-semibold">
          {{ current?.positionName ?? '-' }}
        </p>
        <p class="text-[11px] text-slate-400">{{ unitLabel }}</p>
      </div>
    </div>
  </section>
</template>
