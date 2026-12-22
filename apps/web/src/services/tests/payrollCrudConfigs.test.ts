import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  bmisTabs,
  masterTabs,
  parameterTabs,
  pascaTabs,
  referenceTabs,
  setupGajiTabs,
} from '../../config/payrollCrudConfigs';
import {
  createCrudRow,
  deleteCrudRow,
  fieldPayload,
  listCrudRows,
  toCrudOption,
  updateCrudRow,
  type CrudField,
  type CrudTab,
} from '../genericCrud';
import { clearToken } from '../session';

const menuGroups = [
  { name: 'Referensi Payroll', tabs: referenceTabs },
  { name: 'Parameter Perhitungan', tabs: parameterTabs },
  { name: 'Setup Gaji Pegawai', tabs: setupGajiTabs },
  { name: 'Pasca Penggajian', tabs: pascaTabs },
  { name: 'Master Kepegawaian', tabs: masterTabs },
  { name: 'Presensi & Cuti BMIS', tabs: bmisTabs },
];

const allTabs = menuGroups.flatMap((group) =>
  group.tabs.map((tab) => ({
    name: `${group.name} / ${tab.label}`,
    group: group.name,
    tab,
  })),
);

function sampleValue(field: CrudField): string | number | boolean {
  switch (field.type) {
    case 'boolean':
      return true;
    case 'number':
      return 1;
    case 'date':
      return '2026-01-15';
    case 'time':
      return '08:30';
    case 'datetime':
      return '2026-01-15T08:30';
    case 'json':
      return '{"x":1}';
    case 'select':
      if (field.valueType === 'number') return 1;
      return field.options?.[0]?.value ?? 'OPTION';
    case 'uuid':
      return '11111111-1111-1111-1111-111111111111';
    default:
      return `sample-${field.name}`;
  }
}

function sampleForm(fields: CrudField[]): Record<string, string | number | boolean> {
  return Object.fromEntries(fields.map((field) => [field.name, sampleValue(field)]));
}

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status });

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
});

