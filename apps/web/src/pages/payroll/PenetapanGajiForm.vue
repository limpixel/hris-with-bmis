<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { usePayrollAssignmentStore } from '../../composables/usePayrollAssignmentStore';
import { useToast } from '../../composables/useToast';
import PayrollFormShell from '../../components/payroll/PayrollFormShell.vue';
import FormField from '../../components/payroll/FormField.vue';
import SearchableSelect from '../../components/payroll/SearchableSelect.vue';
import StatusSwitch from '../../components/payroll/StatusSwitch.vue';
import { listCrudRows, toCrudOptions, type CrudOption } from '../../services/genericCrud';
import type { PayrollAssignment, PayrollStatus } from '../../types/payroll';

const route = useRoute();
const router = useRouter();
const assignmentStore = usePayrollAssignmentStore();
const { showToast } = useToast();

const rawId = computed(() => (route.params.id as string) || '');
const isEdit = computed(() => !!rawId.value);

const form = reactive<{
  employeeId: string;
  paySchemeId: string;
  gradeSalaryId: string;
  baseSalary: number;
  hourlyRate: number | null;
  dailyRate: number | null;
  dailyRateConfigId: string;
  salarySource: string;
  changeType: string;
  decreeNumber: string;
  decreeDate: string | null;
  approvalStatus: string | null;
  assignmentStatus: PayrollStatus;
  sourceReference: string;
  notes: string;
  effectiveFrom: string;
  effectiveTo: string | null;
}>({
  employeeId: '',
  paySchemeId: '',
  gradeSalaryId: '',
  baseSalary: 0,
  hourlyRate: null,
  dailyRate: null,
  dailyRateConfigId: '',
  salarySource: 'MANUAL',
  changeType: 'INITIAL',
  decreeNumber: '',
  decreeDate: null,
  approvalStatus: 'PENDING',
  assignmentStatus: 'Aktif',
  sourceReference: '',
  notes: '',
  effectiveFrom: new Date().toISOString().slice(0, 10),
  effectiveTo: null,
});

const errors = reactive<{
  employeeId?: string;
  baseSalary?: string;
  effectiveFrom?: string;
}>({});

const isSubmitting = ref(false);

const optionsLoading = ref(false);
const employeeOptions = ref<CrudOption[]>([]);
const paySchemeOptions = ref<CrudOption[]>([]);
const gradeSalaryOptions = ref<CrudOption[]>([]);
const dailyRateConfigOptions = ref<CrudOption[]>([]);

const formatRupiah = (value: number) =>
  new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
  }).format(value);

const selectedEmployeeLabel = computed(
  () => employeeOptions.value.find((option) => option.value === form.employeeId)?.label ?? '',
);

async function loadOptions() {
  optionsLoading.value = true;
  try {
    const [employees, schemes, grades, matrices, dailyRates] = await Promise.all([
      listCrudRows('/master/employees'),
      listCrudRows('/ref/pay_schemes'),
      listCrudRows('/ref/pay_grades'),
      listCrudRows('/ref/grade_salary_matrix'),
      listCrudRows('/ref/daily_rate_configs'),
    ]);
    employeeOptions.value = toCrudOptions(employees);
    paySchemeOptions.value = toCrudOptions(schemes);
    const gradeLabels = new Map(
      grades.map((grade) => [
        String(grade.id),
        `${grade.grade_code ?? ''} - ${grade.grade_name ?? ''}`,
      ]),
    );
    gradeSalaryOptions.value = toCrudOptions(matrices, (row) => {
      const grade = gradeLabels.get(String(row.grade_id)) ?? 'Grade tidak dikenal';
      const years = row.min_service_years ?? 0;
      return `${grade} | ${years} thn | ${formatRupiah(Number(row.basic_salary ?? 0))}`;
    });
    dailyRateConfigOptions.value = toCrudOptions(dailyRates, (row) => {
      const divisor = row.divisor_method ?? '-';
      return row.custom_divisor ? `${divisor} (${row.custom_divisor} hari)` : String(divisor);
    });
  } catch (e: any) {
    showToast(e.message || 'Gagal memuat pilihan data referensi.', 'error');
  } finally {
    optionsLoading.value = false;
  }
}

