import { ref } from 'vue';
import type { PayrollAssignment } from '../types/payroll';
import { payrollAssignmentRepository } from '../services/payrollRepositories';

const items = ref<PayrollAssignment[]>([]);
const loading = ref(false);
const error = ref<string | null>(null);
let initialized = false;

export function usePayrollAssignmentStore() {
  const load = async (force = false) => {
    if (initialized && !force) return;
    loading.value = true;
    error.value = null;
    try {
      items.value = await payrollAssignmentRepository.list();
      initialized = true;
    } catch (e: any) {
      error.value = e.message || 'Gagal memuat data penetapan gaji pegawai';
    } finally {
      loading.value = false;
    }
  };

  const create = async (input: PayrollAssignment) => {
    const created = await payrollAssignmentRepository.create(input);
    items.value.push(created);
    return created;
  };

  const update = async (id: string, patch: Partial<PayrollAssignment>) => {
    const updated = await payrollAssignmentRepository.update(id, patch);
    const idx = items.value.findIndex((i) => i.id === id);
    if (idx !== -1) items.value[idx] = updated;
    return updated;
  };

  return {
    items,
    loading,
    error,
    load,
    create,
    update,
  };
}
