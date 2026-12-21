<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { usePayrollAssignmentStore } from '../../composables/usePayrollAssignmentStore';
import { useToast } from '../../composables/useToast';
import PayrollFormShell from '../../components/payroll/PayrollFormShell.vue';
import FormField from '../../components/payroll/FormField.vue';
import StatusSwitch from '../../components/payroll/StatusSwitch.vue';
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
  changeType: 'BARU',
  decreeNumber: '',
  decreeDate: null,
  approvalStatus: 'BELUM_DISETUJUI',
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

onMounted(async () => {
  await assignmentStore.load();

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
    form.salarySource = target.salarySource;
    form.changeType = target.changeType;
    form.decreeNumber = target.decreeNumber || '';
    form.decreeDate = target.decreeDate;
    form.approvalStatus = target.approvalStatus;
    form.assignmentStatus =
      target.assignmentStatus === 'Aktif' || target.assignmentStatus === 'Nonaktif'
        ? target.assignmentStatus
        : 'Aktif';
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

  const cleanEmployeeId = form.employeeId.trim();
  if (!cleanEmployeeId) {
    errors.employeeId = 'ID karyawan wajib diisi.';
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

const handleSubmit = async () => {
  if (!validate()) return;

  isSubmitting.value = true;
  try {
    const payload: PayrollAssignment = {
      id: isEdit.value ? rawId.value : '',
      employeeId: form.employeeId.trim(),
      paySchemeId: form.paySchemeId.trim() || null,
      gradeSalaryId: form.gradeSalaryId.trim() || null,
      baseSalary: form.baseSalary,
      hourlyRate: form.hourlyRate,
      dailyRate: form.dailyRate,
      dailyRateConfigId: form.dailyRateConfigId.trim() || null,
      salarySource: form.salarySource,
      changeType: form.changeType,
      decreeNumber: form.decreeNumber.trim() || null,
      decreeDate: form.decreeDate,
      approvalStatus: form.approvalStatus,
      assignmentStatus: form.assignmentStatus,
      sourceReference: form.sourceReference.trim() || null,
      notes: form.notes.trim() || null,
      effectiveFrom: form.effectiveFrom,
      effectiveTo: form.effectiveTo,
    };

    if (isEdit.value) {
      await assignmentStore.update(rawId.value, payload);
      showToast(`Penetapan gaji ${payload.employeeId} berhasil diperbarui.`, 'success');
    } else {
      await assignmentStore.create(payload);
      showToast(`Penetapan gaji ${payload.employeeId} berhasil ditambahkan.`, 'success');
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
        ? `Perbarui data gaji pokok dan periode berlaku karyawan ${form.employeeId}.`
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
      <!-- ID Karyawan -->
      <FormField
        id="penetapan-employee-id"
        label="ID Karyawan"
        :required="true"
        hint="Contoh: KRY-0001"
        :error="errors.employeeId"
      >
        <template #default="{ id, hasError }">
          <input
            :id="id"
            v-model="form.employeeId"
            type="text"
            placeholder="Masukkan ID karyawan..."
            :disabled="isEdit"
            class="w-full px-3.5 py-2 text-xs font-mono bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] transition-colors uppercase disabled:bg-slate-100 disabled:text-slate-500 disabled:cursor-not-allowed"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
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
            <option value="MANUAL">Manual</option>
            <option value="MATRIX">Matriks Gaji</option>
            <option value="DECREE">Surat Keputusan</option>
          </select>
        </template>
      </FormField>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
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
            <option value="BARU">Baru</option>
            <option value="NAIK">Naik Gaji</option>
            <option value="TURUN">Turun Gaji</option>
            <option value="PINDAH">Pindah Grade</option>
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
            <option value="BELUM_DISETUJUI">Belum Disetujui</option>
            <option value="DISETUJUI">Disetujui</option>
            <option value="DITOLAK">Ditolak</option>
          </select>
        </template>
      </FormField>

      <!-- Status Penugasan -->
      <FormField
        id="penetapan-assignment-status"
        label="Status Penugasan"
        :required="true"
      >
        <template #default="{ id, hasError }">
          <select
            :id="id"
            v-model="form.assignmentStatus"
            class="w-full px-3.5 py-2 text-xs bg-white border rounded-xl focus:outline-none focus:border-[#0058BE] text-slate-700 cursor-pointer"
            :class="hasError ? 'border-rose-300 bg-rose-50/20' : 'border-slate-200'"
          >
            <option value="AKTIF">Aktif</option>
            <option value="NONAKTIF">Nonaktif</option>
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
