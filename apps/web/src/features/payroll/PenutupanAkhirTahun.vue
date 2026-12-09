<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Users, Briefcase, Calendar, CheckCircle, Clock, Award, ArrowRight, PieChart } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── DATA TAHUNAN ──
const penutupanList = ref([
  {
    id: 1,
    tahun: 2026,
    totalPegawai: 150,
    totalGajiPokok: 1250000000,
    totalTunjangan: 250000000,
    totalPotongan: 180000000,
    totalBruto: 1500000000,
    totalNetto: 1120000000,
    pph21Total: 140000000,
    status: 'Sedang Proses',
    progres: 75,
  },
  {
    id: 2,
    tahun: 2025,
    totalPegawai: 145,
    totalGajiPokok: 1180000000,
    totalTunjangan: 230000000,
    totalPotongan: 170000000,
    totalBruto: 1410000000,
    totalNetto: 1050000000,
    pph21Total: 130000000,
    status: 'Selesai',
    progres: 100,
  },
]);

// ── FILTER ──
const filterTahun = ref(2026);

// ── AMBIL DATA TAHUN YANG PILIHAN ──
const penutupanAktif = computed(() => {
  const item = penutupanList.value.find((i) => i.tahun === filterTahun.value);
  return item || { id: 0, tahun: filterTahun.value, totalPegawai: 0, totalGajiPokok: 0, totalTunjangan: 0, totalPotongan: 0, totalBruto: 0, totalNetto: 0, pph21Total: 0, status: 'Belum Diatur', progres: 0 };
});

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
                  Penutupan Akhir Tahun
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Proses penutupan payroll dan perhitungan pajak tahunan
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="showToast('Fitur ekspor laporan penutupan')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Ekspor Laporan
                </button>
                <button @click="router.push('/')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Kembali ke Dashboard
                </button>
              </div>
            </div>
          </header>

          <!-- Content -->
          <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">

            <!-- ── RINGKASAN TAHUNAN ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Ringkasan Tahunan {{ filterTahun }}</h2>

              <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
                <!-- Total Pegawai -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <div class="text-2xl font-bold text-teal-600">{{ penutupanAktif.totalPegawai }}</div>
                    <div class="text-sm text-slate-500 mt-1">Total Pegawai</div>
                  </div>
                </div>

                <!-- Total Bruto -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <div class="text-2xl font-bold text-teal-600">Rp {{ penutupanAktif.totalBruto.toLocaleString() }}</div>
                    <div class="text-sm text-slate-500 mt-1">Total Bruto</div>
                  </div>
                </div>

                <!-- Total Potongan -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <div class="text-2xl font-bold text-rose-600">Rp {{ penutupanAktif.totalPotongan.toLocaleString() }}</div>
                    <div class="text-sm text-slate-500 mt-1">Total Potongan</div>
                  </div>
                </div>

                <!-- PPh 21 -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <div class="text-2xl font-bold text-teal-600">Rp {{ penutupanAktif.pph21Total.toLocaleString() }}</div>
                    <div class="text-sm text-slate-500 mt-1">PPh 21</div>
                  </div>
                </div>
              </div>

              <!-- ── PROGRES PROSES ── -->
              <div v-if="penutupanAktif.progres > 0">
                <div class="mb-4">
                  <h3 class="text-sm font-medium text-slate-700 mb-2">Proses Penutupan</h3>
                  <div class="bg-slate-100 rounded-full h-2.5 w-full">
                    <div
                      class="bg-teal-600 rounded-full h-2.5 transition-all duration-500 ease-in-out w-{{ penutupanAktif.progres }}%"
                      style="width: {{ penutupanAktif.progres }}%"
                    ></div>
                  </div>
                  <div class="flex justify-between text-xs text-slate-500 mt-1">
                    <span>Progres: {{ penutupanAktif.progres }}%</span>
                    <span v-if="penutupanAktif.status === 'Sedang Proses'">Sedang proses</span>
                    <span v-else>Selesai</span>
                  </div>
                </div>
              </div>

              <!-- ── STATUS TAHUN LAIN ── -->
              <div class="mt-6 pt-6 border-t border-line">
                <h3 class="text-sm font-medium text-slate-700 mb-4">Tahun Sebelumnya</h3>
                <div class="grid grid-cols-2 gap-2">
                  <button
                    v-for="(tahunData) in penutupanList"
                    :key="tahunData.tahun"
                    type="button"
                    @click="showToast('Laporan ' + tahunData.tahun + ' tersedia')"
                    class="rounded-lg border border-line px-3 py-1.5 text-xs font-medium text-slate-600 hover:bg-surface-subtle transition-colors"
                  >
                    {{ tahunData.tahun }} ({{
                      tahunData.status === 'Selesai' ? 'Selesai' : 'Proses'
                    }})
                  </button>
                </div>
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
          {{ isExporting ? 'Mengekspor laporan...' : '' }}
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