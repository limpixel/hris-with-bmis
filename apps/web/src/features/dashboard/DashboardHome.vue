<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { Download, UserCheck, Briefcase, MapPin, CalendarDays, Clock, Users, AlertTriangle, Plus, ArrowRight } from 'lucide-vue-next';
import AppSidebar from '@/components/AppSidebar.vue';
const router = useRouter();

// ── ATTENDANCE METRICS (placeholder data) ──
const totalEmployees = computed(() => 1247);
const onTimeCount = computed(() => 934);
const lateCount = computed(() => 142);
const absentCount = computed(() => 71);
const totalHadir = computed(() => onTimeCount.value + lateCount.value);

const attendancePercentage = computed(() => {
  if (totalEmployees.value === 0) return '0.0';
  return ((totalHadir.value / totalEmployees.value) * 100).toFixed(1);
});

// Geofence Anomaly Detection (placeholder)
const anomaliCount = computed(() => 3);

// ── LEAVE METRICS (placeholder data) ──
const pendingLeaveCount = computed(() => 5);

// ── OVERTIME METRICS (placeholder data) ──
const pendingOvertimeCount = computed(() => 2);
const approvedOvertimeHours = computed(() => 12);
const overtimePercentage = computed(() => Math.min(100, Math.round((approvedOvertimeHours.value / 18) * 100)));

// ── ROSTER METRICS (placeholder data) ──
const pendingSwapCount = computed(() => 1);

// ── TOTAL PENDING APPROVALS ──
const totalPendingApprovals = computed(
  () => pendingLeaveCount.value + pendingOvertimeCount.value + pendingSwapCount.value
);

// ── RECENT ACTIVITY (placeholder data) ──
const recentActivity = ref([
  {
    initials: 'BR',
    name: 'Budi Raharjo',
    employeeId: 'EMP-1004',
    type: 'Cuti Tahunan',
    date: '05 Des 2026',
    status: 'Disetujui' as const,
    avatarClass: 'bg-blue-100 text-blue-600',
  },
  {
    initials: 'SR',
    name: 'Siti Rahmawati',
    employeeId: 'EMP-1009',
    type: 'Izin Sakit',
    date: '28 Nov 2026',
    status: 'Menunggu' as const,
    avatarClass: 'bg-amber-100 text-amber-700',
  },
]);

const statusBadgeClass = (status: string) =>
  status === 'Disetujui' ? 'bg-green-100 text-green-800' : 'bg-rose-100 text-rose-800';

// ── TOAST NOTIFICATION ──
const isToastVisible = ref(false);
const toastMessage = ref('');
const showToast = (msg: string) => {
  toastMessage.value = msg;
  isToastVisible.value = true;
  setTimeout(() => {
    isToastVisible.value = false;
  }, 3500);
};

// ── EXPORT LAPORAN ──
const isExporting = ref(false);
const handleExport = () => {
  isExporting.value = true;
  setTimeout(() => {
    isExporting.value = false;
    showToast('Laporan Rekapitulasi Operasional Harian berhasil diunduh (.xlsx)');
  }, 600);
};

// ── OTORISASI SPKL & TUKAR SHIFT ──
const handleApproveSPKL = () => {
  isDetailModalOpen.value = false;
  showToast('SPKL atas nama Dedi Pratama berhasil disetujui.');
};
const handleApproveSwap = () => {
  isDetailModalOpen.value = false;
  showToast('Permohonan tukar shift berhasil disetujui.');
};

// ── MODAL DETAIL PERSETUJUAN ──
const isDetailModalOpen = ref(false);

// ── MODAL ENTRI PRESENSI MANUAL ──
const isManualPresensiOpen = ref(false);
const manualForm = ref({
  employeeId: 'EMP-1002 — Asep Supriadi',
  checkIn: '08:00',
  checkOut: '17:00',
  status: 'ON_TIME',
  notes: 'Penugasan khusus di Ruang Kontrol ME',
});

