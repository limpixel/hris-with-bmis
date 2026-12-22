import { z } from 'zod';

import { deleteJson, getJson, postJson, putJson } from '../http/client';

export type CrudRow = Record<string, unknown>;

export interface CrudOption {
  value: string;
  label: string;
}

export interface CrudField {
  name: string;
  label: string;
  type?: 'text' | 'number' | 'date' | 'time' | 'datetime' | 'boolean' | 'textarea' | 'json' | 'select' | 'uuid';
  options?: CrudOption[];
  optionsEndpoint?: string;
  required?: boolean;
  placeholder?: string;
  hint?: string;
  defaultValue?: string | number | boolean;
  fullWidth?: boolean;
  labelFormatter?: (row: CrudRow) => string;
  /** Kirim nilai opsi select sebagai number (mis. approver_user_id). */
  valueType?: 'number';
}

export interface CrudColumn {
  name: string;
  label: string;
  type?: 'text' | 'boolean' | 'currency' | 'status' | 'date';
}

export interface CrudRowAction {
  label: string;
  path: string;
  tone?: 'primary' | 'success' | 'danger';
  visible?: (row: CrudRow) => boolean;
  confirm?: string;
}

export interface CrudConfig {
  key: string;
  title: string;
  subtitle: string;
  endpoint: string;
  fields: CrudField[];
  columns: CrudColumn[];
  searchFields?: string[];
  actions?: CrudRowAction[];
  addLabel?: string;
  canDelete?: boolean;
}

export interface CrudTab {
  key: string;
  label: string;
  config: CrudConfig;
}

const crudRowSchema = z.record(z.string(), z.unknown());
const crudListSchema = z.union([
  z.array(crudRowSchema),
  z.object({
    data: z.array(crudRowSchema).nullable().optional(),
    items: z.array(crudRowSchema).optional(),
    page: z.number().optional(),
    per_page: z.number().optional(),
    total: z.number().optional(),
  }),
]);

function unwrap<T>(result: { ok: true; data: T } | { ok: false; error: { message: string } }): T {
  if (!result.ok) throw new Error(result.error.message || 'Permintaan gagal diproses');
  return result.data;
}

export async function listCrudRows(endpoint: string): Promise<CrudRow[]> {
  const result = await getJson(endpoint, crudListSchema);
  const payload = unwrap(result);
  // Handle array responses (mis. /users), { data: [...] }, and { items: [...], page, ... }
  if (Array.isArray(payload)) return payload;
  return payload.data ?? payload.items ?? [];
}

export async function createCrudRow(endpoint: string, body: CrudRow): Promise<CrudRow> {
  const result = await postJson(endpoint, body, crudRowSchema);
  return unwrap(result);
}

export async function updateCrudRow(endpoint: string, id: string, body: CrudRow): Promise<CrudRow> {
  const result = await putJson(`${endpoint}/${encodeURIComponent(id)}`, body, crudRowSchema);
  return unwrap(result);
}

export async function deleteCrudRow(endpoint: string, id: string): Promise<void> {
  const result = await deleteJson(`${endpoint}/${encodeURIComponent(id)}`, z.void());
  unwrap(result);
}

export async function runCrudAction(endpoint: string, id: string, actionPath: string): Promise<void> {
  const result = await postJson(
    `${endpoint}/${encodeURIComponent(id)}/${actionPath}`,
    {},
    z.unknown(),
  );
  unwrap(result);
}

