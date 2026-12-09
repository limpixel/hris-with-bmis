<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Users, Briefcase, CheckCircle, Clock, ArrowRight, Banknote, CreditCard, Calendar } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: Data Pembayaran ──
const pembayaranList = ref([
  {
    id: 1,
    nip: '12345',
    nama: 'Andi Wijaya',
    bulan: 'Desember 2026',
    gajiBersih: 9250000,
    tanggalBayar: '30 Des 2026',
    metode: 'Transfer Bank',
    status: 'Sukses',
  },
  {
    id: 2,
    nip: '67890',
    nama: 'Budi Santoso',
    bulan: 'Desember 2026',
    gajiBersih: 13600000,
    tanggalBayar: '30 Des 2026',
    metode: 'Transfer Bank',
    status: 'Sukses',
  },
  {
    id: 3,
    nip: '13579',
    nama: 'Citra Dewi',
    bulan: 'Desember 2026',
    gajiBersih: 11100000,
    tanggalBayar: '29 Des 2026',
    metode: 'Transfer Bank',
    status: 'Sukses',
  },
]);

const filteredList = computed(() => pembayaranList.value);

// ── STATE: Filter ──
const filterBulanPembayaran = ref('Desember 2026');
const filterStatusPembayaran = ref('Semua');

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
                  Pembayaran Payroll
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Riwayat dan konfirmasi pembayaran gaji pegawai
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="showToast('Fitur ekspor data pembayaran')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Ekspor Data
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
              <h2 class="text-xl font-bold text-slate-800 mb-4">Filter Pembayaran</h2>

              <div class="grid grid-cols-2 gap-4 mb-4">
                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-2">Bulan</label>
                  <select class="w-full rounded-lg border border-line px-4 py-3 text-sm focus:border-teal-500 focus:outline-none transition-colors">
                    <option>Desember 2026</option>
                    <option>November 2026</option>
                  </select>
                </div>

                <div>
                  <label class="block text-sm font-medium text-slate-700 mb-2">Status</label>
                  <select class="w-full rounded-lg border border-line px-4 py-3 text-sm focus:border-teal-500 focus:outline-none transition-colors">
                    <option value="Semua">Semua</option>
                    <option value="Sukses">Sukses</option>
                    <option value="Gagal">Gagal</option>
                  </select>
                </div>
              </div>
            </div>

            <!-- ── RIWAYAT PEMBAYARAN ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Riwayat Pembayaran <span class="text-sm text-slate-500">({{ filteredList.length }})</span></h2>

              <div class="rounded-2xl bg-white overflow-x-auto shadow-2xs">
                <table class="w-full text-sm">
                  <thead>
                    <tr class="border-b border-line">
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">No</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">NIP</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Nama</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Bulan</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Gaji Bersih</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Tanggal Bayar</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Metode</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(pembayaran, index) in filteredList" :key="pembayaran.id">
                      <td class="py-3 font-medium text-slate-600">{{ index + 1 }}</td>
                      <td class="py-3 text-slate-700">{{ pembayaran.nip }}</td>
                      <td class="py-3 text-slate-700">{{ pembayaran.nama }}</td>
                      <td class="py-3 text-slate-500">{{ pembayaran.bulan }}</td>
                      <td class="py-3 text-teal-600">Rp {{ pembayaran.gajiBersih.toLocaleString() }}</td>
                      <td class="py-3 text-slate-500">{{ pembayaran.tanggalBayar }}</td>
                      <td class="py-3 text-slate-500">{{ pembayaran.metode }}</td>
                      <td class="py-3">
                        <span
                          class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-medium"
                          :class="pembayaran.status === 'Sukses' ? 'bg-green-100 text-green-800' : 'bg-rose-100 text-rose-800'"
                        >
                          {{ pembayaran.status }}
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
          {{ isExporting ? 'Mengekspor data...' : '' }}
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