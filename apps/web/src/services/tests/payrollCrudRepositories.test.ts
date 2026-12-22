import { afterEach, describe, expect, it, vi } from 'vitest';

import {
  createEchelonRepository,
  createGradeRepository,
  createKomponenRepository,
  createPayrollApprovalRepository,
  createPayrollAssignmentRepository,
} from '../payrollApi';
import { clearToken } from '../session';

const jsonResponse = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status });

afterEach(() => {
  clearToken();
  vi.unstubAllGlobals();
});

describe('CRUD Komponen Gaji', () => {
  it('lists, creates, and updates salary components', async () => {
    const row = {
      id: 'c1',
      component_code: 'TUNJ',
      component_name: 'Tunjangan',
      component_type: 'EARNING',
      calculation_method: 'FIXED_AMOUNT',
      payment_nature: 'FIXED',
      is_taxable: true,
      is_active: true,
    };
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ data: [row] }))
      .mockResolvedValueOnce(jsonResponse({ ...row, id: 'c2', component_code: 'BONUS', component_name: 'Bonus' }, 201))
      .mockResolvedValueOnce(jsonResponse({ ...row, component_name: 'Tunjangan Baru' }));
    vi.stubGlobal('fetch', fetchMock);

    const repo = createKomponenRepository();
    const listed = await repo.list();
    expect(listed).toHaveLength(1);
    expect(listed[0]?.kode).toBe('TUNJ');

    const created = await repo.create({
      kode: 'BONUS',
      nama: 'Bonus',
      tipe: 'Penghasilan',
      sifat: 'Tetap',
      metode: 'Nominal Tetap',
      kenaPajak: true,
      status: 'Aktif',
    });
    expect(created.kode).toBe('BONUS');

    const updated = await repo.update('TUNJ', { nama: 'Tunjangan Baru' });
    expect(updated.nama).toBe('Tunjangan Baru');

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/salary-components',
      expect.objectContaining({ method: 'GET' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/salary-components',
      expect.objectContaining({
        method: 'POST',
        body: expect.stringContaining('"component_code":"BONUS"'),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/salary-components/c1',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ component_name: 'Tunjangan Baru' }),
      }),
    );
  });
});

describe('CRUD Grade Pegawai', () => {
  it('lists, creates, and updates pay grades', async () => {
    const row = {
      id: 'g1',
      grade_code: 'G1',
      grade_name: 'Grade 1',
      grade_order: 1,
      is_active: true,
    };
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ data: [row] }))
      .mockResolvedValueOnce(
        jsonResponse(
          { ...row, id: 'g2', grade_code: 'G2', grade_name: 'Grade 2', grade_order: 2 },
          201,
        ),
      )
      .mockResolvedValueOnce(jsonResponse({ ...row, grade_name: 'Grade 1 Baru' }));
    vi.stubGlobal('fetch', fetchMock);

    const repo = createGradeRepository();
    expect((await repo.list())[0]?.kode).toBe('G1');
    expect(
      await repo.create({
        kode: 'G2',
        nama: 'Grade 2',
        urutan: 2,
        golonganAsn: '-',
        status: 'Aktif',
      }),
    ).toMatchObject({ kode: 'G2', urutan: 2 });
    expect(await repo.update('G1', { nama: 'Grade 1 Baru' })).toMatchObject({
      nama: 'Grade 1 Baru',
    });

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/ref/pay_grades',
      expect.objectContaining({ method: 'GET' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/ref/pay_grades',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({
          grade_code: 'G2',
          grade_name: 'Grade 2',
          grade_order: 2,
          is_active: true,
        }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/ref/pay_grades/g1',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ grade_name: 'Grade 1 Baru' }),
      }),
    );
  });
});

describe('CRUD Eselon / Level Jabatan', () => {
  it('lists, creates, and updates echelons', async () => {
    const row = { id: 'e1', code: 'E1', name: 'Eselon I', sort_order: 1 };
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ data: [row] }))
      .mockResolvedValueOnce(jsonResponse({ id: 'e2', code: 'E2', name: 'Eselon II', sort_order: 2 }, 201))
      .mockResolvedValueOnce(jsonResponse({ ...row, name: 'Eselon I Baru' }));
    vi.stubGlobal('fetch', fetchMock);

    const repo = createEchelonRepository();
    expect((await repo.list())[0]?.kode).toBe('E1');
    expect(
      await repo.create({
        kode: 'E2',
        nama: 'Eselon II',
        urutan: 2,
        kategori: 'Struktural',
        status: 'Aktif',
      }),
    ).toMatchObject({ kode: 'E2', nama: 'Eselon II' });
    expect(await repo.update('E1', { nama: 'Eselon I Baru' })).toMatchObject({
      nama: 'Eselon I Baru',
    });

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/master/echelons',
      expect.objectContaining({ method: 'GET' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/master/echelons',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify({ code: 'E2', name: 'Eselon II', sort_order: 2 }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/master/echelons/e1',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ name: 'Eselon I Baru' }),
      }),
    );
  });
});

