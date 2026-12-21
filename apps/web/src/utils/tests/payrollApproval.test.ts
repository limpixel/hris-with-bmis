import { describe, expect, it } from 'vitest';
import type { PayrollApproval } from '../../types/payroll';
import {
  formatApprovalDate,
  formatRupiah,
  toPayrollApprovalCsv,
} from '../payrollApproval';

const row: PayrollApproval = {
  id: 'APR-001',
  employeeId: 'emp-001',
  employeeName: 'Dewi, S.Pd.',
  employeeNumber: '12345',
  type: 'SPKL',
  basicSalary: 8500000,
  overtimeHours: 5,
  requestDate: '2026-12-08',
  status: 'Menunggu',
  decidedAt: null,
  decidedBy: null,
  notes: null,
};

describe('payroll approval utilities', () => {
  it('formats rupiah and approval dates', () => {
    expect(formatRupiah(8500000)).toBe('Rp 8.500.000');
    expect(formatApprovalDate('2026-12-09T09:15:00.000Z')).toBe('09 Desember 2026');
    expect(formatApprovalDate(null)).toBe('-');
  });

  it('writes a header and quotes cells containing commas', () => {
    const csv = toPayrollApprovalCsv([row]);
    expect(csv.split('\r\n')[0]).toBe(
      'No,Nama Pegawai,NIP,Jenis,Gaji Pokok,Lembur (Jam),Tanggal Pengajuan,Status',
    );
    expect(csv).toContain('"Dewi, S.Pd."');
  });

  it('doubles embedded quotes', () => {
    expect(toPayrollApprovalCsv([{ ...row, employeeName: 'Dewi "D"' }])).toContain(
      '"Dewi ""D"""',
    );
  });
});