const submitManualPresensi = () => {
  isManualPresensiOpen.value = false;
  showToast('Entri presensi manual berhasil dicatat ke sistem.');
};

// ── NAVIGASI MODUL ──
const goTo = (path: string) => router.push(path);
</script>

<template>
  <div class="flex h-screen max-w-full overflow-hidden bg-page">
    <!-- Sidebar -->
    <AppSidebar />

    <!-- Main Content -->
    <div class="ml-64 flex min-h-0 min-w-0 flex-1 flex-col">
      <!-- Top AppBar (tetap, tidak ikut scroll) -->
      <header class="shrink-0 border-b border-line px-6 py-5">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="min-w-0">
            <h1 class="text-2xl font-bold tracking-tight text-[#171C1F]">Dashboard Operasional</h1>
            <p class="mt-1 text-xs text-slate-500">
              Pusat kendali operasional untuk memantau kehadiran, kesiapan shift, persetujuan, dan aktivitas kerja.
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <button
              type="button"
              :disabled="isExporting"
              @click="handleExport"
              class="inline-flex items-center gap-1.5 rounded-lg border border-line px-3 py-2 text-xs font-semibold text-slate-600 transition-colors hover:bg-surface-subtle disabled:cursor-not-allowed disabled:opacity-60"
            >
              <Download :size="14" />
              {{ isExporting ? 'Mengunduh...' : 'Unduh Laporan' }}
            </button>
            <button
              type="button"
              @click="isManualPresensiOpen = true"
              class="inline-flex items-center gap-1.5 rounded-lg bg-[#0084c4] px-3 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#006fa3]"
            >
              <Plus :size="14" />
              Entri Presensi Manual
            </button>
          </div>
        </div>
      </header>

      <!-- Area konten yang bisa discroll -->
      <div class="min-h-0 flex-1 space-y-6 overflow-y-auto px-6 py-6">
        <!-- ── TOP 4 KPI STAT CARDS ── -->
        <div class="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-4">
          <!-- Card 1: Tingkat Kehadiran Real Time -->
          <div class="flex flex-col justify-between rounded-2xl border-t border-teal-600/60 bg-white p-4 shadow-2xs">
            <div class="flex items-start justify-between">
              <div>
                <span class="block text-[10px] font-bold uppercase tracking-wider text-slate-400">
                  Tingkat Kehadiran
                </span>
                <div class="mt-1 flex items-baseline gap-1.5">
                  <span class="text-2xl font-black tracking-tight text-slate-800">{{ attendancePercentage }}%</span>
                  <span class="inline-flex items-center text-xs font-bold text-teal-600">&uarr; +1.8%</span>
                </div>
              </div>
              <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-teal-50 text-teal-600">
                <UserCheck :size="16" />
              </div>
            </div>
            <div class="mt-2 flex items-center justify-between border-t border-slate-100 pt-2.5 text-[11px]">
              <span class="text-slate-400">{{ absentCount }} Belum Absen / Cuti</span>
              <span class="font-bold text-teal-700">{{ totalHadir }} / {{ totalEmployees }} Hadir</span>
            </div>
          </div>

          <!-- Card 2: Persetujuan Segera (klik untuk detail) -->
          <button
            type="button"
            @click="isDetailModalOpen = true"
            class="flex flex-col justify-between rounded-2xl bg-white p-4 text-left shadow-2xs transition-shadow hover:shadow-md"
          >
            <div class="flex items-start justify-between">
              <div>
                <span class="block text-[10px] font-bold uppercase tracking-wider text-slate-400">
                  Persetujuan Segera
                </span>
                <div class="mt-1 flex items-baseline gap-1.5">
                  <span class="text-2xl font-black tracking-tight text-slate-800">{{ totalPendingApprovals }}</span>
                  <span class="text-xs font-bold text-teal-600">Permohonan</span>
                </div>
              </div>
              <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-teal-50 text-teal-600">
                <Briefcase :size="16" />
              </div>
            </div>
            <div class="mt-2 flex items-center justify-between border-t border-slate-100 pt-2.5 text-[11px]">
              <span class="text-slate-500">
                {{ pendingLeaveCount }} Cuti &bull; {{ pendingOvertimeCount }} SPKL &bull; {{ pendingSwapCount }} Tukar
              </span>
              <span class="font-bold text-teal-700">
                {{ totalPendingApprovals > 0 ? 'Pending' : 'Lengkap' }}
              </span>
            </div>
          </button>

          <!-- Card 3: Anomali & Geofence GPS -->
          <div class="flex flex-col justify-between rounded-2xl bg-white p-4 shadow-2xs">
            <div class="flex items-start justify-between">
              <div>
                <span class="block text-[10px] font-bold uppercase tracking-wider text-slate-400">
                  Anomali &amp; Geofence GPS
                </span>
                <div class="mt-1 flex items-baseline gap-1.5">
                  <span class="text-2xl font-black tracking-tight text-slate-800">{{ anomaliCount }}</span>
                  <span class="text-xs font-bold text-teal-600">Kasus Aktif</span>
                </div>
              </div>
              <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-teal-50 text-teal-600">
                <MapPin :size="16" />
              </div>
            </div>
            <div class="mt-2 flex items-center justify-between border-t border-slate-100 pt-2.5 text-[11px]">
              <span class="max-w-[190px] truncate text-slate-400">
                {{ anomaliCount > 0 ? 'Andi Wijaya di luar batas' : 'Seluruh personil dalam radius aman' }}
              </span>
              <span
                v-if="anomaliCount > 0"
                class="inline-flex items-center gap-1 font-bold text-rose-600"
              >
                <AlertTriangle :size="11" />
                Out-of-bound
              </span>
              <span v-else class="font-bold text-teal-600">Terverifikasi</span>
            </div>
          </div>

          <!-- Card 4: Regulasi Lembur -->
          <div class="flex flex-col justify-between rounded-2xl bg-white p-4 shadow-2xs">
            <div class="flex items-center justify-between">
              <div>
                <span class="block text-[10px] font-bold uppercase tracking-wider text-slate-400">
                  Batas Regulasi
                </span>
                <span class="text-[10px] font-normal text-slate-400">PP 35/2021</span>
              </div>
              <span class="inline-flex items-center gap-1.5 rounded-full border border-teal-100 bg-teal-50 px-2.5 py-0.5 text-[10px] font-bold text-teal-600">
                {{ overtimePercentage }}% / 18 Jam Mingguan
              </span>
            </div>
            <div class="mt-2 flex items-center justify-between border-t border-slate-100 pt-2.5 text-[11px]">
              <span class="text-slate-700">Jam lembur divisi operasional saat ini {{ overtimePercentage }}% dari kuota mingguan.</span>
              <span class="shrink-0 font-bold text-teal-600">Sisa: {{ 18 - approvedOvertimeHours }} Jam</span>
            </div>
          </div>
        </div>

        <!-- ── QUICK ACTIONS ── -->
        <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
          <!-- Cuti -->
          <button
            type="button"
            @click="goTo('/cuti')"
            class="group flex items-center justify-between rounded-card border border-line p-6 text-left transition-colors hover:bg-surface-subtle"
          >
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-amber-100 text-amber-700">
                <CalendarDays :size="16" />
              </div>
              <div>
                <h2 class="text-sm font-bold leading-tight text-slate-800">Manajemen Cuti</h2>
                <span class="block text-[11px] text-slate-400">Izin, Sakit, &amp; Cuti Tahunan</span>
              </div>
            </div>
            <ArrowRight :size="16" class="shrink-0 text-slate-300 transition-colors group-hover:text-teal-600" />
          </button>

          <!-- Lembur -->
          <button
            type="button"
            @click="goTo('/lembur')"
            class="group flex items-center justify-between rounded-card border border-line p-6 text-left transition-colors hover:bg-surface-subtle"
          >
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-blue-100 text-blue-700">
                <Clock :size="16" />
              </div>
              <div>
                <h2 class="text-sm font-bold leading-tight text-slate-800">Manajemen Lembur</h2>
                <span class="block text-[11px] text-slate-400">Kepatuhan Regulasi &amp; Rekap SPKL</span>
              </div>
            </div>
            <ArrowRight :size="16" class="shrink-0 text-slate-300 transition-colors group-hover:text-teal-600" />
          </button>

          <!-- Data Karyawan -->
          <button
            type="button"
            @click="goTo('/karyawan')"
            class="group flex items-center justify-between rounded-card border border-line p-6 text-left transition-colors hover:bg-surface-subtle"
          >
            <div class="flex items-center gap-3">
              <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-emerald-100 text-emerald-700">
                <Users :size="16" />
              </div>
              <div>
                <h2 class="text-sm font-bold leading-tight text-slate-800">Data Karyawan</h2>
                <span class="block text-[11px] text-slate-400">Lihat dan kelola data pegawai</span>
              </div>
            </div>
            <ArrowRight :size="16" class="shrink-0 text-slate-300 transition-colors group-hover:text-teal-600" />
          </button>
        </div>

        <!-- ── RECENT ACTIVITY ── -->
        <div class="rounded-card border border-line p-6 shadow-card">
          <h2 class="mb-4 text-sm font-medium text-ink-heading">Aktivitas Terbaru</h2>

          <table class="w-full border-collapse text-left">
            <thead>
              <tr class="border-b border-line">
                <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Nama</th>
                <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Jenis</th>
                <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Tanggal</th>
                <th class="py-2 text-[11px] font-semibold uppercase tracking-wide text-slate-400">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line">
              <tr v-for="item in recentActivity" :key="item.employeeId" class="hover:bg-surface-subtle">
                <td class="py-2.5">
                  <div class="flex items-center gap-2.5">
                    <div
                      class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-xs font-bold"
                      :class="item.avatarClass"
                    >
                      {{ item.initials }}
                    </div>
                    <div class="min-w-0">
                      <span class="block truncate text-sm text-slate-800">{{ item.name }}</span>
                      <span class="block text-xs text-slate-500">{{ item.employeeId }}</span>
                    </div>
                  </div>
                </td>
                <td class="py-2.5 text-xs font-medium text-slate-600">{{ item.type }}</td>
                <td class="py-2.5 text-xs text-slate-500">{{ item.date }}</td>
                <td class="py-2.5">
                  <span
                    class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[10px] font-medium"
                    :class="statusBadgeClass(item.status)"
                  >
                    {{ item.status }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- ── TOAST NOTIFICATION ── -->
    <Transition name="fade">
      <div
        v-if="isToastVisible"
        class="fixed bottom-6 right-6 z-50 max-w-sm rounded-lg bg-slate-800 px-4 py-3 text-sm text-white shadow-lg"
      >
        {{ toastMessage }}
      </div>
    </Transition>

    <!-- ── MODAL: ENTRI PRESENSI MANUAL ── -->
    <Transition name="fade">
      <div
        v-if="isManualPresensiOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 px-4"
        @click.self="isManualPresensiOpen = false"
      >
        <div class="w-full max-w-md rounded-card bg-white p-6 shadow-card">
          <h2 class="text-sm font-bold text-slate-800">Entri Presensi Manual</h2>
          <p class="mt-1 text-xs text-slate-500">Gunakan untuk mencatat kehadiran yang tidak tercatat otomatis.</p>

          <div class="mt-4 space-y-3">
            <label class="block">
              <span class="mb-1 block text-xs font-medium text-slate-600">Pegawai</span>
              <input
                v-model="manualForm.employeeId"
                type="text"
                class="w-full rounded-lg border border-line px-3 py-2 text-sm focus:border-teal-500 focus:outline-none"
              />
            </label>
            <div class="grid grid-cols-2 gap-3">
              <label class="block">
                <span class="mb-1 block text-xs font-medium text-slate-600">Jam Masuk</span>
                <input
                  v-model="manualForm.checkIn"
                  type="time"
                  class="w-full rounded-lg border border-line px-3 py-2 text-sm focus:border-teal-500 focus:outline-none"
                />
              </label>
              <label class="block">
                <span class="mb-1 block text-xs font-medium text-slate-600">Jam Keluar</span>
                <input
                  v-model="manualForm.checkOut"
                  type="time"
                  class="w-full rounded-lg border border-line px-3 py-2 text-sm focus:border-teal-500 focus:outline-none"
                />
              </label>
            </div>
            <label class="block">
              <span class="mb-1 block text-xs font-medium text-slate-600">Status</span>
              <select
                v-model="manualForm.status"
                class="w-full rounded-lg border border-line px-3 py-2 text-sm focus:border-teal-500 focus:outline-none"
              >
                <option value="ON_TIME">Tepat Waktu</option>
                <option value="LATE">Terlambat</option>
                <option value="PERMITTED">Izin</option>
              </select>
            </label>
            <label class="block">
              <span class="mb-1 block text-xs font-medium text-slate-600">Catatan</span>
              <textarea
                v-model="manualForm.notes"
                rows="2"
                class="w-full rounded-lg border border-line px-3 py-2 text-sm focus:border-teal-500 focus:outline-none"
              />
            </label>
          </div>

          <div class="mt-5 flex justify-end gap-2">
            <button
              type="button"
              @click="isManualPresensiOpen = false"
              class="rounded-lg border border-line px-3 py-2 text-xs font-semibold text-slate-600 hover:bg-surface-subtle"
            >
              Batal
            </button>
            <button
              type="button"
              @click="submitManualPresensi"
              class="rounded-lg bg-[#0084c4] px-3 py-2 text-xs font-semibold text-white hover:bg-[#006fa3]"
            >
              Simpan
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- ── MODAL: DETAIL PERSETUJUAN ── -->
    <Transition name="fade">
      <div
        v-if="isDetailModalOpen"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 px-4"
        @click.self="isDetailModalOpen = false"
      >
        <div class="w-full max-w-md rounded-card bg-white p-6 shadow-card">
          <h2 class="text-sm font-bold text-slate-800">Detail Persetujuan</h2>
          <p class="mt-1 text-xs text-slate-500">
            {{ pendingLeaveCount }} pengajuan cuti menunggu di modul Manajemen Cuti.
          </p>

          <div class="mt-4 space-y-2">
            <div class="flex items-center justify-between rounded-lg border border-line p-3">
              <div>
                <span class="block text-sm font-medium text-slate-800">SPKL &bull; Dedi Pratama</span>
                <span class="block text-xs text-slate-500">3 jam lembur, 08 Des 2026</span>
              </div>
              <button
                type="button"
                @click="handleApproveSPKL"
                class="rounded-lg bg-teal-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-teal-700"
              >
                Setujui
              </button>
            </div>
            <div class="flex items-center justify-between rounded-lg border border-line p-3">
              <div>
                <span class="block text-sm font-medium text-slate-800">Tukar Shift</span>
                <span class="block text-xs text-slate-500">Rina Marlina &harr; Fajar Nugroho, 10 Des 2026</span>
              </div>
              <button
                type="button"
                @click="handleApproveSwap"
                class="rounded-lg bg-teal-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-teal-700"
              >
                Setujui
              </button>
            </div>
          </div>

          <div class="mt-5 flex justify-end">
            <button
              type="button"
              @click="isDetailModalOpen = false"
              class="rounded-lg border border-line px-3 py-2 text-xs font-semibold text-slate-600 hover:bg-surface-subtle"
            >
              Tutup
            </button>
          </div>
        </div>
      </div>
    </Transition>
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