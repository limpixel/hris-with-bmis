import { beforeEach, describe, expect, it } from 'vitest';
import type { EmployeeQuery } from '../../types/employee';
import { employeeApi } from '../employeeApi';

const query = (overrides: Partial<EmployeeQuery> = {}): EmployeeQuery => ({
  search: '',
  unitId: '',
  statusId: '',
  typeId: '',
  page: 1,
  pageSize: 10,
  ...overrides,
});

beforeEach(() => {
  localStorage.clear();
});

describe('employeeApi listEmployees', () => {
  it('returns the first page ordered by full name', async () => {
    const page = await employeeApi.listEmployees(query());

    expect(page.total).toBe(12);
    expect(page.data).toHaveLength(10);
    expect(page.data[0]!.fullName).toBe('Ahmad Subagja');
    expect(page.data[9]!.fullName).toBe('Rina Wulandari');
  });

  it('returns the second page', async () => {
    const page = await employeeApi.listEmployees(query({ page: 2 }));

    expect(page.data.map((employee) => employee.fullName)).toEqual([
      'Rizky Pratama',
      'Siti Rahmawati',
    ]);
  });

  it('searches by name, employee number, unit, and position', async () => {
    const byName = await employeeApi.listEmployees(query({ search: 'Asep' }));
    expect(byName.total).toBe(1);
    expect(byName.data[0]!.fullName).toBe('Asep Milo');

    const byPosition = await employeeApi.listEmployees(query({ search: 'Frontend' }));
    expect(byPosition.data.map((employee) => employee.fullName)).toEqual([
      'Asep Milo',
      'Putri Maharani',
    ]);

    const byNumber = await employeeApi.listEmployees(query({ search: 'EMP-2019-0042' }));
    expect(byNumber.data.map((employee) => employee.fullName)).toEqual(['Rina Wulandari']);

    const byUnit = await employeeApi.listEmployees(query({ search: 'Divisi Infrastruktur' }));
    expect(byUnit.data.map((employee) => employee.fullName)).toEqual(['Ahmad Subagja']);
  });

  it('includes descendant units and keeps terminated employees on their last placement', async () => {
    const page = await employeeApi.listEmployees(query({ unitId: 'unit-ti' }));

    expect(page.total).toBe(7);
    expect(page.data.map((employee) => employee.fullName)).toEqual([
      'Ahmad Subagja',
      'Asep Milo',
      'Budi Raharjo',
      'Candra Wijaya',
      'Putri Maharani',
      'Rina Wulandari',
      'Rizky Pratama',
    ]);
    expect(page.data.find((employee) => employee.fullName === 'Rizky Pratama')?.positionName).toBe(
      'QA Engineer',
    );
  });

  it('combines status and type filters with AND semantics', async () => {
    const probation = await employeeApi.listEmployees(
      query({ statusId: 'ref-status-probation' }),
    );
    expect(probation.data.map((employee) => employee.fullName)).toEqual([
      'Candra Wijaya',
      'Dewi Lestari',
    ]);

    const interns = await employeeApi.listEmployees(query({ typeId: 'ref-type-intern' }));
    expect(interns.data.map((employee) => employee.fullName)).toEqual(['Putri Maharani']);

    const activeInterns = await employeeApi.listEmployees(
      query({ statusId: 'ref-status-active', typeId: 'ref-type-intern' }),
    );
    expect(activeInterns.data.map((employee) => employee.fullName)).toEqual(['Putri Maharani']);

    const probationPermanent = await employeeApi.listEmployees(
      query({ statusId: 'ref-status-probation', typeId: 'ref-type-permanent' }),
    );
    expect(probationPermanent.total).toBe(0);
  });
});

