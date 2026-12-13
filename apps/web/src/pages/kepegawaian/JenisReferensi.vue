<script setup lang="ts">
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import TypeMaster from '../../components/kepegawaian/TypeMaster.vue';

const route = useRoute();
const router = useRouter();

const tabs = [
  { key: 'unit', label: 'Jenis Unit', kind: 'UNIT' as const, noun: 'jenis unit', usedBy: 'unit organisasi' },
  { key: 'kantor', label: 'Jenis Kantor', kind: 'OFFICE' as const, noun: 'jenis kantor', usedBy: 'kantor' },
  { key: 'jabatan', label: 'Jenis Jabatan', kind: 'POSITION' as const, noun: 'jenis jabatan', usedBy: 'jabatan' },
];

type TabKey = (typeof tabs)[number]['key'];

const activeKey = computed<TabKey>(() => {
  const raw = Array.isArray(route.query.jenis) ? route.query.jenis[0] : route.query.jenis;
  return tabs.find((tab) => tab.key === raw)?.key ?? 'unit';
});

const activeTab = computed(() => tabs.find((tab) => tab.key === activeKey.value) ?? tabs[0]!);

const selectTab = (key: TabKey): void => {
  void router.replace({ query: { ...route.query, jenis: key } });
};
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <span>Kepegawaian</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Jenis &amp; Referensi</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Jenis &amp; Referensi</h1>
      <p class="text-slate-500 text-xs mb-0">Kelola pilihan jenis yang dipakai pada formulir organisasi.</p>
    </div>

    <div class="flex items-center gap-1 border-b border-slate-200" role="tablist" aria-label="Kategori jenis">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        role="tab"
        :aria-selected="activeKey === tab.key"
        aria-controls="jenis-panel"
        class="px-4 py-2.5 text-xs font-semibold border-b-2 -mb-px transition-colors cursor-pointer"
        :class="activeKey === tab.key
          ? 'border-bmis-primary text-bmis-primary'
          : 'border-transparent text-slate-500 hover:text-slate-700 hover:border-slate-300'"
        @click="selectTab(tab.key)"
      >
        {{ tab.label }}
      </button>
    </div>

    <div id="jenis-panel" role="tabpanel" :aria-label="activeTab.label">
      <TypeMaster
        :key="activeTab.kind"
        :kind="activeTab.kind"
        :title="activeTab.label"
        :noun="activeTab.noun"
        :used-by="activeTab.usedBy"
      />
    </div>
  </div>
</template>
