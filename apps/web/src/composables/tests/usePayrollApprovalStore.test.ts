import { beforeEach, describe, expect, it } from 'vitest';
import { usePayrollApprovalStore } from '../usePayrollApprovalStore';

describe('payroll approval store corrupt rows', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('turns malformed rows into an error instead of crashing', async () => {
    localStorage.setItem(
      'bmis_shared_payroll_approval_v1',
      JSON.stringify([{ id: 'APR-BAD', employeeName: null }]),
    );

    const store = usePayrollApprovalStore();
    await store.load(true);

    expect(store.error.value).toBe('Data pengajuan tidak valid.');
    expect(store.items.value).toEqual([]);
  });
});
