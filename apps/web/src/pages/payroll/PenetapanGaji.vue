<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import {
  Wallet,
  PlusCircle,
  Search,
  ChevronLeft,
  ChevronRight,
  Pencil,
  Clock,
} from 'lucide-vue-next';
import { usePayrollAssignmentStore } from '../../composables/usePayrollAssignmentStore';
import { useToast } from '../../composables/useToast';
import ConfirmDialog from '../../components/payroll/ConfirmDialog.vue';
import { listCrudRows, toCrudOptions, type CrudOption } from '../../services/genericCrud';
import type { PayrollAssignment } from '../../types/payroll';

const router = useRouter();
const { items, loading, load } = usePayrollAssignmentStore();
const { showToast } = useToast();

const searchQuery = ref('');
const currentPage = ref(1);
const perPage = 10;

const employeeOptions = ref<CrudOption[]>([]);
const employeeLabels = computed(
  () => new Map(employeeOptions.value.map((option) => [option.value, option.label])),
);
const employeeLabel = (employeeId: string) => employeeLabels.value.get(employeeId) ?? '-';

const approvalStatusLabels: Record<string, string> = {
  PENDING: 'Belum Disetujui',
  APPROVED: 'Disetujui',
  REJECTED: 'Ditolak',
};

async function loadEmployees() {
  try {
    employeeOptions.value = toCrudOptions(await listCrudRows('/master/employees'));
  } catch (e: any) {
    showToast(e.message || 'Gagal memuat daftar pegawai.', 'error');
  }
}

onMounted(() => {
  load();
  loadEmployees();
});

const filteredList = computed(() => {
  const q = searchQuery.value.toLowerCase().trim();
  return (items.value || []).filter((item) => {
    const matchSearch =
      !q ||
      employeeLabel(item.employeeId).toLowerCase().includes(q) ||
      (item.sourceReference ?? '').toLowerCase().includes(q);
    return matchSearch;
  });
});

const totalPages = computed(() => Math.ceil(filteredList.value.length / perPage) || 1);

const paginatedList = computed(() => {
  const start = (currentPage.value - 1) * perPage;
  return filteredList.value.slice(start, start + perPage);
});

watch(searchQuery, () => {
  currentPage.value = 1;
});

const formatCurrency = (value: number | null) => {
  if (value === null) return '-';
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
  }).format(value);
};
</script>

