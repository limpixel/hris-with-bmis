<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { CalendarDays, Layers, Play, PlusCircle, RefreshCw, Wallet } from 'lucide-vue-next';
import { z } from 'zod';
import FormModal from '../../components/kepegawaian/FormModal.vue';
import ConfirmDialog from '../../components/payroll/ConfirmDialog.vue';
import { useToast } from '../../composables/useToast';
import { postJson } from '../../http/client';
import {
  createCrudRow,
  formatCrudValue,
  listCrudRows,
  type CrudRow,
} from '../../services/genericCrud';

const { showToast } = useToast();

const now = new Date();
const currentYear = now.getFullYear();
const currentMonth = now.getMonth() + 1;

const runs = ref<CrudRow[]>([]);
const periods = ref<CrudRow[]>([]);
const loading = ref(false);
const error = ref('');

const isTriggerOpen = ref(false);
const submitting = ref(false);
const triggerForm = ref({
  year: currentYear,
  month: currentMonth,
  batch_code: `PAY-${currentYear}-${String(currentMonth).padStart(2, '0')}`,
  run_type: 'REGULAR',
  scope_type: 'ALL_OFFICES',
  scope_office_id: '',
  include_temporary_components: true,
  component_filter: '',
  employee_ids: '',
});

const pendingCalculate = ref<CrudRow | null>(null);
const calculatingId = ref('');

const summarySchema = z.object({
  run_id: z.string(),
  status: z.string(),
  employee_count: z.number(),
  total_gross_pay: z.number(),
  total_deductions: z.number(),
  total_income_tax: z.number(),
  total_net_pay: z.number(),
  items: z.array(z.unknown()).nullable().optional(),
});

const periodsById = computed(() => {
  const map: Record<string, CrudRow> = {};
  for (const period of periods.value) map[String(period.id)] = period;
  return map;
});

const totalNetPay = computed(() =>
  runs.value.reduce((sum, run) => sum + Number(run.total_net_pay ?? 0), 0),
);

// Runs that have been calculated/posted (not DRAFT)
const calculatedRuns = computed(
  () => runs.value.filter((run) => ['CALCULATED', 'APPROVED', 'LOCKED', 'POSTED'].includes(String(run.status ?? '').toUpperCase())).length,
);

const currentPeriodInfo = computed(() => {
  const openPeriod = periods.value.find(
    (p) => String(p.status ?? '') === 'OPEN' || String(p.status ?? '') === 'LOCKED',
  );
  const closedPeriods = periods.value.filter(
    (p) => String(p.status ?? '') === 'CLOSED',
  );
  return {
    openPeriod,
    closedPeriodsCount: closedPeriods.length,
  };
});

function getCurrentPeriodCode(): string {
  const open = currentPeriodInfo.value.openPeriod;
  if (open) return open.period_code ?? '';
  if (currentPeriodInfo.value.closedPeriodsCount > 0) {
    const lastClosed = periods.value[periods.value.length - 1];
    return lastClosed.period_code ?? '';
  }
  return '';
}

function getCurrentPeriodStatus(): string {
  const open = currentPeriodInfo.value.openPeriod;
  if (open) return 'Aktif';
  return 'Selesai';
}

async function load(showError = true) {
  loading.value = true;
  error.value = '';
  try {
    const [runRows, periodRows] = await Promise.all([
      listCrudRows('/payroll/payroll_runs'),
      listCrudRows('/payroll/payroll_periods'),
    ]);
    runs.value = runRows.sort((a, b) => String(b.created_at ?? '').localeCompare(String(a.created_at ?? '')));
    periods.value = periodRows;
  } catch (e: unknown) {
    const message = e instanceof Error ? e.message : 'Gagal memuat data payroll';
    if (showError) error.value = message;
    showToast(message, 'error');
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void load(false);
});

function formatCurrency(value: unknown): string {
  return new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(Number(value ?? 0));
}

function formatDate(value: unknown): string {
  if (!value) return '-';
  const text = String(value);
  return text.length >= 10 ? text.slice(0, 10) : text;
}

