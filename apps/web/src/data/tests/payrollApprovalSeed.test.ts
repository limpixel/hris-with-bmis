import { describe, expect, it } from 'vitest';
import { defaultPayrollApprovalSeed } from '../payrollSeed';

describe('payroll approval seed', () => {
  it('seeds eight unique approvals with three pending, three approved, and two rejected', () => {
    expect(defaultPayrollApprovalSeed).toHaveLength(8);
    expect(new Set(defaultPayrollApprovalSeed.map((row) => row.id)).size).toBe(8);
    expect(defaultPayrollApprovalSeed.filter((row) => row.status === 'Menunggu')).toHaveLength(3);
    expect(defaultPayrollApprovalSeed.filter((row) => row.status === 'Disetujui')).toHaveLength(3);
    expect(defaultPayrollApprovalSeed.filter((row) => row.status === 'Ditolak')).toHaveLength(2);
  });

  it('gives decided rows a timestamp and cuti rows salary data', () => {
    for (const row of defaultPayrollApprovalSeed) {
      if (row.status === 'Menunggu') {
        expect(row.decidedAt).toBeNull();
      } else {
        expect(row.decidedAt).toBeTruthy();
      }
      if (row.type === 'Cuti') {
        expect(row.basicSalary).toBeGreaterThan(0);
        expect(row.overtimeHours).toBe(0);
      }
    }
  });
});
