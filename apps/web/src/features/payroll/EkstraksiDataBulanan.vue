<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Calendar, Users, Briefcase, CheckCircle, XCircle, ArrowRight, Search, FileText, RefreshCw, TrendingUp, TrendingDown } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: Auto Scheduling ──
const autoScheduling = ref({
  isActive: true,
  executeDate: new Date(),
});

// ── STATE: Filter Otomasi ──
const filterBulan = ref(new Date());
const filterTahun = ref(new Date());

const pegawaiList = ref([
  { id: 1, nama: 'Andi Wijaya', nip: '12345', eselon: 'III', departemen: 'Operasional' },
  { id: 2, nama: 'Budi Santoso', nip: '67890', eselon: 'IV', departemen: 'Keuangan' },
  { id: 3, nama: 'Citra Dewi', nip: '13579', eselon: 'II', departemen: 'HRD' },
  { id: 4, nama: 'Dedi Pramana', nip: '24680', eselon: 'V', departemen: 'Operasional' },
  { id: 5, nama: 'Eka Putri', nip: '35791', eselon: 'III', departemen: 'Kepegawaian' },
]);

const selectedPegawai = ref([]);

// ── TOTAL & STATISTICS ──
const totalPegawai = computed(() => pegawaiList.value.length);
const pegawaiDiproses = computed(() => pegawaiList.value.length);
const pegawaiBelumDiproses = computed(() => 0);

// ── EXPORT STATUS ──
const isExporting = ref(false);

