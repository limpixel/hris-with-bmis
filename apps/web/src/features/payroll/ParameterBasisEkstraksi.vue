<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Users, Briefcase, Calendar, CheckCircle, Clock, FileText, RefreshCw, TrendingUp, TrendingDown, ArrowRight } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: Konfigurasi Parameter per Bulan ──
const bulanList = ref([
  { id: 1, nama: 'Januari', selected: false },
  { id: 2, nama: 'Februari', selected: false },
  { id: 3, nama: 'Maret', selected: false },
  { id: 4, nama: 'April', selected: false },
  { id: 5, nama: 'Mei', selected: false },
  { id: 6, nama: 'Juni', selected: false },
  { id: 7, nama: 'Juli', selected: false },
  { id: 8, nama: 'Agustus', selected: false },
  { id: 9, nama: 'September', selected: false },
  { id: 10, nama: 'Oktober', selected: false },
  { id: 11, nama: 'November', selected: false },
  { id: 12, nama: 'Desember', selected: false },
]);

const tahunList = ref([2024, 2025, 2026]);
const selectedBulan = ref(1);
const selectedTahun = ref(2026);

// ── STATE: Tag Komponen Sementara ──
const tagKomponen = ref('');
const komponenSementaraList = ref([
  { id: 1, nama: 'THR', isActive: false },
  { id: 2, nama: 'Bonus Projek', isActive: false },
  { id: 3, nama: 'Bonus Kinerja', isActive: false },
]);

// ── STATE: Pegawai Filter ──
const pegawaiList = ref([
  { id: 1, nama: 'Andi Wijaya', nip: '12345', eselon: 'III', departemen: 'Operasional' },
  { id: 2, nama: 'Budi Santoso', nip: '67890', eselon: 'IV', departemen: 'Keuangan' },
  { id: 3, nama: 'Citra Dewi', nip: '13579', eselon: 'II', departemen: 'HRD' },
  { id: 4, nama: 'Dedi Pramana', nip: '24680', eselon: 'V', departemen: 'Operasional' },
  { id: 5, nama: 'Eka Putri', nip: '35791', eselon: 'III', departemen: 'Kepegawaian' },
]);

const selectedPegawai = ref([]);

// ── TOTAL & STATISTIK ──
const totalPegawai = computed(() => pegawaiList.value.length);
const totalTerpilih = computed(() => selectedPegawai.value.length);

// ── EXPORT STATUS ──
const isExporting = ref(false);

