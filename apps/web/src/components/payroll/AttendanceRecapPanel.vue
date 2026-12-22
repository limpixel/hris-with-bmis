<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { CalendarCheck, RefreshCw, Search } from 'lucide-vue-next';
import { z } from 'zod';
import { getJson } from '../../http/client';

const rowSchema = z.object({
  employee_id: z.string(),
  employee_name: z.string().nullable().optional(),
  employee_number: z.string().nullable().optional(),
  period: z.string(),
  on_time: z.number(),
  late: z.number(),
  absent: z.number(),
  permitted: z.number(),
  leave: z.number(),
  late_minutes: z.number(),
  early_leave_minutes: z.number(),
  work_duration_minutes: z.number(),
});

type RecapRow = z.infer<typeof rowSchema>;

const now = new Date();
const period = ref(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`);
const rows = ref<RecapRow[]>([]);
const loading = ref(false);
const error = ref('');
const search = ref('');

async function load() {
  if (!/^\d{4}-\d{2}$/.test(period.value)) {
    error.value = 'Format periode harus YYYY-MM';
    return;
  }
  loading.value = true;
  error.value = '';
  try {
    const result = await getJson(
      `/bmis/attendance-recap?period=${encodeURIComponent(period.value)}`,
      z.object({ period: z.string(), data: z.array(rowSchema).nullable() }),
    );
    if (!result.ok) {
      error.value = result.error.message || 'Gagal memuat rekap kehadiran';
      rows.value = [];
      return;
    }
    rows.value = result.data.data ?? [];
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : 'Gagal memuat rekap kehadiran';
  } finally {
    loading.value = false;
  }
}

onMounted(load);

const employeeLabel = (row: RecapRow) => row.employee_name || '-';
const employeeNumber = (row: RecapRow) => row.employee_number || '-';

const filteredRows = () => {
  const q = search.value.trim().toLowerCase();
  return q
    ? rows.value.filter(
        (row) =>
          employeeLabel(row).toLowerCase().includes(q) ||
          employeeNumber(row).toLowerCase().includes(q),
      )
    : rows.value;
};
</script>

<template>
  <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
    <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-[#0058BE]">
          <CalendarCheck :size="18" />
        </div>
        <div>
          <div class="flex items-center gap-2">
            <h2 class="text-sm font-bold text-slate-800">Rekap Kehadiran Bulanan</h2>
            <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
              {{ rows.length }} Pegawai
            </span>
          </div>
          <p class="text-xs text-slate-400 mt-0.5">Rekap jumlah kehadiran dan menit keterlambatan per pegawai.</p>
        </div>
      </div>
      <button
        type="button"
        class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-[#0058BE] hover:bg-[#004ba3] text-white text-xs font-bold transition-colors cursor-pointer"
        @click="load"
      >
        <RefreshCw :size="13" :class="loading ? 'animate-spin' : ''" />
        <span>Refresh</span>
      </button>
    </div>

    <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center gap-3">
      <div class="relative min-w-[220px] max-w-xs flex-1">
        <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
        <input
          v-model="search"
          type="text"
          aria-label="Cari nama atau NIP pegawai"
          placeholder="Cari nama atau NIP pegawai..."
          class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]"
        />
      </div>
      <div class="flex items-center gap-2">
        <label for="recap-period" class="text-xs font-bold text-slate-700">Periode</label>
        <input
          id="recap-period"
          v-model="period"
          type="month"
          class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]"
          @change="load"
        />
      </div>
    </div>

    <div v-if="error" role="alert" class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-medium text-rose-700">
      {{ error }}
    </div>

    <div v-else class="overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse">
        <thead>
          <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
            <th class="px-5 py-3">Pegawai</th>
            <th class="px-5 py-3">Periode</th>
            <th class="px-5 py-3">On Time</th>
            <th class="px-5 py-3">Terlambat</th>
            <th class="px-5 py-3">Absen</th>
            <th class="px-5 py-3">Izin</th>
            <th class="px-5 py-3">Cuti</th>
            <th class="px-5 py-3">Menit Terlambat</th>
            <th class="px-5 py-3">Durasi Kerja</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-if="loading">
            <td colspan="9" class="px-5 py-8 text-center text-slate-400">Memuat rekap...</td>
          </tr>
          <template v-else>
            <tr v-for="row in filteredRows()" :key="row.employee_id" class="hover:bg-slate-50/80">
              <td class="px-5 py-3.5 text-slate-800">
                <div class="font-semibold">{{ employeeLabel(row) }}</div>
                <div class="text-[11px] text-slate-400 font-mono">{{ employeeNumber(row) }}</div>
              </td>
              <td class="px-5 py-3.5 text-slate-700">{{ row.period }}</td>
              <td class="px-5 py-3.5 text-emerald-700 font-semibold">{{ row.on_time }}</td>
              <td class="px-5 py-3.5 text-amber-700 font-semibold">{{ row.late }}</td>
              <td class="px-5 py-3.5 text-rose-700 font-semibold">{{ row.absent }}</td>
              <td class="px-5 py-3.5 text-slate-700">{{ row.permitted }}</td>
              <td class="px-5 py-3.5 text-slate-700">{{ row.leave }}</td>
              <td class="px-5 py-3.5 text-slate-700">{{ row.late_minutes }}</td>
              <td class="px-5 py-3.5 text-slate-700">{{ row.work_duration_minutes }}</td>
            </tr>
            <tr v-if="rows.length === 0">
              <td colspan="9" class="px-5 py-8 text-center text-slate-400">Belum ada rekap untuk periode ini.</td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>
  </div>
</template>
