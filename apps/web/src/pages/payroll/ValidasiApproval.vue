<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { CheckCircle2, ClipboardCheck, Clock, Download, Search, XCircle } from 'lucide-vue-next';
import ConfirmDialog from '../../components/payroll/ConfirmDialog.vue';
import {
  usePayrollApprovalStore,
  type PayrollApprovalDecision,
} from '../../composables/usePayrollApprovalStore';
import { useToast } from '../../composables/useToast';
import { formatLongDate } from '../../utils/employee';
import {
  downloadPayrollApprovalCsv,
  formatApprovalDate,
  formatRupiah,
} from '../../utils/payrollApproval';
import type {
  PayrollApproval,
  PayrollApprovalStatus,
  PayrollApprovalType,
} from '../../types/payroll';

const { items, loading, error, load, decide } = usePayrollApprovalStore();
const { showToast } = useToast();

const searchQuery = ref('');
const statusFilter = ref<'ALL' | PayrollApprovalStatus>('ALL');
const typeFilter = ref<'ALL' | PayrollApprovalType>('ALL');
const pendingAction = ref<{
  item: PayrollApproval;
  decision: PayrollApprovalDecision;
} | null>(null);

onMounted(() => {
  load();
});

const stats = computed(() => ({
  menunggu: items.value.filter((item) => item.status === 'Menunggu').length,
  disetujui: items.value.filter((item) => item.status === 'Disetujui').length,
  ditolak: items.value.filter((item) => item.status === 'Ditolak').length,
  total: items.value.length,
}));

const filteredList = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  return items.value.filter((item) => {
    const matchesSearch =
      !q ||
      item.employeeName.toLowerCase().includes(q) ||
      item.employeeNumber.toLowerCase().includes(q);
    const matchesStatus = statusFilter.value === 'ALL' || item.status === statusFilter.value;
    const matchesType = typeFilter.value === 'ALL' || item.type === typeFilter.value;
    return matchesSearch && matchesStatus && matchesType;
  });
});

const isFiltering = computed(
  () =>
    searchQuery.value.trim() !== '' ||
    statusFilter.value !== 'ALL' ||
    typeFilter.value !== 'ALL',
);

const resetFilters = () => {
  searchQuery.value = '';
  statusFilter.value = 'ALL';
  typeFilter.value = 'ALL';
};

const retry = () => load(true);

const exportData = () => {
  if (filteredList.value.length === 0) {
    showToast('Tidak ada data untuk diekspor.', 'info');
    return;
  }
  downloadPayrollApprovalCsv(filteredList.value);
  showToast('Data approval berhasil diekspor.', 'success');
};

const openDecision = (item: PayrollApproval, decision: PayrollApprovalDecision) => {
  if (item.status !== 'Menunggu') return;
  pendingAction.value = { item, decision };
};

const closeDecision = () => {
  pendingAction.value = null;
};

const decisionDialog = computed(() => {
  if (!pendingAction.value) return null;
  const { item, decision } = pendingAction.value;
  const rejected = decision === 'Ditolak';
  return {
    title: rejected ? 'Tolak pengajuan?' : 'Setujui pengajuan?',
    message: `${item.employeeName} - ${item.type} akan ${rejected ? 'ditolak' : 'disetujui'}.`,
    confirmText: rejected ? 'Tolak' : 'Setujui',
    danger: rejected,
  };
});

const confirmDecision = async () => {
  const action = pendingAction.value;
  if (!action) return;
  try {
    const updated = await decide(action.item.id, action.decision);
    if (updated) {
      showToast(
        `Pengajuan ${action.item.employeeName} ${action.decision.toLowerCase()}.`,
        'success',
      );
    }
  } catch {
    showToast('Gagal menyimpan keputusan.', 'error');
  } finally {
    pendingAction.value = null;
  }
};

const recentActivity = computed(() =>
  items.value
    .filter((item) => item.status !== 'Menunggu' && item.decidedAt)
    .sort((a, b) => (b.decidedAt ?? '').localeCompare(a.decidedAt ?? ''))
    .slice(0, 3),
);

const statusBadgeClass = (status: PayrollApprovalStatus) => {
  if (status === 'Disetujui') return 'bg-emerald-50 text-emerald-700 border-emerald-200';
  if (status === 'Ditolak') return 'bg-rose-50 text-rose-700 border-rose-200';
  return 'bg-amber-50 text-amber-700 border-amber-200';
};

const statusDotClass = (status: PayrollApprovalStatus) => {
  if (status === 'Disetujui') return 'bg-emerald-500';
  if (status === 'Ditolak') return 'bg-rose-500';
  return 'bg-amber-500';
};

const activityLabel = (item: PayrollApproval) => `${item.type} ${item.status.toLowerCase()}`;
</script>

