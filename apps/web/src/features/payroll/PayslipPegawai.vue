<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Users, Briefcase, FileText, Check, Clock, ArrowRight } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: Daftar Slip Gaji ──
const slipList = ref([
  {
    id: 1,
    nip: '12345',
    nama: 'Andi Wijaya',
    bulan: 'Desember 2026',
    gajiPokok: 8500000,
    tunjangan: 1250000,
    potongan: 450000,
    gajiBersih: 9250000,
    status: 'Final',
  },
  {
    id: 2,
    nip: '67890',
    nama: 'Budi Santoso',
    bulan: 'Desember 2026',
    gajiPokok: 12500000,
    tunjangan: 1850000,
    potongan: 750000,
    gajiBersih: 13600000,
    status: 'Final',
  },
  {
    id: 3,
    nip: '13579',
    nama: 'Citra Dewi',
    bulan: 'Desember 2026',
    gajiPokok: 10500000,
    tunjangan: 950000,
    potongan: 350000,
    gajiBersih: 11100000,
    status: 'Final',
  },
]);

const filteredList = computed(() => slipList.value);

// ── STATE: Filter ──
const filterBulan = ref('Desember 2026');
const filterStatus = ref('Semua');

// ── EXPORT STATUS ──
const isExporting = ref(false);

const exportSlip = () => {
  isExporting.value = true;
  setTimeout(() => {
    isExporting.value = false;
    showToast('Slip gaji berhasil diekspor');
  }, 600);
};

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
                  Daftar Slip Gaji Pegawai
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Lihat dan download slip gaji pegawai per periode
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="exportSlip" :disabled="isExporting" class="flex justify-center items-center rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M12 5v14M5 12h14" />
                  </svg>
                  {{ isExporting ? 'Mengekspor...' : 'Ekspor Semua Slip' }}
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
              <h2 class="text-xl font-bold text-slate-800 mb-4">Filter</h2>

              <div class="grid grid-cols-2 gap-4 mb-4">
                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-2">Bulan</label>
                  <select class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors">
                    <option>Desember 2026</option>
                    <option>November 2026</option>
                    <option>Oktober 2026</option>
                    <option>September 2026</option>
                  </select>
                </div>

                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-2">Status</label>
                  <select class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors">
                    <option value="Semua">Semua</option>
                    <option value="Final">Final</option>
                    <option value="Draft">Draft</option>
                  </select>
                </div>
              </div>
            </div>

            <!-- ── DAFTAR SLIP Gaji ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Daftar Slip Gaji <span class="text-sm text-slate-500">({{ filteredList.length }})</span></h2>

              <div class="rounded-2xl bg-white overflow-x-auto shadow-2xs">
                <table class="w-full text-sm">
                  <thead>
                    <tr class="border-b border-line">
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">No</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">NIP</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Nama Pegawai</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Bulan</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Gaji Pokok</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Gaji Bersih</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(slip, index) in filteredList" :key="slip.id">
                      <td class="py-3 font-medium text-slate-600">{{ index + 1 }}</td>
                      <td class="py-3 text-slate-700">{{ slip.nip }}</td>
                      <td class="py-3 text-slate-700">{{ slip.nama }}</td>
                      <td class="py-3 text-slate-500">{{ slip.bulan }}</td>
                      <td class="py-3 text-teal-600">Rp {{ slip.gajiPokok.toLocaleString() }}</td>
                      <td class="py-3 text-teal-600">Rp {{ slip.gajiBersih.toLocaleString() }}</td>
                      <td class="py-3">
                        <span
                          class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-medium"
                          :class="slip.status === 'Final' ? 'bg-green-100 text-green-800' : 'bg-slate-100 text-slate-500'"
                        >
                          {{ slip.status }}
                        </span>
                      </td>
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
          {{ isExporting ? 'Mengekspor slip...' : '' }}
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