const generateReport = () => {
  isExporting.value = true;
  setTimeout(() => {
    isExporting.value = false;
    showToast('Rekapitulasi parameter berhasil diekspor (.xlsx)');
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
                  Parameter Basis Ekstraksi
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Konfigurasi parameter pengambilan data per bulan dan komponen tambahan
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="generateReport" :disabled="isExporting" class="flex items-center justify-center rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M12 5v14M5 12h14" />
                  </svg>
                  {{ isExporting ? 'Mengekstrak...' : 'Ekspor Parameter' }}
                </button>
                <button @click="router.push('/')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Kembali ke Dashboard
                </button>
              </div>
            </div>
          </header>

          <!-- Content -->
          <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">

            <!-- ── PILIH BULAN & TAHUN ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-6">Periode Pengambilan Data</h2>

              <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
                <div>
                  <div class="rounded-2xl bg-white border-t border-teal-600/60 p-4 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Bulan</h3>
                    <div class="space-y-3">
                      <button
                        v-for="(bulan, index) in bulanList"
                        :key="bulan.id"
                        type="button"
                        @click="selectedBulan = bulan.id"
                        :class="
                          selectedBulan === bulan.id
                            ? 'rounded-lg bg-teal-50 px-3 py-1.5 text-sm font-medium text-teal-600'
                            : 'rounded-lg border border-line px-3 py-1.5 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors'
                        "
                      >
                        {{ bulan.nama }}
                      </button>
                    </div>
                  </div>
                </div>

                <div>
                  <div class="rounded-2xl bg-white border-t border-teal-600/60 p-4 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Tahun</h3>
                    <select
                      v-model="selectedTahun"
                      class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors"
                    >
                      <option v-for="tahun in tahunList" :key="tahun" :value="tahun">
                        {{ tahun }}
                      </option>
                    </select>
                  </div>
                </div>

                <div>
                  <div class="rounded-2xl bg-white border-t border-teal-600/60 p-4 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Tag Komponen</h3>
                    <div class="space-y-3">
                      <button
                        v-for="(tag, index) in komponenSementaraList"
                        :key="tag.id"
                        type="button"
                        @click="showToast('Tag ' + tag.nama + ' ditambahkan')"
                        :class="
                          tag.isActive
                            ? 'rounded-lg bg-teal-50 px-3 py-1.5 text-sm font-medium text-teal-600'
                            : 'rounded-lg border border-line px-3 py-1.5 text-sm font-medium text-slate-600 hover:bg-teal-100 transition-colors'
                        "
                      >
                        {{ tag.nama }}
                        <span v-if="!tag.isActive" class="text-xs text-teal-500">+</span>
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- ── PILIH PEGAWAI ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Pegawai Terpilih</h2>

              <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Daftar Pegawai</h3>
                    <div class="overflow-x-auto">
                      <table class="w-full text-sm">
                        <thead>
                          <tr class="border-b border-line">
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">No</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Nama</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">NIP</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Eselon</th>
                            <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Departemen</th>
                          </tr>
                        </thead>
                        <tbody>
                          <tr v-for="(pegawai, index) in pegawaiList" :key="pegawai.id">
                            <td class="py-2.5 font-medium text-slate-600">{{ index + 1 }}</td>
                            <td class="py-2.5 text-slate-700">{{ pegawai.nama }}</td>
                            <td class="py-2.5 text-slate-600">{{ pegawai.nip }}</td>
                            <td class="py-2.5 text-slate-600">{{ pegawai.eselon }}</td>
                            <td class="py-2.5 text-slate-500">{{ pegawai.departemen }}</td>
                          </tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </div>

                <div>
                  <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Parameter Terpilih</h3>

                    <p class="text-sm text-slate-500 mb-4">
                      {{ totalTerpilih }} dari {{ totalPegawai }} pegawai terpilih
                    </p>

                    <p class="text-xs text-slate-500">
                      Bulan: {{ selectedBulan }} / {{ selectedTahun }}
                    </p>

                    <button
                      type="button"
                      @click="showToast('Parameter diekspor untuk ' + totalTerpilih + ' pegawai')"
                      class="flex justify-center items-center w-full  rounded-lg bg-[#0084c4] px-4 py-3 text-xs font-medium text-white hover:bg-[#006fa3] transition-colors"
                    >
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <path d="M12 5v14M5 12h14" />
                      </svg>
                      Terapkan Parameter
                    </button>

                    <p class="mt-3 text-xs text-slate-500">
                      Parameter akan diterapkan berdasarkan bulan dan pegawai terpilih.
                      Tag komponen sementara akan digunakan untuk penghitungan gaji bulanan.
                    </p>
                  </div>
                </div>
              </div>
            </div>

            <!-- ── RIWAYAT KONFIGURASI ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Riwayat Konfigurasi</h2>

              <div class="rounded-2xl bg-white p-6 shadow-2xs">
                <p class="text-xs text-slate-500">
                  belum ada konfigurasi parameter yang pernah disimpan.
                </p>
                <p class="mt-2 text-xs text-teal-500">
                  <a href="#" class="underline text-teal-500">
                    Atur parameter bulanan untuk memulai proses ekstraksi data.
                  </a>
                </p>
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
          {{ isExporting ? 'Mengekstrak parameter...' : '' }}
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