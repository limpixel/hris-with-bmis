import type { PayrollApproval } from '../types/payroll';
import { formatLongDate } from './employee';

export function formatRupiah(value: number): string {
  return `Rp ${new Intl.NumberFormat('id-ID').format(value)}`;
}

export function formatApprovalDate(value: string | null): string {
  if (!value) return '-';
  return formatLongDate(value.slice(0, 10));
}

const csvCell = (value: string): string =>
  /[",\r\n]/.test(value) ? `"${value.replace(/"/g, '""')}"` : value;

export function downloadPayrollApprovalCsv(
  rows: PayrollApproval[],
  filename = 'validasi-approval-payroll.csv',
): void {
  const blob = new Blob([toPayrollApprovalCsv(rows)], {
    type: 'text/csv;charset=utf-8;',
  });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement('a');
  anchor.href = url;
  anchor.download = filename;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  URL.revokeObjectURL(url);
}

export function toPayrollApprovalCsv(rows: PayrollApproval[]): string {
  const header = [
    'No',
    'Nama Pegawai',
    'NIP',
    'Jenis',
    'Gaji Pokok',
    'Lembur (Jam)',
    'Tanggal Pengajuan',
    'Status',
  ];
  const lines = rows.map((row, index) =>
    [
      String(index + 1),
      row.employeeName,
      row.employeeNumber,
      row.type,
      String(row.basicSalary),
      String(row.overtimeHours),
      row.requestDate,
      row.status,
    ]
      .map(csvCell)
      .join(','),
  );
  return [header.join(','), ...lines].join('\r\n');
}