describe('employeeApi getEmployee', () => {
  it('joins the full Asep profile', async () => {
    const detail = await employeeApi.getEmployee('emp-asep');

    expect(detail).not.toBeNull();
    expect(detail!.employeeNumber).toBe('EMP-2022-0012');
    expect(detail!.person.fullName).toBe('Asep Milo');
    expect(detail!.person.provinceName).toBe('Jawa Barat');
    expect(detail!.person.cityName).toBe('Kota Bandung');
    expect(detail!.person.districtName).toBe('Coblong');
    expect(detail!.person.villageName).toBe('Dago');
    expect(detail!.person.postalCode).toBe('40135');

    const current = detail!.assignments[0]!;
    expect(current.positionName).toBe('Frontend Developer');
    expect(current.unitName).toBe('Divisi Pengembangan Aplikasi');
    expect(current.parentUnitName).toBe('Teknologi Informasi');
    expect(current.officeName).toBe('Kantor Pusat Bandung');
    expect(current.reportsToName).toBe('Lucia Maria');
    expect(current.validFrom).toBe('2022-08-01');
    expect(current.validTo).toBe('');
    expect(current.isPrimary).toBe(true);

    expect(detail!.assignments).toHaveLength(2);
    expect(detail!.identifiers).toHaveLength(3);
    expect(detail!.workHistories).toHaveLength(1);
    expect(detail!.educations).toHaveLength(1);
    expect(detail!.family).toHaveLength(2);
    expect(detail!.banks).toHaveLength(2);
  });

  it('exposes only masked last4 values for identifiers and banks', async () => {
    const detail = await employeeApi.getEmployee('emp-asep');

    expect(detail!.identifiers.map((identifier) => identifier.last4)).toEqual([
      '0001',
      '0000',
      '2001',
    ]);
    for (const identifier of detail!.identifiers) {
      expect(Object.keys(identifier).sort()).toEqual(['last4', 'typeId', 'typeName']);
    }

    const mandiri = detail!.banks.find((bank) => bank.bankName === 'Mandiri')!;
    expect(mandiri.last4).toBe('5678');
    expect(mandiri.isPrimary).toBe(true);
    expect(detail!.banks.find((bank) => bank.bankName === 'BCA')!.last4).toBe('4109');
    for (const bank of detail!.banks) {
      expect(Object.keys(bank).sort()).toEqual([
        'bankName',
        'holderName',
        'id',
        'isActive',
        'isPrimary',
        'last4',
      ]);
    }
  });

  it('keeps a resigned employee on his last placement', async () => {
    const detail = await employeeApi.getEmployee('emp-rizky');

    expect(detail?.employmentStatus.code).toBe('RESIGNED');
    expect(detail?.endDate).toBe('2025-12-31');
    expect(detail?.assignments[0]?.positionName).toBe('QA Engineer');
    expect(detail?.assignments[0]?.validTo).toBe('2025-12-31');
  });

  it('returns null for an unknown employee', async () => {
    expect(await employeeApi.getEmployee('emp-tidak-ada')).toBeNull();
  });

  it('orders assignment and work history rows newest first', async () => {
    const detail = await employeeApi.getEmployee('emp-rina');

    expect(detail!.assignments.map((assignment) => assignment.validFrom)).toEqual([
      '2019-04-01',
      '2017-06-01',
      '2015-02-02',
    ]);
  });
});

describe('employeeApi getEmployeeForUser', () => {
  it('links by account id before every fallback', async () => {
    const detail = await employeeApi.getEmployeeForUser({
      id: 'usr-employee-asep',
      email: 'other@example.com',
      nip: 'x',
      nama: 'Other',
    });

    expect(detail?.id).toBe('emp-asep');
  });

  it('falls back to work email', async () => {
    const detail = await employeeApi.getEmployeeForUser({
      id: 'unknown',
      email: 'asep@bmis.id',
      nip: 'x',
      nama: 'Other',
    });

    expect(detail?.id).toBe('emp-asep');
  });

  it('falls back to employee number and full name', async () => {
    const byNumber = await employeeApi.getEmployeeForUser({
      id: 'unknown',
      email: 'unknown@example.com',
      nip: 'EMP-2021-0014',
      nama: 'Other',
    });
    expect(byNumber?.id).toBe('emp-budi');

    const byName = await employeeApi.getEmployeeForUser({
      id: 'unknown',
      email: 'unknown@example.com',
      nip: 'x',
      nama: '  siti rahmawati ',
    });
    expect(byName?.id).toBe('emp-siti');
  });

  it('returns null when no employee matches', async () => {
    expect(
      await employeeApi.getEmployeeForUser({
        id: 'unknown',
        email: 'unknown@example.com',
        nip: 'x',
        nama: 'Nobody',
      }),
    ).toBeNull();
  });
});

describe('employeeApi getReferences', () => {
  it('returns live units, employment types, and statuses', async () => {
    const references = await employeeApi.getReferences();

    expect(references.units).toHaveLength(8);
    expect(references.units.find((unit) => unit.id === 'unit-ti-app')).toEqual({
      id: 'unit-ti-app',
      code: 'TI-APP',
      name: 'Divisi Pengembangan Aplikasi',
      parentUnitId: 'unit-ti',
    });
    expect(references.employmentTypes).toHaveLength(3);
    expect(references.employmentStatuses).toHaveLength(4);
  });
});
