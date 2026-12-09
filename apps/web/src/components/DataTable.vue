<template>
  <div class="my-4 overflow-x-auto rounded-card border border-line shadow-card">
    <table class="w-full text-sm">
      <thead>
        <tr>
          <th
            v-for="(col, index) in columns"
            :key="index"
            class="min-w-[120px] border-b border-line-soft py-3 text-overline uppercase text-ink-muted"
          >
            {{ col.label }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(row, rowIndex) in rows" :key="rowIndex" class="border-b border-line-soft">
          <td
            v-for="(cell, cellIndex) in row.cells"
            :key="cellIndex"
            class="min-w-[120px] px-6 py-4"
          >
            <span v-if="cell.type === 'avatar'" class="flex items-center">
              <img
                v-if="cell.avatar"
                :src="cell.avatar"
                alt=""
                class="h-10 w-10 rounded-full object-cover"
              />
              <span
                v-else
                class="flex h-10 w-10 items-center justify-center rounded-full bg-info-soft text-xs font-bold text-info"
                >{{ initials(cell.name) }}</span
              >
              <span class="ml-3">
                <span v-if="cell.name" class="block font-semibold text-ink-heading">
                  {{ cell.name }}
                </span>
                <span v-if="cell.meta" class="block text-caption text-ink-muted">
                  {{ cell.meta }}
                </span>
              </span>
            </span>
            <span v-else-if="cell.type === 'badge'">
              <span
                v-for="badge in cell.badges ?? []"
                :key="badge.text"
                class="inline-flex items-center rounded-full px-2 py-0.5 text-caption"
                :class="badgeClass(badge.color)"
              >
                {{ badge.text }}
              </span>
            </span>
            <span v-else-if="cell.type === 'button'">
              <BaseButton variant="ghost" class="text-caption text-ink-muted"> Detail </BaseButton>
            </span>
            <span v-else class="text-ink-body">{{ cell.value }}</span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import BaseButton from './BaseButton.vue'

type Cell = {
  type?: string
  value?: string
  name?: string
  meta?: string
  avatar?: string
  badges?: { text: string; color: string }[]
}

defineProps<{
  columns: { label: string }[]
  rows: { cells: Cell[] }[]
}>()

const badgeClasses: Record<string, string> = {
  success: 'bg-success-soft text-success',
  warning: 'bg-warning-soft text-warning',
  danger: 'bg-danger-soft text-danger',
  info: 'bg-info-soft text-info',
  neutral: 'bg-neutral-soft text-neutral',
}

function badgeClass(color: string) {
  return badgeClasses[color] ?? badgeClasses.neutral
}

function initials(name: string | undefined) {
  return (name ?? '')
    .split(' ')
    .map((part) => part[0])
    .slice(0, 2)
    .join('')
    .toUpperCase()
}
</script>
