<template>
  <div class="tab-bar bg-surface-subtle border border-line rounded-control">
    <div
      class="flex gap-2 rounded-control px-24 py-4"
      role="tablist"
    >
      <slot
        v-for="(tab, index) in tabs"
        :key="index"
      >
        <button
          :class="[
            'tab-item',
            { 'tab-item-active': tab.active },
            { 'tab-item-disabled': tab.disabled }
          ]"
          @click="selectTab(index)"
          :aria-disabled="tab.disabled"
          :aria-selected="tab.active"
        >
          <span
            class="text-sm font-semibold"
            :class="{
              'text-ink-strong': tab.active,
              'text-ink-muted': !tab.active
            }"
          >
            {{ tab.label }}
          </span>
          <span
            v-if="tab.badge"
            class="inline-flex items-center rounded-full bg-neutral-soft text-neutral px-2 py-0.5 text-caption ml-2"
          >
            {{ tab.badge.count }}
          </span>
        </button>
      </slot>
    </div>
  </div>
</template>

<script setup>
defineProps({
  tabs: {
    type: Array,
    default: () => [
      { label: 'Menunggu Persetujuan', active: true, badge: { count: 4 } },
      { label: 'Riwayat Cuti', active: false },
      { label: 'Saldo Cuti Karyawan', active: false }
    ]
  }
})

defineEmits(['update:tabs'])

function selectTab(index) {
  // Emit updated tabs state
  const tabs = [...tabs.value]
  tabs.forEach((t, i) => {
    t.active = i === index
  })
  emit('update:tabs', tabs)
}
</script>