<template>
  <div class="space-y-6">
    <!-- Breadcrumb & Page Header -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
          <router-link to="/payroll/komponen" class="hover:text-bmis-primary transition-colors">Payroll</router-link>
          <span class="text-slate-300">&gt;</span>
          <span class="text-bmis-primary font-semibold">Penetapan Gaji Pegawai</span>
        </nav>
        <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Penetapan Gaji Pegawai</h1>
        <p class="text-slate-500 text-xs mb-0">
          Tetapkan gaji pokok, tarif harian/jam, dan periode berlaku bagi setiap karyawan.
        </p>
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          @click="router.push('/payroll/penetapan/tambah')"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-[#0058BE] hover:bg-[#004ba3] text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
        >
          <PlusCircle :size="14" />
          <span>Tambah Penetapan</span>
        </button>
      </div>
    </div>

    <!-- Main Table Card -->
    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <!-- Card Header -->
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3 bg-white">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-[#0058BE]">
            <Wallet :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Penetapan Gaji</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ items.length }} Penetapan Terkonfigurasi
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Gaji pokok dan tarif per karyawan yang akan digunakan perhitungan payroll.</p>
          </div>
        </div>

        <div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-blue-50 text-[#0058BE] border border-blue-200">
          <Clock :size="13" />
          <span>Berlaku per Periode Efektif</span>
        </div>
      </div>

      <!-- Toolbar: Search, Filter, Counter -->
      <div class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-3 flex-1">
          <!-- Search Input -->
          <div class="relative min-w-[240px] max-w-sm flex-1">
            <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Cari nama pegawai, NIP, atau referensi..."
              class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE] transition-colors"
            />
          </div>
        </div>

        <span class="text-xs text-slate-500 font-medium">
          Menampilkan {{ paginatedList.length }} dari {{ filteredList.length }} entri
        </span>
      </div>

      <!-- Table -->
      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
              <th class="px-5 py-3">KARYAWAN</th>
              <th class="px-5 py-3">GAJI POKOK</th>
              <th class="px-5 py-3">TARIF HARIAN</th>
              <th class="px-5 py-3">TARIF JAM</th>
              <th class="px-5 py-3">BERLAKU DARI</th>
              <th class="px-5 py-3">BERLAKU SAMPAI</th>
              <th class="px-5 py-3">STATUS</th>
              <th class="px-5 py-3 text-right w-24">AKSI</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="8" class="px-5 py-8 text-center text-slate-400">
                Memuat data penetapan gaji pegawai...
              </td>
            </tr>

            <tr
              v-else
              v-for="item in paginatedList"
              :key="item.id"
              class="hover:bg-slate-50/80 transition-colors"
            >
              <td class="px-5 py-3.5 font-medium text-slate-900">
                {{ employeeLabel(item.employeeId) }}
                <span
                  v-if="item.sourceReference"
                  class="block text-[10px] text-slate-400 mt-0.5"
                >
                  {{ item.sourceReference ?? '' }}
                </span>
              </td>
              <td class="px-5 py-3.5 font-mono text-slate-800">
                {{ formatCurrency(item.baseSalary) }}
              </td>
              <td class="px-5 py-3.5 font-mono text-slate-600">
                {{ item.dailyRate !== null ? formatCurrency(item.dailyRate) : '-' }}
              </td>
              <td class="px-5 py-3.5 font-mono text-slate-600">
                {{ item.hourlyRate !== null ? formatCurrency(item.hourlyRate) : '-' }}
              </td>
              <td class="px-5 py-3.5 text-slate-600">
                {{ item.effectiveFrom }}
              </td>
              <td class="px-5 py-3.5 text-slate-600">
                {{ item.effectiveTo || '-' }}
              </td>
              <td class="px-5 py-3.5">
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-semibold border"
                  :class="
                    item.assignmentStatus === 'INACTIVE'
                      ? 'bg-slate-100 text-slate-600 border-slate-200'
                      : 'bg-emerald-50 text-emerald-700 border-emerald-200'
                  "
                >
                  {{ item.assignmentStatus === 'INACTIVE' ? 'Nonaktif' : 'Aktif' }}
                </span>
                <span class="block text-[10px] text-slate-400 mt-0.5">
                  {{ approvalStatusLabels[item.approvalStatus ?? 'PENDING'] ?? '-' }}
                </span>
              </td>
              <td class="px-5 py-3.5 text-right whitespace-nowrap">
                <div class="flex items-center justify-end gap-1">
                  <button
                    type="button"
                    @click="router.push(`/payroll/penetapan/${item.id}/ubah`)"
                    class="p-1.5 text-slate-400 hover:text-slate-600 rounded-lg hover:bg-slate-100 transition-colors cursor-pointer"
                    :aria-label="`Ubah Penetapan Gaji ${employeeLabel(item.employeeId)}`"
                  >
                    <Pencil :size="15" />
                  </button>
                </div>
              </td>
            </tr>

            <tr v-if="!loading && paginatedList.length === 0">
              <td colspan="8" class="px-5 py-8 text-center text-slate-400">
                Tidak ada data penetapan gaji yang sesuai dengan filter.
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination Footer -->
      <div class="px-5 py-3.5 border-t border-slate-100 bg-white flex items-center justify-between text-xs text-slate-500">
        <span>Halaman {{ currentPage }} dari {{ totalPages }}</span>
        <div class="flex items-center gap-1">
          <button
            type="button"
            :disabled="currentPage === 1"
            @click="currentPage--"
            class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
          >
            <ChevronLeft :size="13" />
            <span>Sebelumnya</span>
          </button>
          <button
            type="button"
            :disabled="currentPage >= totalPages"
            @click="currentPage++"
            class="px-2.5 py-1 rounded-md border border-slate-200 hover:bg-slate-50 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer flex items-center gap-1 transition-colors"
          >
            <span>Selanjutnya</span>
            <ChevronRight :size="13" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
