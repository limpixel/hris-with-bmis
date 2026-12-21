export type PayrollStatus = 'Aktif' | 'Nonaktif';

export interface KomponenGaji {
  kode: string;
  nama: string;
  tipe: 'Penghasilan' | 'Beban Perusahaan' | 'Potongan';
  sifat: 'Tetap' | 'Sementara';
  metode: 'Nominal Tetap' | 'Persentase' | 'Per Hari' | 'Input';
  kenaPajak: boolean;
  status: PayrollStatus;
}

export interface GradePegawai {
  kode: string;
  nama: string;
  urutan: number;
  golonganAsn: string;
  status: PayrollStatus;
}

export interface EselonJabatan {
  kode: string;
  nama: string;
  urutan: number;
  kategori?: 'Struktural' | 'Fungsional' | 'Non-Eselon';
  status: PayrollStatus;
}

export type PayrollApprovalType = 'SPKL' | 'Cuti';
export type PayrollApprovalStatus = 'Menunggu' | 'Disetujui' | 'Ditolak';

export interface PayrollApproval {
  id: string;
  employeeId: string;
  employeeName: string;
  employeeNumber: string;
  type: PayrollApprovalType;
  basicSalary: number;
  overtimeHours: number;
  requestDate: string;
  status: PayrollApprovalStatus;
  decidedAt: string | null;
  decidedBy: string | null;
  notes: string | null;
}

export interface PayrollAssignment {
  id: string;
  employeeId: string;
  paySchemeId: string | null;
  gradeSalaryId: string | null;
  baseSalary: number;
  hourlyRate: number | null;
  dailyRate: number | null;
  dailyRateConfigId: string | null;
  salarySource: string;
  changeType: string;
  decreeNumber: string | null;
  decreeDate: string | null;
  approvalStatus: string | null;
  assignmentStatus: string | null;
  sourceReference: string | null;
  notes: string | null;
  effectiveFrom: string;
  effectiveTo: string | null;
}