describe('kontrak konfigurasi CRUD menu payroll', () => {
  it('mencakup seluruh tab menu payroll', () => {
    expect(referenceTabs).toHaveLength(12);
    expect(parameterTabs).toHaveLength(9);
    expect(setupGajiTabs).toHaveLength(11);
    expect(pascaTabs).toHaveLength(18);
    expect(masterTabs).toHaveLength(13);
    expect(bmisTabs).toHaveLength(5);
    expect(allTabs).toHaveLength(68);
  });

  it('memiliki key, endpoint, field, kolom, dan aksi yang valid', () => {
    for (const group of menuGroups) {
      const keys = group.tabs.map((tab) => tab.key);
      expect(new Set(keys).size, `key unik di ${group.name}`).toBe(keys.length);
    }

    const endpoints = allTabs.map(({ tab }) => tab.config.endpoint);
    expect(new Set(endpoints).size, 'endpoint unik di seluruh menu').toBe(endpoints.length);

    for (const { name, tab } of allTabs) {
      const { config } = tab;
      expect(config.key, `${name}: config.key`).toBe(tab.key);
      expect(config.title.trim().length, `${name}: title`).toBeGreaterThan(0);
      expect(config.subtitle.trim().length, `${name}: subtitle`).toBeGreaterThan(0);
      expect(config.endpoint, `${name}: endpoint`).toMatch(
        /^\/(?:ref|master|payroll|bmis)\/[a-z0-9_-]+$/,
      );
      expect(config.fields.length, `${name}: fields`).toBeGreaterThan(0);
      expect(config.columns.length, `${name}: columns`).toBeGreaterThan(0);

      const fieldNames = config.fields.map((field) => field.name);
      expect(new Set(fieldNames).size, `${name}: field unik`).toBe(fieldNames.length);
      for (const field of config.fields) {
        expect(field.label.trim().length, `${name}: label ${field.name}`).toBeGreaterThan(0);
        if (field.type === 'select' && !field.optionsEndpoint) {
          expect(field.options?.length ?? 0, `${name}: opsi ${field.name}`).toBeGreaterThan(0);
          const values = (field.options ?? []).map((option) => option.value);
          expect(new Set(values).size, `${name}: opsi unik ${field.name}`).toBe(values.length);
        }
        if (field.optionsEndpoint) {
          expect(field.optionsEndpoint, `${name}: endpoint opsi ${field.name}`).toMatch(
            /^\/(?:(?:ref|master|payroll|bmis)\/[a-z0-9_-]+|salary-components|users)$/,
          );
        }
      }

      const columnNames = config.columns.map((column) => column.name);
      expect(new Set(columnNames).size, `${name}: kolom unik`).toBe(columnNames.length);
      for (const column of config.columns) {
        expect(fieldNames, `${name}: kolom ${column.name}`).toContain(column.name);
        expect(column.label.trim().length, `${name}: label kolom ${column.name}`).toBeGreaterThan(0);
      }

      for (const action of config.actions ?? []) {
        expect(action.label.trim().length, `${name}: label aksi`).toBeGreaterThan(0);
        expect(action.path, `${name}: path aksi`).toMatch(/^[a-z0-9_-]+$/);
        if (action.visible) expect(typeof action.visible).toBe('function');
      }
    }
  });

  it('memuat pilihan tipe, status, dan golongan pegawai dari endpoint master', () => {
    const employees = masterTabs.find((tab) => tab.key === 'employees')!;
    const fields = Object.fromEntries(
      employees.config.fields.map((field) => [field.name, field]),
    );

    expect(fields.person_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/master/people',
      required: true,
    });
    expect(fields.employee_number).toMatchObject({
      placeholder: 'Contoh: EMP002',
      required: true,
    });
    expect(fields.employment_type_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/master/employment_types',
      required: true,
    });
    expect(fields.employment_status_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/master/employment_statuses',
      required: true,
    });
    expect(fields.civil_service_rank_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/master/civil_service_ranks',
      required: true,
    });
    expect(fields.start_date).toMatchObject({ required: true });
    expect(fields.end_date?.required).toBeUndefined();
  });

  it('memuat pilihan grade, level, kantor, dan pegawai dari endpoint sumbernya', () => {
    const tab = setupGajiTabs.find((item) => item.key === 'grade-level-employee')!;
    const fields = Object.fromEntries(tab.config.fields.map((field) => [field.name, field]));

    expect(fields.employee_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/master/employees',
      required: true,
    });
    expect(fields.grade_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/ref/pay_grades',
      required: true,
    });
    expect(fields.job_level_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/ref/job_levels',
      required: true,
    });
    expect(fields.office_id).toMatchObject({
      type: 'select',
      optionsEndpoint: '/master/offices',
      required: true,
    });
  });

  it('tab setup gaji tidak menampilkan ID mentah: semua referensi berupa pilihan nama', () => {
    for (const tab of setupGajiTabs) {
      for (const field of tab.config.fields) {
        const where = `${tab.label}: ${field.name}`;
        expect(field.type, where).not.toBe('uuid');
        expect(field.label, where).not.toMatch(/\bID\b|\(UUID\)/);
        if (field.name.endsWith('_id')) {
          expect(field.type, where).toBe('select');
          expect(Boolean(field.optionsEndpoint || field.options?.length), where).toBe(true);
        }
      }
      for (const column of tab.config.columns) {
        expect(column.label, `${tab.label}: ${column.name}`).not.toMatch(/\bID\b|\(UUID\)/);
      }
    }
  });

  it('tab pasca penggajian dan BMIS tidak menampilkan ID mentah: semua referensi berupa pilihan nama', () => {
    for (const tab of [...pascaTabs, ...bmisTabs]) {
      for (const field of tab.config.fields) {
        const where = `${tab.label}: ${field.name}`;
        expect(field.type, where).not.toBe('uuid');
        expect(field.label, where).not.toMatch(/\bID\b|\(UUID\)/);
        if (field.name.endsWith('_id')) {
          expect(field.type, where).toBe('select');
          expect(Boolean(field.optionsEndpoint || field.options?.length), where).toBe(true);
        }
      }
      for (const column of tab.config.columns) {
        expect(column.label, `${tab.label}: ${column.name}`).not.toMatch(/\bID\b|\(UUID\)/);
      }
    }
  });

  it('membaca daftar user berbentuk array dan memakai username sebagai label', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn<typeof fetch>().mockResolvedValue(jsonResponse([{ id_user: 4, username: 'admin' }])),
    );
    const rows = await listCrudRows('/users');
    expect(rows).toEqual([{ id_user: 4, username: 'admin' }]);
    expect(toCrudOption(rows[0]!)).toEqual({ value: 'admin', label: 'admin' });
  });

  it('semua tab master punya field wajib sehingga form kosong tidak bisa dibuat', () => {
    for (const tab of masterTabs) {
      expect(
        tab.config.fields.some((field) => field.required),
        `${tab.label} harus punya minimal satu field wajib`,
      ).toBe(true);
    }
  });

  it('menyembunyikan hapus pada log run dan menampilkan aksi BMIS sesuai status', () => {
    const runLogs = pascaTabs.find((tab) => tab.key === 'run-logs');
    expect(runLogs?.config.canDelete).toBe(false);

    const leave = bmisTabs.find((tab) => tab.key === 'leave-requests')!;
    const leaveActions = Object.fromEntries((leave.config.actions ?? []).map((a) => [a.path, a]));
    expect(leaveActions.submit!.visible?.({ current_status: 'DRAFT' })).toBe(true);
    expect(leaveActions.submit!.visible?.({ current_status: 'SUBMITTED' })).toBe(false);
    expect(leaveActions.approve!.visible?.({ current_status: 'SUBMITTED' })).toBe(true);
    expect(leaveActions.reject!.visible?.({ current_status: 'SUBMITTED' })).toBe(true);
    expect(leaveActions.cancel!.visible?.({ current_status: 'SUBMITTED' })).toBe(true);
    expect(leaveActions.approve!.visible?.({ current_status: 'DRAFT' })).toBe(false);

    const overtime = bmisTabs.find((tab) => tab.key === 'overtime-assignments')!;
    const overtimeActions = Object.fromEntries(
      (overtime.config.actions ?? []).map((a) => [a.path, a]),
    );
    expect(overtimeActions.verify!.visible?.({ status: 'COMPLETED' })).toBe(true);
    expect(overtimeActions.verify!.visible?.({ status: 'PLANNED' })).toBe(false);
    expect(overtimeActions.reject!.visible?.({ status: 'PLANNED' })).toBe(true);
    expect(overtimeActions.reject!.visible?.({ status: 'VERIFIED' })).toBe(false);
    expect(overtimeActions.lock!.visible?.({ status: 'VERIFIED', is_locked: false })).toBe(true);
    expect(overtimeActions.lock!.visible?.({ status: 'VERIFIED', is_locked: true })).toBe(false);
  });
});