export function fieldPayload(fields: CrudField[], form: CrudRow, partial: boolean): CrudRow {
  const body: CrudRow = {};
  for (const field of fields) {
    const raw = form[field.name];
    const isBoolean = field.type === 'boolean';
    if (raw === undefined && !partial) continue;

    if (isBoolean) {
      body[field.name] = Boolean(raw);
      continue;
    }

    const empty = raw === '' || raw === null || raw === undefined;
    if (empty) {
      if (partial) body[field.name] = null;
      continue;
    }

    if (field.type === 'number' || (field.type === 'select' && field.valueType === 'number')) {
      body[field.name] = Number(raw);
    } else if (field.type === 'json') {
      try {
        body[field.name] = typeof raw === 'string' ? JSON.parse(raw) : raw;
      } catch {
        throw new Error(`Format JSON pada ${field.label} tidak valid`);
      }
    } else {
      body[field.name] = raw;
    }
  }
  return body;
}

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function validateCrudForm(fields: CrudField[], form: CrudRow): Record<string, string> {
  const errors: Record<string, string> = {};
  for (const field of fields) {
    const raw = form[field.name];
    const empty =
      field.type === 'boolean'
        ? false
        : raw === null ||
          raw === undefined ||
          (typeof raw === 'string' && raw.trim() === '');

    if (field.required && empty) {
      errors[field.name] = `${field.label} wajib diisi.`;
      continue;
    }
    if (empty) continue;

    if (field.type === 'uuid' && !uuidPattern.test(String(raw))) {
      errors[field.name] = `${field.label} harus berupa UUID yang valid.`;
    } else if (field.type === 'json') {
      try {
        JSON.parse(String(raw));
      } catch {
        errors[field.name] = `Format JSON pada ${field.label} tidak valid`;
      }
    }
  }
  return errors;
}

export function toCrudOption(row: CrudRow): CrudOption {
  const code =
    row.code ??
    row.rank_grade ??
    row.grade_code ??
    row.level_code ??
    row.office_code ??
    row.identifier_type_code ??
    row.employee_number ??
    row.category_code ??
    row.component_code ??
    row.program_code ??
    row.scheme_code ??
    row.username ??
    row.batch_code ??
    row.loan_number ??
    row.payslip_number ??
    row.batch_number ??
    row.order_number ??
    row.component_code_snapshot ??
    row.employee_code_snapshot;
  const name =
    row.name ??
    row.rank_name ??
    row.grade_name ??
    row.level_name ??
    row.full_name ??
    row.scheme_name ??
    row.category_name ??
    row.component_name ??
    row.program_name ??
    row.period_code ??
    row.identifier_last4 ??
    row.account_number_last4 ??
    row.position_range ??
    row.roster_date ??
    row.task_description ??
    row.component_name_snapshot ??
    row.employee_name_snapshot;
  const label = code && name ? `${code} - ${name}` : String(name ?? code ?? row.id ?? '');
  const value = row.id != null && row.id !== '' ? String(row.id) : label;
  return { value, label };
}

export function toCrudOptions(rows: CrudRow[], labelFormatter?: (row: CrudRow) => string): CrudOption[] {
  return rows
    .map((row) => {
      const option = toCrudOption(row);
      const label = labelFormatter ? labelFormatter(row) : option.label;
      return { row, option: { value: option.value, label } };
    })
    .filter(({ option }) => option.value !== '')
    .sort((a, b) => {
      const aOrder = Number(a.row.sort_order);
      const bOrder = Number(b.row.sort_order);
      const aHasOrder = a.row.sort_order != null && Number.isFinite(aOrder);
      const bHasOrder = b.row.sort_order != null && Number.isFinite(bOrder);
      if (aHasOrder && bHasOrder && aOrder !== bOrder) return aOrder - bOrder;
      return a.option.label.localeCompare(b.option.label, 'id');
    })
    .map(({ option }) => option);
}

export function formatCrudValue(value: unknown, type?: CrudColumn['type']): string {
  if (value === null || value === undefined || value === '') return '-';
  if (type === 'boolean') return value ? 'Aktif' : 'Nonaktif';
  if (type === 'currency') {
    const n = Number(value);
    return Number.isFinite(n)
      ? new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n)
      : String(value);
  }
  if (type === 'date') {
    const text = String(value);
    if (text.length >= 10) return text.slice(0, 10);
  }
  if (typeof value === 'boolean') return value ? 'Ya' : 'Tidak';
  const text = typeof value === 'object' ? JSON.stringify(value) : String(value);
  return text.length > 48 ? `${text.slice(0, 45)}...` : text;
}