onMounted(async () => {
  await Promise.all([assignmentStore.load(), loadOptions()]);

  if (isEdit.value) {
    const target = assignmentStore.items.value.find((item) => item.id === rawId.value);

    if (!target) {
      showToast('Data tidak ditemukan.', 'error');
      router.replace('/payroll/penetapan');
      return;
    }

    form.employeeId = target.employeeId;
    form.paySchemeId = target.paySchemeId || '';
    form.gradeSalaryId = target.gradeSalaryId || '';
    form.baseSalary = target.baseSalary;
    form.hourlyRate = target.hourlyRate;
    form.dailyRate = target.dailyRate;
    form.dailyRateConfigId = target.dailyRateConfigId || '';
    form.salarySource = target.salarySource || 'MANUAL';
    form.changeType = target.changeType || 'INITIAL';
    form.decreeNumber = target.decreeNumber || '';
    form.decreeDate = target.decreeDate ?? null;
    form.approvalStatus = target.approvalStatus || 'PENDING';
    form.assignmentStatus = target.assignmentStatus === 'INACTIVE' ? 'Nonaktif' : 'Aktif';
    form.sourceReference = target.sourceReference || '';
    form.notes = target.notes || '';
    form.effectiveFrom = target.effectiveFrom;
    form.effectiveTo = target.effectiveTo;
  }
});

const validate = (): boolean => {
  errors.employeeId = undefined;
  errors.baseSalary = undefined;
  errors.effectiveFrom = undefined;

  let valid = true;

  if (!form.employeeId.trim()) {
    errors.employeeId = 'Pegawai wajib dipilih.';
    valid = false;
  }

  if (!form.baseSalary || form.baseSalary < 0) {
    errors.baseSalary = 'Gaji pokok wajib diisi dan minimal 0.';
    valid = false;
  }

  if (!form.effectiveFrom) {
    errors.effectiveFrom = 'Tanggal mulai berlaku wajib diisi.';
    valid = false;
  }

  return valid;
};

const toNullableNumber = (value: unknown): number | null => {
  if (value === null || value === undefined || value === '') return null;
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : null;
};

const handleSubmit = async () => {
  if (!validate()) return;

  isSubmitting.value = true;
  try {
    const employeeLabel = selectedEmployeeLabel.value || 'pegawai';
    const payload: PayrollAssignment = {
      id: isEdit.value ? rawId.value : '',
      employeeId: form.employeeId.trim(),
      paySchemeId: form.paySchemeId.trim() || null,
      gradeSalaryId: form.gradeSalaryId.trim() || null,
      baseSalary: Number(form.baseSalary),
      hourlyRate: toNullableNumber(form.hourlyRate),
      dailyRate: toNullableNumber(form.dailyRate),
      dailyRateConfigId: form.dailyRateConfigId.trim() || null,
      salarySource: form.salarySource,
      changeType: form.changeType,
      decreeNumber: form.decreeNumber.trim() || null,
      decreeDate: form.decreeDate || null,
      approvalStatus: form.approvalStatus,
      assignmentStatus: form.assignmentStatus === 'Aktif' ? 'ACTIVE' : 'INACTIVE',
      sourceReference: form.sourceReference.trim() || null,
      notes: form.notes.trim() || null,
      effectiveFrom: form.effectiveFrom,
      effectiveTo: form.effectiveTo || null,
    };

    if (isEdit.value) {
      await assignmentStore.update(rawId.value, payload);
      showToast(`Penetapan gaji ${employeeLabel} berhasil diperbarui.`, 'success');
    } else {
      await assignmentStore.create(payload);
      showToast(`Penetapan gaji ${employeeLabel} berhasil ditambahkan.`, 'success');
    }

    router.push('/payroll/penetapan');
  } catch (e: any) {
    showToast(e.message || 'Terjadi kesalahan saat menyimpan data.', 'error');
  } finally {
    isSubmitting.value = false;
  }
};
</script>

