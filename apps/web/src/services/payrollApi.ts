import { z } from 'zod';

import { getJson, postJson, putJson } from '../http/client';
import type { GradePegawai, KomponenGaji, EselonJabatan, PayrollApproval, PayrollAssignment } from '../types/payroll';
import type { Repository } from './repository';

// ── Kontrak API (snake_case) ─────────────────────────────────────────────

const salaryComponentSchema = z.object({
  id: z.string(),
  component_code: z.string(),
  component_name: z.string(),
  component_type: z.string(),
  calculation_method: z.string(),
  payment_nature: z.string(),
  is_taxable: z.boolean(),
  is_active: z.boolean(),
});

const salaryComponentListSchema = z.object({ data: z.array(salaryComponentSchema).nullable() });

const payGradeSchema = z.object({
  id: z.string(),
  grade_code: z.string(),
  grade_name: z.string(),
  grade_order: z.number(),
  is_active: z.boolean(),
});

const payGradeListSchema = z.object({ data: z.array(payGradeSchema).nullable() });

type SalaryComponentRow = z.infer<typeof salaryComponentSchema>;
type PayGradeRow = z.infer<typeof payGradeSchema>;

// ── Pemetaan UI ↔ API ────────────────────────────────────────────────────

const TIPE_TO_API: Record<KomponenGaji['tipe'], string> = {
  Penghasilan: 'EARNING',
  'Beban Perusahaan': 'EMPLOYER_COST',
  Potongan: 'DEDUCTION',
};

const METODE_TO_API: Record<KomponenGaji['metode'], string> = {
  'Nominal Tetap': 'FIXED_AMOUNT',
  Persentase: 'PERCENTAGE',
  'Per Hari': 'PER_DAY',
  Input: 'INPUT',
};

export function komponenFromApi(row: SalaryComponentRow): KomponenGaji {
  return {
    kode: row.component_code,
    nama: row.component_name,
    tipe:
      row.component_type === 'DEDUCTION'
        ? 'Potongan'
        : row.component_type === 'EMPLOYER_COST'
          ? 'Beban Perusahaan'
          : 'Penghasilan',
    sifat: row.payment_nature === 'TEMPORARY' ? 'Sementara' : 'Tetap',
    // The form only knows four methods; FORMULA/PER_HOUR fall back to the
    // closest fixed-amount option.
    metode:
      row.calculation_method === 'PERCENTAGE'
        ? 'Persentase'
        : row.calculation_method === 'PER_DAY'
          ? 'Per Hari'
          : row.calculation_method === 'INPUT'
            ? 'Input'
            : 'Nominal Tetap',
    kenaPajak: row.is_taxable,
    status: row.is_active ? 'Aktif' : 'Nonaktif',
  };
}

export function komponenToApi(item: Partial<KomponenGaji>, create: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  if (item.kode !== undefined) body.component_code = item.kode;
  if (item.nama !== undefined) body.component_name = item.nama;
  if (item.tipe !== undefined) body.component_type = TIPE_TO_API[item.tipe];
  if (item.sifat !== undefined) body.payment_nature = item.sifat === 'Sementara' ? 'TEMPORARY' : 'FIXED';
  if (item.metode !== undefined) body.calculation_method = METODE_TO_API[item.metode];
  if (item.kenaPajak !== undefined) body.is_taxable = item.kenaPajak;
  if (item.status !== undefined) body.is_active = item.status === 'Aktif';
  // effective_from is NOT NULL and has no default in the database.
  if (create) body.effective_from = new Date().toISOString().slice(0, 10);
  return body;
}

export function gradeFromApi(row: PayGradeRow): GradePegawai {
  return {
    kode: row.grade_code,
    nama: row.grade_name,
    urutan: row.grade_order,
    // The API has no civil-service-rank grouping yet.
    golonganAsn: '-',
    status: row.is_active ? 'Aktif' : 'Nonaktif',
  };
}

export function gradeToApi(item: Partial<GradePegawai>, _create: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  if (item.kode !== undefined) body.grade_code = item.kode;
  if (item.nama !== undefined) body.grade_name = item.nama;
  if (item.urutan !== undefined) body.grade_order = Number(item.urutan);
  if (item.status !== undefined) body.is_active = item.status === 'Aktif';
  return body;
}

// ── Repository API-backed ────────────────────────────────────────────────

function normalize(code: string): string {
  return code.trim().toLowerCase();
}