<template>
  <div class="space-y-6">
    <div>
      <nav
        class="flex items-center gap-1.5 text-xs text-slate-500 mb-1"
        aria-label="Breadcrumb Halaman"
      >
        <span>Payroll</span>
        <span class="text-slate-300">&gt;</span>
        <span class="text-bmis-primary font-semibold">Validasi &amp; Approval</span>
      </nav>
      <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Validasi &amp; Approval</h1>
      <p class="text-slate-500 text-xs mb-0">
        Persetujuan admin atas pengajuan cuti, SPKL, dan lembur pegawai.
      </p>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
      <div
        class="bg-white rounded-2xl border border-slate-200 shadow-xs p-5 flex items-center justify-between"
      >
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">
            Menunggu Approval
          </div>
          <div data-testid="stat-menunggu" class="text-2xl font-bold text-slate-900 mt-1">
            {{ stats.menunggu }}
          </div>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-amber-50 border border-amber-100 flex items-center justify-center text-amber-600"
        >
          <Clock :size="19" />
        </div>
      </div>

      <div
        class="bg-white rounded-2xl border border-slate-200 shadow-xs p-5 flex items-center justify-between"
      >
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">
            Disetujui
          </div>
          <div data-testid="stat-disetujui" class="text-2xl font-bold text-slate-900 mt-1">
            {{ stats.disetujui }}
          </div>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-emerald-50 border border-emerald-100 flex items-center justify-center text-emerald-600"
        >
          <CheckCircle2 :size="19" />
        </div>
      </div>

      <div
        class="bg-white rounded-2xl border border-slate-200 shadow-xs p-5 flex items-center justify-between"
      >
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">
            Ditolak
          </div>
          <div data-testid="stat-ditolak" class="text-2xl font-bold text-slate-900 mt-1">
            {{ stats.ditolak }}
          </div>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-rose-50 border border-rose-100 flex items-center justify-center text-rose-600"
        >
          <XCircle :size="19" />
        </div>
      </div>

      <div
        class="bg-white rounded-2xl border border-slate-200 shadow-xs p-5 flex items-center justify-between"
      >
        <div>
          <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500">
            Total Pengajuan
          </div>
          <div data-testid="stat-total" class="text-2xl font-bold text-slate-900 mt-1">
            {{ stats.total }}
          </div>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary"
        >
          <ClipboardCheck :size="19" />
        </div>
      </div>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div
            class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-bmis-primary"
          >
            <ClipboardCheck :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Pengajuan</h2>
              <span
                class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200"
              >
                {{ items.length }} pengajuan
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">
              Pengajuan cuti, SPKL, dan lembur yang menunggu keputusan admin.
            </p>
          </div>
        </div>

        <button
          type="button"
          class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-200 bg-white text-xs font-semibold text-slate-700 hover:bg-slate-50 transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
          :disabled="loading"
          @click="exportData"
        >
          <Download :size="14" />
          Ekspor Data
        </button>
      </div>

      <div
        class="px-5 py-3.5 bg-slate-50/70 border-b border-slate-100 flex flex-wrap items-center gap-3"
      >
        <div class="relative min-w-[260px] max-w-md flex-1">
          <Search :size="14" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            v-model="searchQuery"
            type="text"
            aria-label="Cari pengajuan"
            placeholder="Cari nama atau NIP pegawai..."
            class="w-full pl-9 pr-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary transition-colors"
          />
        </div>

        <select
          v-model="statusFilter"
          aria-label="Filter status"
          class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
        >
          <option value="ALL">Semua Status</option>
          <option value="Menunggu">Menunggu</option>
          <option value="Disetujui">Disetujui</option>
          <option value="Ditolak">Ditolak</option>
        </select>

        <select
          v-model="typeFilter"
          aria-label="Filter jenis"
          class="px-3 py-1.5 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-bmis-primary text-slate-700 cursor-pointer"
        >
          <option value="ALL">Semua Jenis</option>
          <option value="SPKL">SPKL</option>
          <option value="Cuti">Cuti</option>
        </select>

        <button
          v-if="isFiltering && filteredList.length > 0 && !error"
          type="button"
          class="px-2.5 py-1.5 rounded-lg text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          @click="resetFilters"
        >
          Hapus filter
        </button>
      </div>

      <div
        v-if="error"
        role="alert"
        class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700"
      >
        <span>Data pengajuan gagal dimuat.</span>
        <button
          type="button"
          class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100 transition-colors cursor-pointer"
          @click="retry"
        >
          Coba lagi
        </button>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr
              class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]"
            >
              <th class="px-5 py-3">No</th>
              <th class="px-5 py-3">Pegawai</th>
              <th class="px-5 py-3">Jenis</th>
              <th class="px-5 py-3">Gaji Pokok</th>
              <th class="px-5 py-3">Lembur (Jam)</th>
              <th class="px-5 py-3">Tanggal</th>
              <th class="px-5 py-3">Status</th>
              <th class="px-5 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="8" class="px-5 py-8 text-center text-slate-400">
                Memuat data pengajuan...
              </td>
            </tr>

            <template v-else>
              <tr
                v-for="(item, index) in filteredList"
                :key="item.id"
                class="hover:bg-slate-50/80 transition-colors"
              >
                <td class="px-5 py-3.5 text-slate-400 font-mono">
                  {{ String(index + 1).padStart(2, '0') }}
                </td>
                <td class="px-5 py-3.5">
                  <div class="font-semibold text-slate-900">{{ item.employeeName }}</div>
                  <div class="text-[11px] text-slate-400 font-mono">{{ item.employeeNumber }}</div>
                </td>
                <td class="px-5 py-3.5">
                  <span
                    class="inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-semibold border"
                    :class="
                      item.type === 'SPKL'
                        ? 'bg-blue-50 text-bmis-primary border-blue-200'
                        : 'bg-slate-100 text-slate-600 border-slate-200'
                    "
                  >
                    {{ item.type }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-slate-700 font-medium">
                  {{ item.type === 'Cuti' ? '-' : formatRupiah(item.basicSalary) }}
                </td>
                <td class="px-5 py-3.5 text-slate-600">
                  {{ item.type === 'Cuti' ? '-' : item.overtimeHours }}
                </td>
                <td class="px-5 py-3.5 text-slate-600">{{ formatLongDate(item.requestDate) }}</td>
                <td class="px-5 py-3.5">
                  <span
                    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border"
                    :class="statusBadgeClass(item.status)"
                  >
                    <span class="w-1.5 h-1.5 rounded-full" :class="statusDotClass(item.status)"></span>
                    {{ item.status }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-right whitespace-nowrap">
                  <div
                    v-if="item.status === 'Menunggu'"
                    class="inline-flex items-center gap-1.5"
                  >
                    <button
                      type="button"
                      :aria-label="`Setujui pengajuan ${item.employeeName}`"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded-md bg-emerald-50 text-emerald-700 border border-emerald-200 hover:bg-emerald-100 text-[11px] font-semibold transition-colors cursor-pointer"
                      @click="openDecision(item, 'Disetujui')"
                    >
                      <CheckCircle2 :size="12" />
                      Setujui
                    </button>
                    <button
                      type="button"
                      :aria-label="`Tolak pengajuan ${item.employeeName}`"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded-md bg-rose-50 text-rose-700 border border-rose-200 hover:bg-rose-100 text-[11px] font-semibold transition-colors cursor-pointer"
                      @click="openDecision(item, 'Ditolak')"
                    >
                      <XCircle :size="12" />
                      Tolak
                    </button>
                  </div>
                  <span v-else class="text-[11px] text-slate-400">Selesai</span>
                </td>
              </tr>

              <tr v-if="filteredList.length === 0">
                <td colspan="8" class="px-5 py-10 text-center">
                  <p class="text-slate-500 font-medium">
                    Tidak ada pengajuan yang cocok dengan filter.
                  </p>
                  <button
                    v-if="isFiltering"
                    type="button"
                    class="mt-3 px-3 py-1.5 rounded-lg bg-bmis-primary hover:bg-bmis-primary-hover text-white text-xs font-bold transition-colors cursor-pointer"
                    @click="resetFilters"
                  >
                    Hapus filter
                  </button>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>

      <div
        v-if="!error"
        class="px-5 py-3.5 border-t border-slate-100 bg-white flex items-center justify-between text-xs text-slate-500"
      >
        <span>Menampilkan {{ filteredList.length }} dari {{ items.length }} pengajuan</span>
      </div>
    </div>

    <div>
      <div class="mb-3">
        <h2 class="text-sm font-bold text-slate-800">Aktivitas Terbaru</h2>
        <p class="text-xs text-slate-400 mt-0.5">Keputusan terakhir atas pengajuan pegawai.</p>
      </div>

      <div v-if="recentActivity.length" class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div
          v-for="item in recentActivity"
          :key="item.id"
          data-testid="activity-item"
          class="bg-white rounded-2xl border border-slate-200 shadow-xs p-4 flex items-start gap-3"
        >
          <div
            class="w-8 h-8 rounded-lg flex items-center justify-center border flex-shrink-0"
            :class="
              item.status === 'Disetujui'
                ? 'bg-emerald-50 text-emerald-600 border-emerald-100'
                : 'bg-rose-50 text-rose-600 border-rose-100'
            "
          >
            <CheckCircle2 v-if="item.status === 'Disetujui'" :size="16" />
            <XCircle v-else :size="16" />
          </div>
          <div class="min-w-0">
            <div class="text-xs font-semibold text-slate-900 truncate">
              {{ item.employeeName }}
            </div>
            <div class="text-[11px] text-slate-500 mt-0.5">{{ activityLabel(item) }}</div>
            <div class="text-[11px] text-slate-400 mt-1">
              {{ formatApprovalDate(item.decidedAt) }}
            </div>
          </div>
        </div>
      </div>

      <div
        v-else
        class="bg-white rounded-2xl border border-slate-200 shadow-xs px-4 py-6 text-center text-xs text-slate-400"
      >
        Belum ada aktivitas terbaru.
      </div>
    </div>

    <ConfirmDialog
      :is-open="pendingAction !== null"
      :title="decisionDialog?.title ?? ''"
      :message="decisionDialog?.message ?? ''"
      :confirm-text="decisionDialog?.confirmText ?? 'Setujui'"
      :danger="decisionDialog?.danger ?? false"
      @confirm="confirmDecision"
      @cancel="closeDecision"
    />
  </div>
</template>
