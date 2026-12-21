import { beforeEach, describe, expect, it, vi } from 'vitest';
import { usePayrollApprovalStore } from '../usePayrollApprovalStore';
import { getJson } from '../../http/client';

vi.mock('../../http/client', () => ({
  getJson: vi.fn(),
}));

describe('payroll approval store corrupt rows', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('turns malformed rows into an error instead of crashing', async () => {
    (getJson as any).mockResolvedValue({
      ok: true,
      data: { data: [{ id: 'APR-BAD', employeeName: null }] },
    });

    const store = usePayrollApprovalStore();
    await store.load(true);

    expect(store.error.value).toBe('Data pengajuan tidak valid.');
    expect(store.items.value).toEqual([]);
  });
});