function fail(message: string): never {
  throw new Error(message);
}

export function createKomponenRepository(): Repository<KomponenGaji> {
  const idByCode = new Map<string, string>();

  const list = async (): Promise<KomponenGaji[]> => {
    const result = await getJson('/salary-components', salaryComponentListSchema);
    if (!result.ok) fail(result.error.message);
    idByCode.clear();
    const items = (result.data.data ?? []).map((row) => {
      idByCode.set(normalize(row.component_code), row.id);
      return komponenFromApi(row);
    });
    return items;
  };

  const resolveId = async (kode: string): Promise<string> => {
    const known = idByCode.get(normalize(kode));
    if (known) return known;
    await list();
    return idByCode.get(normalize(kode)) ?? fail(`Komponen ${kode} tidak ditemukan.`);
  };

  return {
    list,
    async get(kode) {
      const items = await list();
      return items.find((item) => normalize(item.kode) === normalize(kode)) ?? null;
    },
    async create(item) {
      const result = await postJson('/salary-components', komponenToApi(item, true), salaryComponentSchema);
      if (!result.ok) fail(result.error.message);
      idByCode.set(normalize(result.data.component_code), result.data.id);
      return komponenFromApi(result.data);
    },
    async update(kode, patch) {
      const id = await resolveId(kode);
      const result = await putJson(`/salary-components/${id}`, komponenToApi(patch, false), salaryComponentSchema);
      if (!result.ok) fail(result.error.message);
      return komponenFromApi(result.data);
    },
  };
}

export function createGradeRepository(): Repository<GradePegawai> {
  const idByCode = new Map<string, string>();

  const list = async (): Promise<GradePegawai[]> => {
    const result = await getJson('/ref/pay_grades', payGradeListSchema);
    if (!result.ok) fail(result.error.message);
    idByCode.clear();
    const items = (result.data.data ?? []).map((row) => {
      idByCode.set(normalize(row.grade_code), row.id);
      return gradeFromApi(row);
    });
    return items;
  };

  const resolveId = async (kode: string): Promise<string> => {
    const known = idByCode.get(normalize(kode));
    if (known) return known;
    await list();
    return idByCode.get(normalize(kode)) ?? fail(`Grade ${kode} tidak ditemukan.`);
  };

  return {
    list,
    async get(kode) {
      const items = await list();
      return items.find((item) => normalize(item.kode) === normalize(kode)) ?? null;
    },
    async create(item) {
      const result = await postJson('/ref/pay_grades', gradeToApi(item, true), payGradeSchema);
      if (!result.ok) fail(result.error.message);
      idByCode.set(normalize(result.data.grade_code), result.data.id);
      return gradeFromApi(result.data);
    },
    async update(kode, patch) {
      const id = await resolveId(kode);
      const result = await putJson(`/ref/pay_grades/${id}`, gradeToApi(patch, false), payGradeSchema);
      if (!result.ok) fail(result.error.message);
      return gradeFromApi(result.data);
    },
  };
}

// ── Echelon Schema & Repository ────────────────────────────────────────────
const echelonSchema = z.object({
  id: z.string(),
  code: z.string(),
  name: z.string(),
  sort_order: z.number(),
});

const echelonListSchema = z.object({ data: z.array(echelonSchema).nullable() });

type EchelonRow = z.infer<typeof echelonSchema>;

function echelonFromApi(row: EchelonRow): EselonJabatan {
  return {
    kode: row.code,
    nama: row.name,
    urutan: row.sort_order,
    kategori: 'Non-Eselon',
    status: 'Aktif',
  };
}

function echelonToApi(item: Partial<EselonJabatan>, _create: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  if (item.kode !== undefined) body.code = item.kode;
  if (item.nama !== undefined) body.name = item.nama;
  if (item.urutan !== undefined) body.sort_order = Number(item.urutan);
  return body;
}

