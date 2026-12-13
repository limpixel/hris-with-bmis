import { z } from 'zod';

import { getJson, postJson, putJson } from '../http/client';
import type { GradePegawai, KomponenGaji } from '../types/payroll';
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