describe('CRUD setiap fitur menu payroll', () => {
  it.each(allTabs)('$name', async ({ tab }) => {
    const { config } = tab;
    const payload = fieldPayload(config.fields, sampleForm(config.fields), false);
    const canDelete = config.canDelete !== false;

    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ data: [{ id: 'existing-1' }] }))
      .mockResolvedValueOnce(jsonResponse({ id: 'row-1', ...payload }, 201))
      .mockResolvedValueOnce(jsonResponse({ id: 'row-1', ...payload }))
      .mockResolvedValueOnce(new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', fetchMock);

    expect(await listCrudRows(config.endpoint)).toEqual([{ id: 'existing-1' }]);
    expect(await createCrudRow(config.endpoint, payload)).toMatchObject({ id: 'row-1' });
    expect(await updateCrudRow(config.endpoint, 'row-1', payload)).toMatchObject({ id: 'row-1' });
    if (canDelete) await deleteCrudRow(config.endpoint, 'row-1');

    const calls = fetchMock.mock.calls;
    expect(calls).toHaveLength(canDelete ? 4 : 3);
    expect(calls[0]?.[0]).toBe(`/api${config.endpoint}`);
    expect(calls[0]?.[1]?.method).toBe('GET');

    expect(calls[1]?.[0]).toBe(`/api${config.endpoint}`);
    expect(calls[1]?.[1]?.method).toBe('POST');
    expect(JSON.parse(String(calls[1]?.[1]?.body))).toEqual(payload);

    expect(calls[2]?.[0]).toBe(`/api${config.endpoint}/row-1`);
    expect(calls[2]?.[1]?.method).toBe('PUT');
    expect(JSON.parse(String(calls[2]?.[1]?.body))).toEqual(payload);

    if (canDelete) {
      expect(calls[3]?.[0]).toBe(`/api${config.endpoint}/row-1`);
      expect(calls[3]?.[1]?.method).toBe('DELETE');
    }
  });
});
