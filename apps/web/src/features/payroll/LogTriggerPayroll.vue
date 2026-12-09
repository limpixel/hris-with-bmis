<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Briefcase, Calendar, Clock, AlertCircle, Check, FileText, ArrowRight } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: Log Trigger ──
const logList = ref([
  {
    id: 1,
    executionType: 'CRON_AUTO',
    status: 'SUCCESS',
    periodMonth: 12,
    periodYear: 2026,
    totalEmployees: 150,
    message: 'Eksekusi berhasil',
    executedTime: '2026-12-25 02:00:00',
    executedBy: 'System',
  },
  {
    id: 2,
    executionType: 'MANUAL_TRIGGER',
    status: 'SUCCESS',
    periodMonth: 11,
    periodYear: 2026,
    totalEmployees: 150,
    message: 'Eksekusi manual berhasil',
    executedTime: '2026-11-25 02:00:00',
    executedBy: 'HR-Admin',
  },
  {
    id: 3,
    executionType: 'CRON_AUTO',
    status: 'FAILED',
    periodMonth: 10,
    periodYear: 2026,
    totalEmployees: 0,
    message: 'Gagal: koneksi timeout',
    executedTime: '2026-10-25 02:00:00',
    executedBy: 'System',
  },
]);

const filteredList = computed(() => logList.value);

// ── STATE: Filter ──
const filterExecutionType = ref('Semua');
const filterStatusLog = ref('Semua');
const filterBulanLog = ref('Desember 2026');

// ── EXPORT STATUS ──
const isExporting = ref(false);

const showToast = (msg: string) => {
  console.log('Toast:', msg);
};
</script>

<template>
  <div class="min-h-screen bg-gray-50 py-6">
    <div class="max-w-7xl mx-auto px-4">
      <div class="flex h-screen max-w-full overflow-hidden bg-page">
        <!-- Sidebar -->
        <AppSidebar />

        <!-- Main Content -->
        <div class="ml-64 flex min-h-0 min-w-0 flex-1 flex-col">
          <!-- Header -->
          <header class="shrink-0 border-b border-line px-6 py-5">
            <div class="flex flex-wrap items-start justify-between gap-4">
              <div>
                <h1 class="text-2xl font-bold tracking-tight text-[#171C1F]">
                  Log Trigger Payroll
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Riwayat semua trigger eksekusi payroll (cron & manual)
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="showToast('Fitur ekspor log trigger')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Ekspor Log
                </button>
                <button @click="router.push('/')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Kembali ke Dashboard
                </button>
              </div>
            </div>
          </header>

          <!-- Content -->
          <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">

            <!-- ── FILTER ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Filter Log</h2>

              <div class="grid grid-cols-3 gap-4 mb-4">
                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-2">Tipe Eksekusi</label>
                  <select class="w-full rounded-lg border border-line px-4 py-3 text-sm focus:border-teal-500 focus:outline-none transition-colors">
                    <option value="Semua">Semua</option>
                    <option value="CRON_AUTO">CRON Auto</option>
                    <option value="MANUAL_TRIGGER">Manual Trigger</option>
                  </select>
                </div>

                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-2">Status</label>
                  <select class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors">
                    <option value="Semua">Semua</option>
                    <option value="SUCCESS">Sukses</option>
                    <option value="FAILED">Gagal</option>
                  </select>
                </div>

                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-2">Bulan</label>
                  <select class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors">
                    <option value="Desember 2026">Desember 2026</option>
                    <option value="November 2026">November 2026</option>
                  </select>
                </div>
              </div>
            </div>

            <!-- ── RIWAYAT LOG TRIGGER ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Riwayat Trigger <span class="text-sm text-slate-500">({{ filteredList.length }} trigger)</span></h2>

              <div class="rounded-2xl bg-white overflow-x-auto shadow-2xs">
                <table class="w-full text-sm">
                  <thead>
                    <tr class="border-b border-line">
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">No</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Tipe</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Status</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Bulan</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Pegawai</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Waktu Eksekusi</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Pesan</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(log, index) in filteredList" :key="log.id">
                      <td class="py-3 font-medium text-slate-600">{{ index + 1 }}</td>
                      <td class="py-3 text-slate-600">{{ log.executionType }}</td>
                      <td class="py-3">
                        <span
                          class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-medium"
                          :class="log.status === 'SUCCESS' ? 'bg-green-100 text-green-800' : 'bg-rose-100 text-rose-800'"
                        >
                          {{ log.status }}
                        </span>
                      </td>
                      <td class="py-3 text-slate-500">{{ log.periodMonth }}/{{ log.periodYear }}</td>
                      <td class="py-3 text-slate-500">{{ log.totalEmployees }} pegawai</td>
                      <td class="py-3 text-slate-500">{{ log.executedTime }}</td>
                      <td class="py-3 text-slate-500">{{ log.message }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

          </div>
        </div>
      </div>

      <!-- ── TOAST NOTIFICATION ── -->
      <Transition name="fade">
        <div
          v-if="isExporting"
          class="fixed bottom-6 right-6 z-50 max-w-sm rounded-lg bg-slate-800 px-4 py-3 text-sm text-white shadow-lg"
        >
          <svg class="inline-block mr-2 align-middle" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M12 5v14M5 12h14" />
          </svg>
          {{ isExporting ? 'Mengekspor log...' : '' }}
        </div>
      </Transition>
    </div>
  </div>
</template>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>