export function createEchelonRepository(): Repository<EselonJabatan> {
  const idByCode = new Map<string, string>();

  const list = async (): Promise<EselonJabatan[]> => {
    const result = await getJson('/master/echelons', echelonListSchema);
    if (!result.ok) fail(result.error.message);
    idByCode.clear();
    const items = (result.data.data ?? []).map((row) => {
      idByCode.set(normalize(row.code), row.id);
      return echelonFromApi(row);
    });
    return items;
  };

  const resolveId = async (kode: string): Promise<string> => {
    const known = idByCode.get(normalize(kode));
    if (known) return known;
    await list();
    return idByCode.get(normalize(kode)) ?? fail(`Eselon ${kode} tidak ditemukan.`);
  };

  return {
    list,
    async get(kode) {
      const items = await list();
      return items.find((item) => normalize(item.kode) === normalize(kode)) ?? null;
    },
    async create(item) {
      const result = await postJson('/master/echelons', echelonToApi(item, true), echelonSchema);
      if (!result.ok) fail(result.error.message);
      idByCode.set(normalize(result.data.code), result.data.id);
      return echelonFromApi(result.data);
    },
    async update(kode, patch) {
      const id = await resolveId(kode);
      const result = await putJson(`/master/echelons/${id}`, echelonToApi(patch, false), echelonSchema);
      if (!result.ok) fail(result.error.message);
      return echelonFromApi(result.data);
    },
  };
}

// ── Payroll Approval Schema & Repository ───────────────────────────────────
const payrollApprovalSchema = z.object({
  id: z.string(),
  employee_id: z.string(),
  employee_number: z.string(),
  employee_name: z.string(),
  type: z.string(),
  basic_salary: z.number(),
  overtime_hours: z.number(),
  request_date: z.string(),
  status: z.string(),
  decided_at: z.string().nullable().optional(),
  decided_by: z.string().nullable().optional(),
  notes: z.string().nullable().optional(),
});

const payrollApprovalListSchema = z.object({ data: z.array(payrollApprovalSchema).nullable() });

type PayrollApprovalRow = z.infer<typeof payrollApprovalSchema>;

function approvalFromApi(row: PayrollApprovalRow): PayrollApproval {
  return {
    id: row.id,
    employeeId: row.employee_id,
    employeeNumber: row.employee_number,
    employeeName: row.employee_name,
    type: row.type as 'SPKL' | 'Cuti',
    basicSalary: row.basic_salary,
    overtimeHours: row.overtime_hours,
    requestDate: row.request_date,
    status: row.status as 'Menunggu' | 'Disetujui' | 'Ditolak',
    decidedAt: row.decided_at ?? null,
    decidedBy: row.decided_by ?? null,
    notes: row.notes ?? null,
  };
}

function approvalToApi(item: Partial<PayrollApproval>, _create: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  if (item.employeeId !== undefined) body.employee_id = item.employeeId;
  if (item.employeeNumber !== undefined) body.employee_number = item.employeeNumber;
  if (item.employeeName !== undefined) body.employee_name = item.employeeName;
  if (item.type !== undefined) body.type = item.type;
  if (item.basicSalary !== undefined) body.basic_salary = item.basicSalary;
  if (item.overtimeHours !== undefined) body.overtime_hours = item.overtimeHours;
  if (item.requestDate !== undefined) body.request_date = item.requestDate;
  if (item.status !== undefined) body.status = item.status;
  if (item.decidedAt !== undefined) body.decided_at = item.decidedAt;
  if (item.decidedBy !== undefined) body.decided_by = item.decidedBy;
  if (item.notes !== undefined) body.notes = item.notes;
  return body;
}

export function createPayrollApprovalRepository(): Repository<PayrollApproval> {
  const idByCode = new Map<string, string>();

  const list = async (): Promise<PayrollApproval[]> => {
    const result = await getJson('/ref/payroll_approvals', payrollApprovalListSchema);
    if (!result.ok) fail(result.error.message);
    idByCode.clear();
    const items = (result.data.data ?? []).map((row) => {
      idByCode.set(row.id, row.id);
      return approvalFromApi(row);
    });
    return items;
  };

  return {
    list,
    async get(id) {
      const items = await list();
      return items.find((item) => item.id === id) ?? null;
    },
    async create(item) {
      const result = await postJson('/ref/payroll_approvals', approvalToApi(item, true), payrollApprovalSchema);
      if (!result.ok) fail(result.error.message);
      return approvalFromApi(result.data);
    },
    async update(id, patch) {
      const result = await putJson(`/ref/payroll_approvals/${id}`, approvalToApi(patch, false), payrollApprovalSchema);
      if (!result.ok) fail(result.error.message);
      return approvalFromApi(result.data);
    },
  };
}

// ── Payroll Assignment Schema & Repository ───────────────────────────────────