function periodForRun(run: CrudRow): CrudRow | undefined {
  return periodsById.value[String(run.payroll_period_id ?? '')];
}

function runKey(run: CrudRow): string {
  return String(run.id ?? '');
}

function statusClass(value: unknown): string {
  const text = String(value ?? '').toUpperCase();
  if (['CALCULATED', 'APPROVED', 'LOCKED', 'COMPLETED'].includes(text)) return 'bg-emerald-50 text-emerald-700 border-emerald-200';
  if (['DRAFT', 'CALCULATING', 'OPEN'].includes(text)) return 'bg-amber-50 text-amber-700 border-amber-200';
  if (['FAILED', 'ERROR'].includes(text)) return 'bg-rose-50 text-rose-700 border-rose-200';
  return 'bg-slate-100 text-slate-700 border-slate-200';
}

function canCalculate(run: CrudRow): boolean {
  return ['DRAFT', 'CALCULATING'].includes(String(run.status ?? '').toUpperCase());
}

function periodCode(year: number, month: number): string {
  return `${year}-${String(month).padStart(2, '0')}`;
}

function lastDayOfMonth(year: number, month: number): string {
  const day = new Date(year, month, 0).getDate();
  return `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
}

function openManualTrigger() {
  const year = currentYear;
  const month = currentMonth;
  triggerForm.value = {
    year,
    month,
    batch_code: `PAY-${periodCode(year, month)}`,
    run_type: 'REGULAR',
    scope_type: 'ALL_OFFICES',
    scope_office_id: '',
    include_temporary_components: true,
    component_filter: '',
    employee_ids: '',
  };
  isTriggerOpen.value = true;
}

async function ensurePeriod(): Promise<string> {
  const { year, month } = triggerForm.value;
  const code = periodCode(year, month);
  const existing = periods.value.find(
    (period) => Number(period.year) === Number(year) && Number(period.month) === Number(month),
  );
  if (existing) return String(existing.id);

  const created = await createCrudRow('/payroll/payroll_periods', {
    year: Number(year),
    month: Number(month),
    period_code: code,
    period_start: `${code}-01`,
    period_end: lastDayOfMonth(year, month),
    status: 'OPEN',
  });
  return String(created.id);
}

async function submitManualTrigger() {
  submitting.value = true;
  try {
    const periodId = await ensurePeriod();
    const employeeIds = triggerForm.value.employee_ids
      .split(/[\s,]+/)
      .map((item) => item.trim())
      .filter(Boolean);
    if (triggerForm.value.scope_type === 'SELECTED_EMPLOYEES' && employeeIds.length === 0) {
      showToast('Isi minimal satu ID pegawai untuk cakupan pegawai terpilih.', 'error');
      return;
    }

    const existingRuns = runs.value.filter((run) => String(run.payroll_period_id) === periodId);
    const runParams: Record<string, unknown> = {
      include_temporary_components: triggerForm.value.include_temporary_components,
    };
    if (triggerForm.value.component_filter.trim()) {
      runParams.component_filter = triggerForm.value.component_filter
        .split(',')
        .map((item) => item.trim())
        .filter(Boolean);
    }
    if (employeeIds.length > 0) runParams.employee_ids = employeeIds;

    const run = await createCrudRow('/payroll/payroll_runs', {
      payroll_period_id: periodId,
      batch_code: triggerForm.value.batch_code.trim() || `PAY-${periodCode(triggerForm.value.year, triggerForm.value.month)}`,
      run_number: existingRuns.length + 1,
      run_type: triggerForm.value.run_type,
      trigger_type: 'MANUAL',
      status: 'DRAFT',
      scope_type: triggerForm.value.scope_type,
      ...(triggerForm.value.scope_office_id.trim() ? { scope_office_id: triggerForm.value.scope_office_id.trim() } : {}),
      run_parameters: runParams,
      total_steps: 7,
    });

    const result = await postJson(`/payroll/runs/${encodeURIComponent(String(run.id))}/calculate`, {}, summarySchema);
    isTriggerOpen.value = false;
    await load(false);
    if (!result.ok) {
      showToast(result.error.message || 'Run payroll dibuat, tetapi perhitungan gagal.', 'error');
      return;
    }
    showToast(
      `Payroll dihitung untuk ${result.data.employee_count} pegawai. Total netto ${formatCurrency(result.data.total_net_pay)}.`,
      'success',
    );
  } catch (e: unknown) {
    showToast(e instanceof Error ? e.message : 'Gagal mengambil data payroll', 'error');
  } finally {
    submitting.value = false;
  }
}

async function calculateRun(run: CrudRow) {
  const id = runKey(run);
  calculatingId.value = id;
  try {
    const result = await postJson(`/payroll/runs/${encodeURIComponent(id)}/calculate`, {}, summarySchema);
    if (!result.ok) {
      showToast(result.error.message || 'Perhitungan payroll gagal', 'error');
      return;
    }
    showToast(
      `Payroll dihitung untuk ${result.data.employee_count} pegawai. Total netto ${formatCurrency(result.data.total_net_pay)}.`,
      'success',
    );
    await load(false);
  } catch (e: unknown) {
    showToast(e instanceof Error ? e.message : 'Perhitungan payroll gagal', 'error');
  } finally {
    calculatingId.value = '';
    pendingCalculate.value = null;
  }
}

function confirmCalculate() {
  const run = pendingCalculate.value;
  pendingCalculate.value = null;
  if (run) void calculateRun(run);
}
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <nav class="flex items-center gap-1.5 text-xs text-slate-500 mb-1" aria-label="Breadcrumb Halaman">
          <router-link to="/payroll/komponen" class="hover:text-bmis-primary transition-colors">Payroll</router-link>
          <span class="text-slate-300">&gt;</span>
          <span class="text-bmis-primary font-semibold">Dashboard Payroll</span>
        </nav>
        <h1 class="text-2xl font-bold text-[#171C1F] tracking-tight mb-1">Dashboard Payroll</h1>
        <p class="text-slate-500 text-xs mb-0">
          Pantau periode dan run payroll, lalu ambil data payroll secara manual dengan konfigurasi khusus.
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-slate-300 bg-white text-slate-700 hover:bg-slate-50 text-xs font-semibold transition-colors cursor-pointer"
          @click="load()"
        >
          <RefreshCw :size="13" :class="loading ? 'animate-spin' : ''" />
          <span>Muat Ulang</span>
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-[#0058BE] hover:bg-[#004ba3] text-white text-xs font-bold shadow-xs transition-colors cursor-pointer"
          @click="openManualTrigger"
        >
          <PlusCircle :size="14" />
          <span>Ambil Data Manual</span>
        </button>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div class="bg-white rounded-2xl border border-slate-200 shadow-xs p-4 flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-[#0058BE]">
          <CalendarDays :size="18" />
        </div>
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Periode Payroll</p>
          <p class="text-xl font-bold text-slate-800">{{ currentPeriodCode }}</p>
          <p class="text-xs text-slate-400 mt-1">{{ currentPeriodStatus }}</p>
        </div>
      </div>
      <div class="bg-white rounded-2xl border border-slate-200 shadow-xs p-4 flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-emerald-50 border border-emerald-100 flex items-center justify-center text-emerald-700">
          <Layers :size="18" />
        </div>
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Run Terhitung</p>
          <p class="text-xl font-bold text-slate-800">{{ calculatedRuns }} / {{ runs.length }}</p>
        </div>
      </div>
      <div class="bg-white rounded-2xl border border-slate-200 shadow-xs p-4 flex items-center gap-3">
        <div class="w-10 h-10 rounded-xl bg-amber-50 border border-amber-100 flex items-center justify-center text-amber-700">
          <Wallet :size="18" />
        </div>
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-wide text-slate-400">Total Netto Seluruh Run</p>
          <p class="text-lg font-bold text-slate-800">{{ formatCurrency(totalNetPay) }}</p>
        </div>
      </div>
    </div>

    <div class="bg-white rounded-2xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="p-5 border-b border-slate-100 flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <div class="w-9 h-9 rounded-xl bg-blue-50 border border-blue-100 flex items-center justify-center text-[#0058BE]">
            <Wallet :size="18" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-bold text-slate-800">Daftar Run Payroll</h2>
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-blue-50 text-blue-700 border border-blue-200">
                {{ runs.length }} Run
              </span>
            </div>
            <p class="text-xs text-slate-400 mt-0.5">Klik Hitung untuk memproses ulang run berstatus DRAFT.</p>
          </div>
        </div>
      </div>

      <div v-if="error" role="alert" class="mx-5 my-4 rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs font-medium text-rose-700">
        <span>{{ error }}</span>
        <button type="button" class="px-3 py-1.5 rounded-lg bg-white border border-rose-200 text-rose-700 font-semibold hover:bg-rose-100" @click="load()">
          Coba lagi
        </button>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs border-collapse">
          <thead>
            <tr class="bg-slate-50 text-slate-500 uppercase tracking-wider font-bold border-b border-slate-200 text-[11px]">
              <th class="px-5 py-3">Kode Batch</th>
              <th class="px-5 py-3">Periode</th>
              <th class="px-5 py-3">Tipe Run</th>
              <th class="px-5 py-3">Status</th>
              <th class="px-5 py-3">Pegawai</th>
              <th class="px-5 py-3">Total Netto</th>
              <th class="px-5 py-3 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-if="loading">
              <td colspan="7" class="px-5 py-8 text-center text-slate-400">Memuat data payroll...</td>
            </tr>
            <template v-else>
              <tr v-for="run in runs" :key="runKey(run)" class="hover:bg-slate-50/80 transition-colors">
                <td class="px-5 py-3.5 font-mono font-semibold text-slate-900">{{ run.batch_code || '-' }}</td>
                <td class="px-5 py-3.5 text-slate-700">
                  {{ periodForRun(run)?.period_code || '-' }}
                  <span class="text-slate-400">({{ formatDate(periodForRun(run)?.period_start) }} - {{ formatDate(periodForRun(run)?.period_end) }})</span>
                </td>
                <td class="px-5 py-3.5 text-slate-700">{{ run.run_type || '-' }}</td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-semibold border" :class="statusClass(run.status)">
                    {{ run.status || '-' }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-slate-700">{{ run.processed_employee_count ?? 0 }}</td>
                <td class="px-5 py-3.5 font-mono text-slate-800 whitespace-nowrap">{{ formatCurrency(run.total_net_pay) }}</td>
                <td class="px-5 py-3.5 text-right">
                  <button
                    v-if="canCalculate(run)"
                    type="button"
                    :disabled="calculatingId === runKey(run)"
                    class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-md text-[11px] font-semibold border border-blue-200 text-[#0058BE] hover:bg-blue-50 disabled:opacity-50 transition-colors cursor-pointer"
                    @click="pendingCalculate = run"
                  >
                    <Play :size="12" />
                    <span>{{ calculatingId === runKey(run) ? 'Menghitung...' : 'Hitung' }}</span>
                  </button>
                  <span v-else class="text-[11px] text-slate-400">{{ formatCrudValue(run.completed_at, 'date') }}</span>
                </td>
              </tr>
              <tr v-if="runs.length === 0">
                <td colspan="7" class="px-5 py-10 text-center text-slate-500 font-medium">
                  Belum ada run payroll. Gunakan tombol Ambil Data Manual untuk memulai.
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </div>

    <FormModal
      :is-open="isTriggerOpen"
      title="Ambil Data Manual Payroll"
      submit-text="Ambil & Hitung"
      :is-submitting="submitting"
      @submit="submitManualTrigger"
      @cancel="isTriggerOpen = false"
    >
      <div class="space-y-1.5">
        <label for="trigger-year" class="block text-xs font-bold text-slate-700">Tahun <span class="text-rose-500">*</span></label>
        <input id="trigger-year" v-model.number="triggerForm.year" type="number" required min="2000" max="2100" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="trigger-month" class="block text-xs font-bold text-slate-700">Bulan <span class="text-rose-500">*</span></label>
        <select id="trigger-month" v-model.number="triggerForm.month" required class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]">
          <option v-for="m in 12" :key="m" :value="m">{{ m }}</option>
        </select>
      </div>
      <div class="space-y-1.5">
        <label for="trigger-batch" class="block text-xs font-bold text-slate-700">Kode Batch <span class="text-rose-500">*</span></label>
        <input id="trigger-batch" v-model="triggerForm.batch_code" type="text" required class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5">
        <label for="trigger-type" class="block text-xs font-bold text-slate-700">Tipe Run <span class="text-rose-500">*</span></label>
        <select id="trigger-type" v-model="triggerForm.run_type" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]">
          <option value="REGULAR">REGULAR</option>
          <option value="THR">THR</option>
          <option value="BONUS">BONUS</option>
          <option value="OFF_CYCLE">OFF_CYCLE</option>
        </select>
      </div>
      <div class="space-y-1.5">
        <label for="trigger-scope" class="block text-xs font-bold text-slate-700">Cakupan <span class="text-rose-500">*</span></label>
        <select id="trigger-scope" v-model="triggerForm.scope_type" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]">
          <option value="ALL_OFFICES">Semua Kantor</option>
          <option value="SELECTED_EMPLOYEES">Pegawai Terpilih</option>
        </select>
      </div>
      <div class="space-y-1.5">
        <label for="trigger-office" class="block text-xs font-bold text-slate-700">ID Kantor (opsional)</label>
        <input id="trigger-office" v-model="triggerForm.scope_office_id" type="text" placeholder="UUID kantor" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div v-if="triggerForm.scope_type === 'SELECTED_EMPLOYEES'" class="space-y-1.5 sm:col-span-2">
        <label for="trigger-employees" class="block text-xs font-bold text-slate-700">ID Pegawai (pisahkan dengan koma atau spasi) <span class="text-rose-500">*</span></label>
        <textarea id="trigger-employees" v-model="triggerForm.employee_ids" rows="2" placeholder="UUID pegawai 1, UUID pegawai 2" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]"></textarea>
      </div>
      <div class="space-y-1.5 sm:col-span-2">
        <label for="trigger-filter" class="block text-xs font-bold text-slate-700">Filter Komponen Sementara (opsional)</label>
        <input id="trigger-filter" v-model="triggerForm.component_filter" type="text" placeholder="THR, BONUS (pisahkan dengan koma)" class="w-full px-3 py-2 text-xs bg-white border border-slate-200 rounded-lg focus:outline-none focus:border-[#0058BE]" />
      </div>
      <div class="space-y-1.5 sm:col-span-2">
        <label class="inline-flex items-center gap-2 text-xs text-slate-600 cursor-pointer py-1">
          <input v-model="triggerForm.include_temporary_components" type="checkbox" class="rounded border-slate-300 text-[#0058BE] focus:ring-[#0058BE]" />
          <span>Sertakan komponen sementara bulanan (THR / bonus)</span>
        </label>
        <p class="text-[11px] text-slate-400">Periode payroll dibuat otomatis jika belum tersedia untuk tahun dan bulan yang dipilih.</p>
      </div>
    </FormModal>

    <ConfirmDialog
      :is-open="pendingCalculate !== null"
      title="Hitung Run Payroll?"
      :message="`Hitung ulang run ${pendingCalculate?.batch_code ?? ''}? Hasil perhitungan sebelumnya pada run DRAFT akan diganti.`"
      confirm-text="Hitung"
      cancel-text="Batal"
      :danger="false"
      @confirm="confirmCalculate"
      @cancel="pendingCalculate = null"
    />
  </div>
</template>
