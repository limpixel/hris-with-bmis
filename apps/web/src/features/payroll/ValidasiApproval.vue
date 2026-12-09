<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { LayoutDashboard, Users, Briefcase, CheckCircle, XCircle, Clock, AlertTriangle, Shield, ArrowRight, Menu } from 'lucide-vue-next';

import AppSidebar from '@/components/AppSidebar.vue';

const router = useRouter();

// ── STATE: Daftar Menunggu Approval ──
const approvalList = ref([
  {
    id: 1,
    pegawai: 'Andi Wijaya',
    nip: '12345',
    jenis: 'SPKL',
    gajiPokok: 8500000,
    lembur: 5,
    tanggal: '08 Des 2026',
    status: 'Menunggu',
  },
  {
    id: 2,
    pegawai: 'Budi Santoso',
    nip: '67890',
    jenis: 'SPKL',
    gajiPokok: 12500000,
    lembur: 8,
    tanggal: '07 Des 2026',
    status: 'Menunggu',
  },
  {
    id: 3,
    pegawai: 'Citra Dewi',
    nip: '13579',
    jenis: 'Cuti',
    gajiPokok: 0,
    lembur: 0,
    tanggal: '15 Des 2026',
    status: 'Disetujui',
  },
  {
    id: 4,
    pegawai: 'Dedi Pramana',
    nip: '24680',
    jenis: 'SPKL',
    gajiPokok: 9500000,
    lembur: 3,
    tanggal: '06 Des 2026',
    status: 'Ditolak',
  },
]);

const filteredList = computed(() => approvalList.value);

// ── STATE: Pencarian & Filter ──
const searchQuery = ref('');
const statusFilter = ref('Semua');

// ── STATE: Validasi Satu Data ──
const isDetailOpen = ref(false);
const selectedApproval = ref(null);

// ── TOTAL STATISTIK ──
const totalMenunggu = computed(() =>
  approvalList.value.filter((a) => a.status === 'Menunggu').length
);
const totalDisetujui = computed(() =>
  approvalList.value.filter((a) => a.status === 'Disetujui').length
);
const totalDitolak = computed(() =>
  approvalList.value.filter((a) => a.status === 'Ditolak').length
);

// ── EXPORT STATUS ──
const isExporting = ref(false);

const exportData = () => {
  isExporting.value = true;
  setTimeout(() => {
    isExporting.value = false;
    showToast('Data approval berhasil diekspor');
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
                  Validasi & Approval
                </h1>
                <p class="mt-1 text-xs text-slate-500">
                  Persetujuan admin atas pengajuan cuti, SPKL, dan lembur pegawai
                </p>
              </div>
              <div class="flex items-center gap-3">
                <button @click="exportData" class="flex justify-center items-center rounded-lg border border-line px-4 py-2 text-sm font-medium text-slate-600 hover:bg-surface-subtle transition-colors">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M12 5v14M5 12h14" />
                  </svg>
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

            <!-- ── STATISTIK RINGKASAN ── -->
            <div>
              <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
                <!-- Menunggu -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs" :class="{ 'bg-teal-50': totalMenunggu > 0 }">
                    <div class="text-3xl font-bold text-teal-600">{{ totalMenunggu }}</div>
                    <div class="text-sm text-slate-500 mt-1">Menunggu Approval</div>
                  </div>
                </div>

                <!-- Disetujui -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs" :class="{ 'bg-green-50': totalDisetujui > 0 }">
                    <div class="text-3xl font-bold text-green-600">{{ totalDisetujui }}</div>
                    <div class="text-sm text-slate-500 mt-1">Disetujui</div>
                  </div>
                </div>

                <!-- Ditolak -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs" :class="{ 'bg-rose-50': totalDitolak > 0 }">
                    <div class="text-3xl font-bold text-rose-600">{{ totalDitolak }}</div>
                    <div class="text-sm text-slate-500 mt-1">Ditolak</div>
                  </div>
                </div>

                <!-- Aksi -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs">
                    <div class="text-2xl font-bold text-teal-600">12</div>
                    <div class="text-sm text-slate-500 mt-1">Total Proses</div>
                  </div>
                </div>
              </div>
            </div>

            <!-- ── DAFTAR PENGUJIAN MENUNGGU ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">
                Daftar Pengajuan Menunggu Approval <span class="text-sm text-slate-500">({{ totalMenunggu }})</span>
              </h2>

              <div class="rounded-2xl bg-white overflow-x-auto shadow-2xs">
                <table class="w-full text-sm">
                  <thead>
                    <tr class="border-b border-line">
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">No</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Pegawai</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Jenis</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Gaji Pokok</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Lembur (Jam)</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Tanggal</th>
                      <th class="py-3 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(approval, index) in filteredList" :key="approval.id">
                      <td class="py-3 font-medium text-slate-600">{{ index + 1 }}</td>
                      <td class="py-3 text-slate-700">
                        <div class="flex items-center gap-2">
                          <span class="font-medium">{{ approval.pegawai }}</span>
                          <span class="text-xs text-slate-500"> ({{ approval.nip }})</span>
                        </div>
                      </td>
                      <td class="py-3 text-slate-600">{{ approval.jenis }}</td>
                      <td class="py-3 text-teal-600">Rp {{ approval.gajiPokok.toLocaleString() }}</td>
                      <td class="py-3 text-slate-600">{{ approval.lembur }}</td>
                      <td class="py-3 text-slate-500">{{ approval.tanggal }}</td>
                      <td class="py-3">
                        <span
                          class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-medium"
                          :class="approval.status === 'Disetujui' ? 'bg-green-100 text-green-800' : approval.status === 'Ditolak' ? 'bg-rose-100 text-rose-800' : 'bg-teal-100 text-teal-800'"
                        >
                          {{ approval.status }}
                        </span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <!-- ── AKTIVITAS TERBARU ── -->
            <div>
              <h2 class="text-xl font-bold text-slate-800 mb-4">Aktivitas Terbaru</h2>

              <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
                <!-- Card 1 -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs border-t border-teal-600/60">
                    <div class="flex items-start gap-3">
                      <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-teal-50 text-teal-600">
                        <CheckCircle :size="16" />
                      </div>
                      <div>
                        <p class="font-medium text-slate-700">Andi Wijaya</p>
                        <p class="text-xs text-slate-500">SPKL disetujui</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Card 2 -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs border-t border-rose-400/60">
                    <div class="flex items-start gap-3">
                      <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-rose-50 text-rose-600">
                        <AlertTriangle :size="16" />
                      </div>
                      <div>
                        <p class="font-medium text-slate-700">Budi Santoso</p>
                        <p class="text-xs text-slate-500">SPKL ditolak</p>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Card 3 -->
                <div>
                  <div class="rounded-2xl bg-white p-4 shadow-2xs border-t border-teal-600/60">
                    <div class="flex items-start gap-3">
                      <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-teal-50 text-teal-600">
                        <CheckCircle :size="16" />
                      </div>
                      <div>
                        <p class="font-medium text-slate-700">Citra Dewi</p>
                        <p class="text-xs text-slate-500">Cuti disetujui</p>
                      </div>
                    </div>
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
            Mengekspor data approval...
          </div>
        </Transition>
      </div>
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