import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  createCrudRow,
  deleteCrudRow,
  fieldPayload,
  formatCrudValue,
  listCrudRows,
  runCrudAction,
  toCrudOption,
  toCrudOptions,
  updateCrudRow,
  validateCrudForm,
  type CrudField,
} from '../genericCrud';
import { clearToken } from '../session';

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status });

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
});

describe('genericCrud requests', () => {
  it('lists rows and treats a null list as empty', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ data: [{ id: '1', name: 'A' }] }))
      .mockResolvedValueOnce(jsonResponse({ data: null }));
    vi.stubGlobal('fetch', fetchMock);

    expect(await listCrudRows('/ref/pay_schemes')).toEqual([{ id: '1', name: 'A' }]);
    expect(await listCrudRows('/ref/pay_schemes')).toEqual([]);
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/ref/pay_schemes',
      expect.objectContaining({ method: 'GET' }),
    );
  });

  it('lists rows from paginated endpoints that return items', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn<typeof fetch>().mockResolvedValue(
        jsonResponse({
          items: [{ id: '1', full_name: 'Test Employee' }],
          page: 1,
          per_page: 20,
          total: 1,
        }),
      ),
    );

    expect(await listCrudRows('/master/employees')).toEqual([
      { id: '1', full_name: 'Test Employee' },
    ]);
  });

  it('creates, updates, deletes, and runs row actions', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ id: 'row-1', name: 'Baru' }, 201))
      .mockResolvedValueOnce(jsonResponse({ id: 'row-1', name: 'Ubah' }))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
      .mockResolvedValueOnce(jsonResponse({ message: 'ok' }));
    vi.stubGlobal('fetch', fetchMock);

    expect(await createCrudRow('/bmis/leave-requests', { name: 'Baru' })).toEqual({
      id: 'row-1',
      name: 'Baru',
    });
    expect(await updateCrudRow('/bmis/leave-requests', 'row/1', { name: 'Ubah' })).toEqual({
      id: 'row-1',
      name: 'Ubah',
    });
    await deleteCrudRow('/bmis/leave-requests', 'row/1');
    await runCrudAction('/bmis/leave-requests', 'row/1', 'approve');

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/bmis/leave-requests',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ name: 'Baru' }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/bmis/leave-requests/row%2F1',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ name: 'Ubah' }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/bmis/leave-requests/row%2F1',
      expect.objectContaining({ method: 'DELETE' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      '/api/bmis/leave-requests/row%2F1/approve',
      expect.objectContaining({ method: 'POST' }),
    );
  });

  it('throws the API error message on failure', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn<typeof fetch>().mockResolvedValue(new Response('duplicate: nama', { status: 409 })),
    );

    await expect(listCrudRows('/ref/pay_schemes')).rejects.toThrow('duplicate: nama');
  });
});