<template>
  <PayrollFormShell
    :title="isEdit ? 'Ubah Penetapan Gaji' : 'Tambah Penetapan Gaji'"
    :subtitle="
      isEdit
        ? `Perbarui data gaji pokok dan periode berlaku karyawan ${selectedEmployeeLabel || 'terpilih'}.`
        : 'Tambahkan penetapan gaji pokok dan periode efektif bagi karyawan baru.'
    "
    breadcrumb-parent="Penetapan Gaji"
    breadcrumb-parent-route="/payroll/penetapan"
    :mode="isEdit ? 'ubah' : 'tambah'"
    :is-submitting="isSubmitting"
    :submit-text="isEdit ? 'Simpan Perubahan' : 'Simpan Penetapan'"
    callout-text="Gaji pokok adalah dasar perhitungan komponen payroll. Pastikan periode efektif tidak tumpang tindih dengan penetapan lain untuk karyawan yang sama."
    @submit="handleSubmit"
  >
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <!-- Pegawai -->
      <FormField
        id="penetapan-employee-id"
        label="Pegawai"
        :required="true"
        hint="Pilih karyawan berdasarkan nama atau NIP"
        :error="errors.employeeId"
      >
        <template #default="{ id, hasError }">
          <input
            v-if="isEdit"
            :id="id"
            :value="selectedEmployeeLabel"
            type="text"
            disabled
            class="w-full px-3.5 py-2 text-xs bg-slate-100 border border-slate-200 rounded-xl text-slate-500 cursor-not-allowed"
          />
          <SearchableSelect
            v-else
            :id="id"
            v-model="form.employeeId"
            :options="employeeOptions"
            :loading="optionsLoading"
            placeholder="Cari nama atau NIP pegawai..."
            :invalid="hasError"
          />
        </template>
      </FormField>

      <!-- Gaji Pokok -->
      <FormField
        id="penetapan-base-salary"
        label="Gaji Pokok (IDR)"
        :required="true"
        hint="Nominal gaji pokok bulanan"
        :error="errors.baseSalary"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model.number="form.baseSalary"
            type="number"
            min="0"
            placeholder="Contoh: 5000000"
            class="w-full px-3.5 py-2 text-xs font-mono bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <!-- Skema Gaji -->
      <FormField
        id="penetapan-pay-scheme"
        label="Skema Gaji"
        hint="Skema penggajian yang digunakan"
      >
        <template #default="{ id, hasError }">
          <SearchableSelect
            :id="id"
            v-model="form.paySchemeId"
            :options="paySchemeOptions"
            :loading="optionsLoading"
            placeholder="Pilih skema gaji..."
            :invalid="hasError"
          />
        </template>
      </FormField>

      <!-- Matriks Gaji -->
      <FormField
        id="penetapan-grade-salary"
        label="Matriks Gaji"
        hint="Gaji pokok berdasarkan grade dan masa kerja"
      >
        <template #default="{ id, hasError }">
          <SearchableSelect
            :id="id"
            v-model="form.gradeSalaryId"
            :options="gradeSalaryOptions"
            :loading="optionsLoading"
            placeholder="Pilih matriks gaji..."
            :invalid="hasError"
          />
        </template>
      </FormField>

      <!-- Konfigurasi Tarif Harian -->
      <FormField
        id="penetapan-daily-rate-config"
        label="Konfigurasi Tarif Harian"
        hint="Dasar pembagi tarif harian"
      >
        <template #default="{ id, hasError }">
          <SearchableSelect
            :id="id"
            v-model="form.dailyRateConfigId"
            :options="dailyRateConfigOptions"
            :loading="optionsLoading"
            placeholder="Pilih konfigurasi tarif..."
            :invalid="hasError"
          />
        </template>
      </FormField>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <!-- Tarif Harian -->
      <FormField
        id="penetapan-daily-rate"
        label="Tarif Harian (IDR)"
        hint="Biaya per hari kerja"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model.number="form.dailyRate"
            type="number"
            min="0"
            placeholder="Contoh: 200000"
            class="w-full px-3.5 py-2 text-xs font-mono bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <!-- Tarif Jam -->
      <FormField
        id="penetapan-hourly-rate"
        label="Tarif Jam (IDR)"
        hint="Biaya per jam kerja"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model.number="form.hourlyRate"
            type="number"
            min="0"
            placeholder="Contoh: 25000"
            class="w-full px-3.5 py-2 text-xs font-mono bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <!-- Sumber Gaji -->
      <FormField
        id="penetapan-salary-source"
        label="Sumber Gaji"
        :required="true"
      >
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.salarySource"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] text-slate-700 cursor-pointer"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          >
            <option value="GRADE_MATRIX">Matriks Gaji</option>
            <option value="CONTRACT">Kontrak</option>
            <option value="MANUAL">Manual</option>
          </select>
        </template>
      </FormField>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <!-- Tipe Perubahan -->
      <FormField
        id="penetapan-change-type"
        label="Tipe Perubahan"
        :required="true"
      >
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.changeType"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] text-slate-700 cursor-pointer"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          >
            <option value="INITIAL">Awal</option>
            <option value="PERIODIC_INCREASE">Kenaikan Berkala</option>
            <option value="PROMOTION">Promosi</option>
            <option value="ADJUSTMENT">Penyesuaian</option>
            <option value="CORRECTION">Koreksi</option>
          </select>
        </template>
      </FormField>

      <!-- Status Approval -->
      <FormField
        id="penetapan-approval-status"
        label="Status Approval"
        :required="true"
      >
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.approvalStatus"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] text-slate-700 cursor-pointer"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          >
            <option value="PENDING">Belum Disetujui</option>
            <option value="APPROVED">Disetujui</option>
            <option value="REJECTED">Ditolak</option>
          </select>
        </template>
      </FormField>
    </div>

    <!-- Nomor & Tanggal Surat Keputusan -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <FormField
        id="penetapan-decree-number"
        label="Nomor SK"
        hint="Nomor Surat Keputusan penetapan gaji"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.decreeNumber"
            type="text"
            placeholder="Contoh: SK/GAJI/2024/001"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <FormField
        id="penetapan-decree-date"
        label="Tanggal SK"
        hint="Tanggal surat keputusan dikeluarkan"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.decreeDate"
            type="date"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors cursor-pointer"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>
    </div>

    <!-- Tanggal Berdasarkan -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <FormField
        id="penetapan-effective-from"
        label="Berlaku Dari"
        :required="true"
        hint="Tanggal mulai penetapan gaji berlaku"
        :error="errors.effectiveFrom"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.effectiveFrom"
            type="date"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors cursor-pointer"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <FormField
        id="penetapan-effective-to"
        label="Berlaku Sampai"
        hint="Tanggal akhir penetapan gaji (kosongkan jika masih berlaku)"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.effectiveTo"
            type="date"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors cursor-pointer"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>
    </div>

    <!-- Referensi & Catatan -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <FormField
        id="penetapan-source-reference"
        label="Referensi Sumber"
        hint="Referensi dari sistem atau dokumen sumber"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.sourceReference"
            type="text"
            placeholder="Contoh: CONTRACT-2024-001"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>

      <FormField
        id="penetapan-notes"
        label="Catatan"
        hint="Catatan tambahan mengenai penetapan gaji ini"
      >
        <template #default="{ id, hasError }">
          <textarea
            :id="id"
            v-model="form.notes"
            rows="3"
            placeholder="Masukkan catatan tambahan..."
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          />
        </template>
      </FormField>
    </div>

    <!-- Status Switch -->
    <StatusSwitch
      v-model="form.assignmentStatus"
      label="Status Penugasan Aktif"
      description="Jika dinonaktifkan, penetapan gaji ini tidak akan diikutsertakan dalam kalkulasi payroll."
    />
  </PayrollFormShell>
</template>