const generateReport = () => {
  isExporting.value = true;
  setTimeout(() => {
    isExporting.value = false;
    showToast('Rekapitulasi gaji bulanan berhasil diunduh (.xlsx)');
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
                  Ekstraksi Data Bulanan
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Penjadwalan otomatis/manual dan pengambilan data gaji pegawai per periode
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="generateReport" :disabled="isExporting" class="flex justify-center items-center rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M12 5v14M5 12h14" />
                  </svg>
                  {{ isExporting ? 'Mengunduh...' : 'Unduh Rekap Bulanan' }}
                </button>
                <button @click="router.push('/')" class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  Kembali ke Dashboard
                </button>
              </div>
            </div>
          </header>

          <!-- Content -->
          <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">

            <!-- ── SETJAD AUTO SCHEDULING ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-6">Set Jadwal Auto Scheduling</h2>

              <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-medium text-slate-700 mb-2">
                      Jadwal Auto Aktif
                    </label>
                    <div class="flex items-center gap-2">
                      <label
                        class="flex items-center gap-2 rounded bg-teal-50 px-3 py-1.5 cursor-pointer hover:bg-teal-100 transition-colors"
                      >
                        <input type="radio" v-model="autoScheduling.isActive" value="true" class="rounded-w" />
                        <span>Ya, jalankan otomatis</span>
                      </label>
                      <label
                        class="flex items-center gap-2 rounded bg-slate-200 px-3 py-1.5 cursor-pointer hover:bg-slate-100 transition-colors"
                      >
                        <input type="radio" v-model="autoScheduling.isActive" value="false" class="rounded-w" />
                        <span>Tidak, manual</span>
                      </label>
                    </div>
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-slate-700 mb-2">
                      Tanggal Eksekusi
                    </label>
                    <input
                      type="date"
                      v-model="autoScheduling.executeDate"
                      class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors"
                    />
                  </div>
                </div>

                <div class="mt-4 pt-4 border-t border-slate-100">
                  <p class="text-xs text-slate-500">
                    <strong>Catatan:</strong> Sistem akan otomatis mengekstraksi data gaji pegawai sesuai jadwal di atas setiap bulannya.
                  </p>
                </div>

                <div class="mt-6 flex justify-end gap-3">
                  <button
                    type="button"
                    @click="showToast('Set jadwal auto scheduling disimpan')"
                    class="flex justify-center items-center rounded-lg bg-[#0084c4] px-4 py-2 text-sm font-medium text-white hover:bg-[#006fa3] transition-colors"
                  >
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M12 5v14M5 12h14" />
                    </svg>
                    Simpan Setjaden
                  </button>
                  <button
                    type="button"
                    class="rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors"
                  >
                    Batal
                  </button>
                </div>
              </div>
            </div>

            <!-- ── FILTER & PROSES EKSTRAKSI ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-6">Filter & Proses Ekstraksi</h2>

              <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
                <!-- Filter Bulan -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Filter Bulan</h3>
                    <div class="space-y-3">
                      <div>
                        <label class="block text-sm font-medium text-slate-700 mb-2">
                          Bulan
                        </label>
                        <select class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors">
                          <option value="1">Januari</option>
                          <option value="2">Februari</option>
                          <option value="3">Maret</option>
                          <option value="4">April</option>
                          <option value="5">Mei</option>
                          <option value="6">Juni</option>
                          <option value="7">Juli</option>
                          <option value="8">Agustus</option>
                          <option value="9">September</option>
                          <option value="10">Oktober</option>
                          <option value="11">November</option>
                          <option value="12">Desember</option>
                        </select>
                      </div>

                      <div>
                        <label class="block text-sm font-medium text-slate-700 mb-2">
                          Tahun
                        </label>
                        <select class="w-full rounded-lg border border-line px-4 py-3 text-base focus:border-teal-500 focus:outline-none transition-colors">
                          <option value="2024">2024</option>
                          <option value="2025">2025</option>
                          <option value="2026">2026</option>
                        </select>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Pilih Pegawai -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Pegawai Terpilih</h3>
                    <div class="space-y-3">
                      <div v-for="(pegawai, index) in pegawaiList" :key="pegawai.id" class="flex items-center justify-between py-2 border-b border-line last:border-0">
                        <div class="flex items-center gap-3">
                          <input
                            type="checkbox"
                            :id="`pegawai-${index}`"
                            v-model="selectedPegawai"
                            :value="pegawai.id"
                            class="rounded-w-2 h-4 w-4 cursor-pointer"
                          />
                          <div>
                            <span class="font-medium text-slate-700">{{ pegawai.nama }}</span>
                            <span class="text-xs text-slate-500"> ({{ pegawai.nip }})</span>
                          </div>
                        </div>
                        <span class="text-xs text-teal-500">{{ pegawai.departemen }}</span>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Tombol Proses -->
                <div>
                  <div class="rounded-2xl bg-white border-t border-teal-600/60 p-6 shadow-2xs">
                    <h3 class="text-sm font-bold uppercase tracking-wider text-slate-400 mb-4">Proses Ekstraksi</h3>

                    <p class="text-sm text-slate-500 mb-4">
                      Memilih {{ selectedPegawai.length }} dari {{ totalPegawai }} pegawai
                    </p>

                    <button
                      type="button"
                      @click="showToast('Proses ekstraksi data dimulai untuk ' + selectedPegawai.length + ' pegawai')"
                      class="w-full flex justify-center items-center rounded-lg bg-[#0084c4] px-4 py-3 text-sm font-medium text-white hover:bg-[#006fa3] transition-colors"
                    >
                      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <path d="M12 5v14M5 12h14" />
                      </svg>
                      Ekstraksi Data
                    </button>

                    <div class="mt-4 pt-4 border-t border-slate-100">
                      <p class="text-xs text-slate-500">
                        <strong>Proses akan menyimpan:</strong>
                      </p>
                      <ul class="list-disc list-inside text-xs text-slate-500">
                        <li>Gaji pokok per pegawai</li>
                        <li>Tunjangan dan potongan</li>
                        <li>Data iuran BPJS</li>
                        <li>Perhitungan PTKP</li>
                        <li>Hasil bisa diekspor ke Excel</li>
                      </ul>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- ── RIWAYAT PROSES TERAKHIR ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-6">Riwayat Proses Terakhir</h2>

              <div class="rounded-2xl bg-white p-6 shadow-2xs">
                <p class="text-xs text-slate-500">
                  Tidak ada proses ekstraksi yang pernah dijalankan.
                </p>
                <p class="mt-2 text-xs text-teal-500">
                  <a href="#" class="underline text-teal-500">Atur jadwal auto scheduling</a>
                  untuk memulai proses ekstraksi data bulanan.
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
          {{ isExporting ? 'Mengekstrak data...' : '' }}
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