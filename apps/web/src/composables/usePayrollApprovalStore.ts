import { ref } from 'vue';
import type { PayrollApproval } from '../types/payroll';
import { payrollApprovalRepository } from '../services/payrollRepositories';

export type PayrollApprovalDecision = 'Disetujui' | 'Ditolak';

const isPayrollApproval = (value: unknown): value is PayrollApproval => {
  if (!value || typeof value !== 'object') return false;
  const row = value as Record<string, unknown>;
  return (
    typeof row.id === 'string' &&
    typeof row.employeeName === 'string' &&
    typeof row.employeeNumber === 'string' &&
    (row.type === 'SPKL' || row.type === 'Cuti') &&
    typeof row.basicSalary === 'number' &&
    typeof row.overtimeHours === 'number' &&
    typeof row.requestDate === 'string' &&
    (row.status === 'Menunggu' || row.status === 'Disetujui' || row.status === 'Ditolak') &&
    (row.decidedAt === null || typeof row.decidedAt === 'string')
  );
};

const items = ref<PayrollApproval[]>([]);
const loading = ref(false);
const error = ref<string | null>(null);
let initialized = false;

export function usePayrollApprovalStore() {
  const load = async (force = false) => {
    if (initialized && !force) return;
    loading.value = true;
    error.value = null;
    try {
      const stored = await payrollApprovalRepository.list();
      if (!Array.isArray(stored) || !stored.every(isPayrollApproval)) {
        throw new Error('Data pengajuan tidak valid.');
      }
      items.value = stored;
      initialized = true;
    } catch (e) {
      items.value = [];
      error.value = e instanceof Error ? e.message : 'Gagal memuat data pengajuan';
    } finally {
      loading.value = false;
    }
  };

  const decide = async (id: string, decision: PayrollApprovalDecision) => {
    const current = items.value.find((item) => item.id === id);
    if (!current) return null;
    if (current.status !== 'Menunggu') return current;

    const updated = await payrollApprovalRepository.update(id, {
      status: decision,
      decidedAt: new Date().toISOString(),
    });
    items.value = items.value.map((item) => (item.id === id ? updated : item));
    return updated;
  };

  return { items, loading, error, load, decide };
}
