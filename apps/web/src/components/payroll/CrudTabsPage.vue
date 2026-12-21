<script setup lang="ts">
import { ref, watch } from 'vue';
import { Layers } from 'lucide-vue-next';
import GenericCrudPanel from './GenericCrudPanel.vue';
import type { CrudTab } from '../../services/genericCrud';

const props = defineProps<{
  title: string;
  subtitle: string;
  tabs: CrudTab[];
}>();

const activeKey = ref(props.tabs[0]?.key ?? '');

watch(
  () => props.tabs,
  (tabs) => {
    if (!tabs.some((tab) => tab.key === activeKey.value)) {
      activeKey.value = tabs[0]?.key ?? '';
    }
  },
);
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <router-link to="/payroll/komponen" class="hover:text-bmis-primary transition-colors">Payroll</router-link>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">{{ title }}</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">{{ title }}</h1>
      <p class="text-slate-500 text-xs mb-0">{{ subtitle }}</p>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs p-2">
      <div class="flex flex-wrap items-center gap-1.5" role="tablist" :aria-label="`Kategori ${title}`">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          role="tab"
          :aria-selected="activeKey === tab.key"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors cursor-pointer"
          :class="
            activeKey === tab.key
              ? 'bg-[#0058BE] text-white shadow-xs'
              : 'text-slate-600 hover:bg-slate-100 hover:text-[#0058BE]'
          "
          @click="activeKey = tab.key"
        >
          <Layers v-if="activeKey === tab.key" :size="12" />
          <span>{{ tab.label }}</span>
        </button>
      </div>
    </div>

    <template v-for="tab in tabs" :key="tab.key">
      <GenericCrudPanel v-if="tab.key === activeKey" :config="tab.config" />
    </template>
  </div>
</template>