describe('genericCrud helpers', () => {
  const fields: CrudField[] = [
    { name: 'name', label: 'Nama' },
    { name: 'amount', label: 'Nominal', type: 'number' },
    { name: 'active', label: 'Aktif', type: 'boolean' },
    { name: 'meta', label: 'Meta', type: 'json' },
    { name: 'effective_to', label: 'Sampai', type: 'date' },
  ];

  it('converts form values into typed payloads', () => {
    expect(
      fieldPayload(
        fields,
        { name: 'A', amount: '12.5', active: 1, meta: '{"x":1}', effective_to: '2026-01-31' },
        false,
      ),
    ).toEqual({
      name: 'A',
      amount: 12.5,
      active: true,
      meta: { x: 1 },
      effective_to: '2026-01-31',
    });

    expect(
      fieldPayload(fields, { name: '', active: false, meta: '' }, true),
    ).toEqual({
      name: null,
      amount: null,
      active: false,
      meta: null,
      effective_to: null,
    });
  });

  it('rejects invalid JSON values', () => {
    expect(() => fieldPayload(fields, { meta: '{bad' }, false)).toThrow(
      'Format JSON pada Meta tidak valid',
    );
  });

  it('validates required fields before create or update', () => {
    const requiredFields: CrudField[] = [
      { name: 'name', label: 'Nama', required: true },
      { name: 'type', label: 'Tipe', type: 'select', required: true },
      { name: 'active', label: 'Aktif', type: 'boolean', required: true },
      { name: 'note', label: 'Catatan' },
    ];

    expect(
      validateCrudForm(requiredFields, { name: '  ', type: '', active: false, note: '' }),
    ).toEqual({
      name: 'Nama wajib diisi.',
      type: 'Tipe wajib diisi.',
    });
    expect(
      validateCrudForm(requiredFields, { name: 'A', type: 'X', active: false, note: '' }),
    ).toEqual({});
  });

  it('validates UUID and JSON formats when filled', () => {
    const formatFields: CrudField[] = [
      { name: 'person_id', label: 'ID Orang', type: 'uuid', required: true },
      { name: 'meta', label: 'Meta', type: 'json' },
    ];

    expect(validateCrudForm(formatFields, { person_id: 'EMP002', meta: '{bad' })).toEqual({
      person_id: 'ID Orang harus berupa UUID yang valid.',
      meta: 'Format JSON pada Meta tidak valid',
    });
    expect(
      validateCrudForm(formatFields, {
        person_id: '11111111-1111-1111-1111-111111111111',
        meta: '{"a":1}',
      }),
    ).toEqual({});
  });

  it('formats values for table cells', () => {
    expect(formatCrudValue(null)).toBe('-');
    expect(formatCrudValue(true, 'boolean')).toBe('Aktif');
    expect(formatCrudValue(false, 'boolean')).toBe('Nonaktif');
    expect(formatCrudValue(true)).toBe('Ya');
    expect(formatCrudValue(1500000, 'currency')).toMatch(/1\.500\.000/);
    expect(formatCrudValue('2026-12-20T10:00:00Z', 'date')).toBe('2026-12-20');
    expect(formatCrudValue({ a: 1 })).toBe('{"a":1}');
    const long = formatCrudValue('x'.repeat(60));
    expect(long).toHaveLength(48);
    expect(long.endsWith('...')).toBe(true);
  });

  it('maps master rows into readable lookup options', () => {
    expect(toCrudOption({ id: '1', code: 'PNS', name: 'Pegawai Negeri Sipil' })).toEqual({
      value: 'PNS - Pegawai Negeri Sipil',
      label: 'PNS - Pegawai Negeri Sipil',
    });
    expect(toCrudOption({ id: '2', code: 'III/a', rank_name: 'Penata Muda' })).toEqual({
      value: 'III/a - Penata Muda',
      label: 'III/a - Penata Muda',
    });
    expect(toCrudOption({ id: '3', name: 'Tanpa Kode' })).toEqual({
      value: 'Tanpa Kode',
      label: 'Tanpa Kode',
    });
    expect(toCrudOption({ id: '4', grade_code: 'G1', grade_name: 'Grade 1' })).toEqual({
      value: 'G1 - Grade 1',
      label: 'G1 - Grade 1',
    });
    expect(toCrudOption({ id: '5', level_code: 'L1', level_name: 'Level 1' })).toEqual({
      value: 'L1 - Level 1',
      label: 'L1 - Level 1',
    });
    expect(toCrudOption({ id: '6', office_code: 'KTR', name: 'Kantor Pusat' })).toEqual({
      value: 'KTR - Kantor Pusat',
      label: 'KTR - Kantor Pusat',
    });
    expect(toCrudOption({ id: '7', employee_number: 'EMP001' })).toEqual({
      value: 'EMP001',
      label: 'EMP001',
    });
    expect(toCrudOption({ id: '8', employee_number: 'EMP001', full_name: 'Test Employee' })).toEqual({
      value: 'EMP001 - Test Employee',
      label: 'EMP001 - Test Employee',
    });
    expect(toCrudOption({ id: '9', component_code: 'GAJPOK', component_name: 'Gaji Pokok' })).toEqual({
      value: 'GAJPOK - Gaji Pokok',
      label: 'GAJPOK - Gaji Pokok',
    });
    expect(
      toCrudOption({ id: '10', program_code: 'JKK', program_name: 'Jaminan Kecelakaan Kerja' }),
    ).toEqual({
      value: 'JKK - Jaminan Kecelakaan Kerja',
      label: 'JKK - Jaminan Kecelakaan Kerja',
    });
    expect(toCrudOption({ id: '11', period_code: '2026-12' })).toEqual({
      value: '2026-12',
      label: '2026-12',
    });
    expect(toCrudOption({ id: '12', identifier_last4: '1234' })).toEqual({
      value: '1234',
      label: '1234',
    });
    expect(
      toCrudOption({ id: '14', identifier_type_code: 'NIK', identifier_last4: '1001' }),
    ).toEqual({
      value: 'NIK - 1001',
      label: 'NIK - 1001',
    });
    expect(toCrudOption({ id: '13', position_range: 'Head Office - Eselon I' })).toEqual({
      value: 'Head Office - Eselon I',
      label: 'Head Office - Eselon I',
    });
  });

  it('maps lookup rows in sort order and drops rows without an id', () => {
    expect(
      toCrudOptions([
        { id: '3', code: 'IV/a', name: 'Pembina', sort_order: 13 },
        { id: '1', code: 'I/a', name: 'Juru Muda', sort_order: 1 },
        { id: '2', code: 'III/a', rank_name: 'Penata Muda', sort_order: 9 },
        { code: 'X', name: 'Tanpa ID', sort_order: 2 },
      ]),
    ).toEqual([
      { value: 'I/a - Juru Muda', label: 'I/a - Juru Muda' },
      { value: 'X - Tanpa ID', label: 'X - Tanpa ID' },
      { value: 'III/a - Penata Muda', label: 'III/a - Penata Muda' },
      { value: 'IV/a - Pembina', label: 'IV/a - Pembina' },
    ]);
  });
});