describe('CRUD Validasi & Approval', () => {
  const row = {
    id: 'a1',
    employee_id: 'emp-1',
    employee_number: 'EMP-001',
    employee_name: 'Rina',
    type: 'Cuti',
    basic_salary: 5000000,
    overtime_hours: 0,
    request_date: '2026-01-10',
    status: 'Menunggu',
    decided_at: null,
    decided_by: null,
    notes: null,
  };

  it('lists, creates, and updates payroll approvals', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ data: [row] }))
      .mockResolvedValueOnce(jsonResponse({ ...row, id: 'a2' }, 201))
      .mockResolvedValueOnce(
        jsonResponse({ ...row, status: 'Disetujui', decided_at: '2026-01-11T08:00:00Z' }),
      );
    vi.stubGlobal('fetch', fetchMock);

    const repo = createPayrollApprovalRepository();
    const listed = await repo.list();
    expect(listed[0]).toMatchObject({ id: 'a1', status: 'Menunggu', type: 'Cuti' });

    const created = await repo.create({ ...listed[0]!, id: 'a2' });
    expect(created.id).toBe('a2');

    const updated = await repo.update('a1', {
      status: 'Disetujui',
      decidedAt: '2026-01-11T08:00:00Z',
    });
    expect(updated).toMatchObject({ status: 'Disetujui', decidedAt: '2026-01-11T08:00:00Z' });

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/ref/payroll_approvals',
      expect.objectContaining({ method: 'GET' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/ref/payroll_approvals',
      expect.objectContaining({ method: 'POST' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      '/api/ref/payroll_approvals/a1',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ status: 'Disetujui', decided_at: '2026-01-11T08:00:00Z' }),
      }),
    );
  });
});

describe('CRUD Penetapan Gaji Pegawai', () => {
  const row = {
    id: 'asg-1',
    employee_id: 'emp-1',
    pay_scheme_id: 'scheme-1',
    grade_salary_id: 'matrix-1',
    base_salary: 5000000,
    hourly_rate: null,
    daily_rate: null,
    daily_rate_config_id: 'drc-1',
    salary_source: 'MANUAL',
    change_type: 'INITIAL',
    decree_number: null,
    decree_date: null,
    approval_status: 'APPROVED',
    assignment_status: 'ACTIVE',
    source_reference: null,
    notes: null,
    effective_from: '2026-01-01',
    effective_to: null,
  };

  it('lists, gets, creates, and updates pay assignments', async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(jsonResponse({ data: [row] }))
      .mockResolvedValueOnce(jsonResponse({ data: [row] }))
      .mockResolvedValueOnce(jsonResponse({ ...row, id: 'asg-2', base_salary: 6000000 }, 201))
      .mockResolvedValueOnce(
        jsonResponse({ ...row, base_salary: 5500000, assignment_status: 'INACTIVE' }),
      );
    vi.stubGlobal('fetch', fetchMock);

    const repo = createPayrollAssignmentRepository();
    const listed = await repo.list();
    expect(listed[0]).toMatchObject({
      id: 'asg-1',
      employeeId: 'emp-1',
      paySchemeId: 'scheme-1',
      gradeSalaryId: 'matrix-1',
      dailyRateConfigId: 'drc-1',
      baseSalary: 5000000,
      approvalStatus: 'APPROVED',
      assignmentStatus: 'ACTIVE',
    });

    expect(await repo.get('asg-1')).toMatchObject({ id: 'asg-1' });

    const created = await repo.create({ ...listed[0]!, id: 'asg-2', baseSalary: 6000000 });
    expect(created).toMatchObject({ id: 'asg-2', baseSalary: 6000000 });

    const updated = await repo.update('asg-1', {
      baseSalary: 5500000,
      assignmentStatus: 'INACTIVE',
    });
    expect(updated).toMatchObject({ baseSalary: 5500000, assignmentStatus: 'INACTIVE' });

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      '/api/payroll/employee_pay_assignments',
      expect.objectContaining({ method: 'GET' }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      '/api/payroll/employee_pay_assignments',
      expect.objectContaining({ method: 'GET' }),
    );
    const createCall = fetchMock.mock.calls[2]!;
    expect(createCall[0]).toBe('/api/payroll/employee_pay_assignments');
    expect(createCall[1]).toEqual(expect.objectContaining({ method: 'POST' }));
    const createBody = JSON.parse(String(createCall[1]?.body));
    expect(createBody).toMatchObject({
      employee_id: 'emp-1',
      pay_scheme_id: 'scheme-1',
      grade_salary_id: 'matrix-1',
      daily_rate_config_id: 'drc-1',
      assignment_status: 'ACTIVE',
    });
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      '/api/payroll/employee_pay_assignments/asg-1',
      expect.objectContaining({
        method: 'PUT',
        body: JSON.stringify({ base_salary: 5500000, assignment_status: 'INACTIVE' }),
      }),
    );
  });
});
