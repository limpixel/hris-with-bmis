<script setup lang="ts">
import { ref } from 'vue';
import { CalendarCheck, Layers } from 'lucide-vue-next';
import GenericCrudPanel from '../../components/payroll/GenericCrudPanel.vue';
import AttendanceRecapPanel from '../../components/payroll/AttendanceRecapPanel.vue';
import { bmisTabs } from '../../config/payrollCrudConfigs';

const activeKey = ref(bmisTabs[0]?.key ?? '');
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
        <router-link to="/payroll/komponen" class="hover:text-bmis-primary transition-colors">Payroll</router-link>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Presensi & Cuti BMIS</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Presensi & Cuti BMIS</h1>
      <p class="text-slate-500 text-xs mb-0">
        Kelola jenis cuti, roster, kehadiran, pengajuan cuti, penugasan lembur, dan rekap kehadiran.
      </p>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs p-2">
      <div class="flex flex-wrap items-center gap-1.5" role="tablist" aria-label="Kategori BMIS Payroll">
        <button
          v-for="tab in bmisTabs"
          :key="tab.key"
          type="button"
          role="tab"
          :aria-selected="activeKey === tab.key"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors cursor-pointer"
          :class="activeKey === tab.key ? 'bg-[#0058BE] text-white shadow-xs' : 'text-slate-600 hover:bg-slate-100 hover:text-[#0058BE]'"
          @click="activeKey = tab.key"
        >
          <Layers v-if="activeKey === tab.key" :size="12" />
          <span>{{ tab.label }}</span>
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeKey === 'attendance-recap'"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors cursor-pointer"
          :class="activeKey === 'attendance-recap' ? 'bg-[#0058BE] text-white shadow-xs' : 'text-slate-600 hover:bg-slate-100 hover:text-[#0058BE]'"
          @click="activeKey = 'attendance-recap'"
        >
          <CalendarCheck :size="12" />
          <span>Rekap Kehadiran</span>
        </button>
      </div>
    </div>

    <AttendanceRecapPanel v-if="activeKey === 'attendance-recap'" />
    <template v-for="tab in bmisTabs" :key="tab.key">
      <GenericCrudPanel v-if="tab.key === activeKey" :config="tab.config" />
    </template>
  </div>
</template>