const payrollAssignmentSchema = z.object({
  id: z.string(),
  employee_id: z.string(),
  pay_scheme_id: z.string().nullable(),
  grade_salary_id: z.string().nullable(),
  base_salary: z.number(),
  hourly_rate: z.number().nullable(),
  daily_rate: z.number().nullable(),
  daily_rate_config_id: z.string().nullable(),
  salary_source: z.string(),
  change_type: z.string(),
  decree_number: z.string().nullable(),
  decree_date: z.string().nullable().optional(),
  approval_status: z.string().nullable(),
  assignment_status: z.string().nullable(),
  source_reference: z.string().nullable(),
  notes: z.string().nullable(),
  effective_from: z.string(),
  effective_to: z.string().nullable(),
});

const payrollAssignmentListSchema = z.object({ data: z.array(payrollAssignmentSchema).nullable() });

type PayrollAssignmentRow = z.infer<typeof payrollAssignmentSchema>;

function payrollAssignmentFromApi(row: PayrollAssignmentRow): PayrollAssignment {
  return {
    id: row.id,
    employeeId: row.employee_id,
    paySchemeId: row.pay_scheme_id,
    gradeSalaryId: row.grade_salary_id,
    baseSalary: row.base_salary,
    hourlyRate: row.hourly_rate,
    dailyRate: row.daily_rate,
    dailyRateConfigId: row.daily_rate_config_id,
    salarySource: row.salary_source,
    changeType: row.change_type,
    decreeNumber: row.decree_number,
    decreeDate: row.decree_date ?? null,
    approvalStatus: row.approval_status,
    assignmentStatus: row.assignment_status,
    sourceReference: row.source_reference,
    notes: row.notes,
    effectiveFrom: row.effective_from,
    effectiveTo: row.effective_to,
  };
}

function payrollAssignmentToApi(item: Partial<PayrollAssignment>, _create: boolean): Record<string, unknown> {
  const body: Record<string, unknown> = {};
  if (item.employeeId !== undefined) body.employee_id = item.employeeId;
  if (item.paySchemeId !== undefined) body.pay_scheme_id = item.paySchemeId;
  if (item.gradeSalaryId !== undefined) body.grade_salary_id = item.gradeSalaryId;
  if (item.baseSalary !== undefined) body.base_salary = item.baseSalary;
  if (item.hourlyRate !== undefined) body.hourly_rate = item.hourlyRate;
  if (item.dailyRate !== undefined) body.daily_rate = item.dailyRate;
  if (item.dailyRateConfigId !== undefined) body.daily_rate_config_id = item.dailyRateConfigId;
  if (item.salarySource !== undefined) body.salary_source = item.salarySource;
  if (item.changeType !== undefined) body.change_type = item.changeType;
  if (item.decreeNumber !== undefined) body.decree_number = item.decreeNumber;
  if (item.decreeDate !== undefined) body.decree_date = item.decreeDate;
  if (item.approvalStatus !== undefined) body.approval_status = item.approvalStatus;
  if (item.assignmentStatus !== undefined) body.assignment_status = item.assignmentStatus;
  if (item.sourceReference !== undefined) body.source_reference = item.sourceReference;
  if (item.notes !== undefined) body.notes = item.notes;
  if (item.effectiveFrom !== undefined) body.effective_from = item.effectiveFrom;
  if (item.effectiveTo !== undefined) body.effective_to = item.effectiveTo;
  return body;
}

export function createPayrollAssignmentRepository(): Repository<PayrollAssignment> {
  const list = async (): Promise<PayrollAssignment[]> => {
    const result = await getJson('/payroll/employee_pay_assignments', payrollAssignmentListSchema);
    if (!result.ok) fail(result.error.message);
    return (result.data.data ?? []).map((row) => payrollAssignmentFromApi(row));
  };

  return {
    list,
    async get(id) {
      const items = await list();
      return items.find((item) => item.id === id) ?? null;
    },
    async create(item) {
      const result = await postJson('/payroll/employee_pay_assignments', payrollAssignmentToApi(item, true), payrollAssignmentSchema);
      if (!result.ok) fail(result.error.message);
      return payrollAssignmentFromApi(result.data);
    },
    async update(id, patch) {
      const result = await putJson(`/payroll/employee_pay_assignments/${id}`, payrollAssignmentToApi(patch, false), payrollAssignmentSchema);
      if (!result.ok) fail(result.error.message);
      return payrollAssignmentFromApi(result.data);
    },
  };
}
