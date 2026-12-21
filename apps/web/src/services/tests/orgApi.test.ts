import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { PositionInput } from '../../types/organization';
import type { AssignmentRow } from '../../types/organizationStore';
import { assignmentRepository, unitRepository } from '../orgRepositories';
import { orgApi, OrgApiError } from '../orgApi';
import { getJson } from '../../http/client';

vi.mock('../../http/client', () => ({
  getJson: vi.fn(),
}));

beforeEach(() => {
  localStorage.clear();
  vi.clearAllMocks();
  // Mock echelons API
  (getJson as any).mockResolvedValue({
    ok: true,
    data: { data: [
      { id: 'ESELON-I', code: 'ESELON-I', name: 'Eselon I', sort_order: 1 },
      { id: 'ESELON-II', code: 'ESELON-II', name: 'Eselon II', sort_order: 2 },
      { id: 'ESELON-III', code: 'ESELON-III', name: 'Kepala Bagian / Manajer', sort_order: 3 },
      { id: 'ESELON-IV', code: 'ESELON-IV', name: 'Kepala Sub Bagian / Asisten Manajer', sort_order: 4 },
    ] },
  });
});

async function capturedError(promise: Promise<unknown>): Promise<OrgApiError> {
  try {
    await promise;
  } catch (error) {
    return error as OrgApiError;
  }
  throw new Error('Expected the promise to reject');
}

const assignment = (overrides: Partial<AssignmentRow> = {}): AssignmentRow => ({
  id: 'asg-1',
  employeeId: 'emp-1',
  employeeNumber: 'EMP-001',
  fullName: 'Rina Wulandari',
  positionId: 'pos-frontend',
  officeId: 'office-kp-bdg',
  validFrom: '2024-01-01',
  validTo: '',
  ...overrides,
});

describe('orgApi units', () => {
  it('joins unit type names and counts children and positions', async () => {
    const units = await orgApi.listUnits();
    const ti = units.find((unit) => unit.id === 'unit-ti')!;
    expect(ti.unitTypeName).toBe('Departemen');
    expect(ti.childCount).toBe(2);
    expect(ti.positionCount).toBe(1);
  });

  it('normalizes codes and trims names on save', async () => {
    await orgApi.saveUnit({
      parentUnitId: 'unit-ti',
      unitTypeId: 'type-unit-tim',
      code: ' ti-fe ',
      name: ' Tim Frontend ',
      description: '',
      isActive: true,
    });
    const created = (await orgApi.listUnits()).find((unit) => unit.code === 'TI-FE')!;
    expect(created.name).toBe('Tim Frontend');
    expect(created.parentUnitId).toBe('unit-ti');
  });

  it('rejects duplicate codes and parent cycles', async () => {
    const duplicate = await capturedError(orgApi.saveUnit({
      parentUnitId: '',
      unitTypeId: 'type-unit-departemen',
      code: 'ti-app',
      name: 'Duplikat',
      description: '',
      isActive: true,
    }));
    expect(duplicate.fieldErrors.code).toBe('Kode unit sudah digunakan.');

    const cycle = await capturedError(orgApi.saveUnit({
      parentUnitId: 'unit-ti-app',
      unitTypeId: 'type-unit-departemen',
      code: 'TI',
      name: 'Teknologi Informasi',
      description: '',
      isActive: true,
    }, 'unit-ti'));
    expect(cycle.fieldErrors.parentUnitId).toBe('Unit induk tidak boleh berupa subunit dari unit ini.');
  });

  it('blocks deleting a unit with children or positions and soft-deletes a leaf', async () => {
    const withChildren = await capturedError(orgApi.deleteUnit('unit-ti'));
    expect(withChildren.message).toBe('Unit masih memiliki subunit. Pindahkan atau hapus subunit terlebih dahulu.');

    const withPositions = await capturedError(orgApi.deleteUnit('unit-keu'));
    expect(withPositions.message).toBe('Unit masih memiliki jabatan. Pindahkan atau hapus jabatannya terlebih dahulu.');

    await orgApi.saveUnit({
      parentUnitId: '',
      unitTypeId: 'type-unit-tim',
      code: 'TI-X',
      name: 'Unit Sementara',
      description: '',
      isActive: true,
    });
    const created = (await orgApi.listUnits()).find((unit) => unit.code === 'TI-X')!;
    await orgApi.deleteUnit(created.id);
    expect((await orgApi.listUnits()).some((unit) => unit.id === created.id)).toBe(false);
    expect((await unitRepository.get(created.id))?.deleted).toBe(true);
  });
});

describe('orgApi references and types', () => {
  it('returns active references and payroll echelons', async () => {
    const refs = await orgApi.getOrgReferences();
    expect(refs.unitTypes.some((type) => type.id === 'type-unit-divisi')).toBe(true);
    expect(refs.echelons.find((echelon) => echelon.id === 'ESELON-III')?.name).toBe('Kepala Bagian / Manajer');
  });

  it('excludes inactive types from references', async () => {
    await orgApi.saveType('UNIT', { code: 'PROYEK', name: 'Proyek', description: '', isActive: false });
    const refs = await orgApi.getOrgReferences();
    expect(refs.unitTypes.some((type) => type.code === 'PROYEK')).toBe(false);
  });

  it('rejects duplicate type codes and deletes only unused types', async () => {
    const duplicate = await capturedError(orgApi.saveType('UNIT', {
      code: 'divisi',
      name: 'Divisi',
      description: '',
      isActive: true,
    }));
    expect(duplicate.fieldErrors.code).toBe('Kode sudah digunakan.');

    const used = await capturedError(orgApi.deleteType('UNIT', 'type-unit-divisi'));
    expect(used.message).toBe('Jenis ini masih dipakai. Nonaktifkan saja jika tidak dipakai lagi.');

    await orgApi.saveType('UNIT', { code: 'PROYEK', name: 'Proyek', description: '', isActive: true });
    const created = (await orgApi.listTypes('UNIT')).find((type) => type.code === 'PROYEK')!;
    await orgApi.deleteType('UNIT', created.id);
    expect((await orgApi.listTypes('UNIT')).some((type) => type.id === created.id)).toBe(false);
  });
});

describe('orgApi positions', () => {
  it('joins unit, type, echelon, and holder data', async () => {
    await assignmentRepository.saveAll!([assignment()]);
    const positions = await orgApi.listPositions();
    const frontend = positions.find((position) => position.id === 'pos-frontend')!;
    expect(frontend.unitName).toBe('Divisi Pengembangan Aplikasi');
    expect(frontend.positionTypeName).toBe('Fungsional');
    expect(frontend.holderCount).toBe(1);
    expect(await orgApi.listPositionHolders('pos-frontend')).toEqual([
      { employeeId: 'emp-1', employeeNumber: 'EMP-001', fullName: 'Rina Wulandari', validFrom: '2024-01-01' },
    ]);
  });

  it('rejects a single-holder change when two people hold the position', async () => {
    await assignmentRepository.saveAll!([
      assignment({ id: 'asg-1' }),
      assignment({ id: 'asg-2', employeeId: 'emp-2', employeeNumber: 'EMP-002', fullName: 'Budi Hartono' }),
    ]);
    const position = (await orgApi.listPositions()).find((row) => row.id === 'pos-frontend')!;
    const input: PositionInput = {
      organizationUnitId: position.organizationUnitId,
      code: position.code,
      name: position.name,
      positionTypeId: position.positionTypeId,
      parentPositionId: position.parentPositionId,
      echelonId: position.echelonId,
      allowsMultipleHolders: false,
      levelLabel: position.levelLabel,
      description: position.description,
      isActive: position.isActive,
    };
    const error = await capturedError(orgApi.savePosition(input, position.id));
    expect(error.fieldErrors.allowsMultipleHolders).toBe('Jabatan ini sedang dipegang 2 pegawai, tidak bisa dibatasi satu pemegang.');
  });

  it('rejects a parent that is a descendant', async () => {
    const head = (await orgApi.listPositions()).find((row) => row.id === 'pos-hr-head')!;
    const error = await capturedError(orgApi.savePosition({
      organizationUnitId: head.organizationUnitId,
      code: head.code,
      name: head.name,
      positionTypeId: head.positionTypeId,
      parentPositionId: 'pos-payroll',
      echelonId: head.echelonId,
      allowsMultipleHolders: head.allowsMultipleHolders,
      levelLabel: head.levelLabel,
      description: head.description,
      isActive: head.isActive,
    }, head.id));
    expect(error.fieldErrors.parentPositionId).toBe('Jabatan atasan tidak boleh berupa bawahan dari jabatan ini.');
  });

  it('blocks deleting a position with children or assignments', async () => {
    const child = await capturedError(orgApi.deletePosition('pos-hr-head'));
    expect(child.message).toBe('Jabatan ini masih menjadi atasan jabatan lain.');

    await assignmentRepository.saveAll!([assignment()]);
    const assigned = await capturedError(orgApi.deletePosition('pos-frontend'));
    expect(assigned.message).toBe('Jabatan sudah dipakai pada riwayat penempatan pegawai. Nonaktifkan saja jika tidak dipakai lagi.');
  });
});

describe('orgApi offices', () => {
  it('joins region names and employee counts', async () => {
    await assignmentRepository.saveAll!([assignment()]);
    const office = (await orgApi.listOffices()).find((row) => row.id === 'office-kp-bdg')!;
    expect(office.provinceName).toBe('Jawa Barat');
    expect(office.cityName).toBe('Kota Bandung');
    expect(office.districtName).toBe('Coblong');
    expect(office.villageName).toBe('Dago');
    expect(office.employeeCount).toBe(1);
  });

  it('rejects a city outside the selected province and a district outside the city', async () => {
    const cityError = await capturedError(orgApi.saveOffice({
      officeTypeId: 'type-office-cabang',
      parentOfficeId: '',
      code: 'KC-X',
      name: 'Kantor X',
      addressLine: 'Jl. X',
      provinceId: 'prov-jabar',
      cityId: 'city-jaksel',
      districtId: '',
      villageId: '',
      phoneNumber: '',
      isActive: true,
    }));
    expect(cityError.fieldErrors.cityId).toBe('Kota/kabupaten tidak berada di provinsi yang dipilih.');

    const districtError = await capturedError(orgApi.saveOffice({
      officeTypeId: 'type-office-cabang',
      parentOfficeId: '',
      code: 'KC-Y',
      name: 'Kantor Y',
      addressLine: 'Jl. Y',
      provinceId: 'prov-jabar',
      cityId: 'city-bandung',
      districtId: 'dist-setiabudi',
      villageId: '',
      phoneNumber: '',
      isActive: true,
    }));
    expect(districtError.fieldErrors.districtId).toBe('Kecamatan tidak berada di kota/kabupaten yang dipilih.');
  });

  it('rejects making an office its own descendant', async () => {
    const head = (await orgApi.listOffices()).find((row) => row.id === 'office-kp-bdg')!;
    const error = await capturedError(orgApi.saveOffice({
      officeTypeId: head.officeTypeId,
      parentOfficeId: 'office-kc-jkt',
      code: head.code,
      name: head.name,
      addressLine: head.addressLine,
      provinceId: head.provinceId,
      cityId: head.cityId,
      districtId: head.districtId,
      villageId: head.villageId,
      phoneNumber: head.phoneNumber,
      isActive: head.isActive,
    }, head.id));
    expect(error.fieldErrors.parentOfficeId).toBe('Kantor induk tidak boleh berupa kantor di bawah kantor ini.');
  });

  it('blocks deleting an office with children or assignments', async () => {
    const child = await capturedError(orgApi.deleteOffice('office-kp-bdg'));
    expect(child.message).toBe('Kantor ini masih menjadi induk kantor lain.');

    await assignmentRepository.saveAll!([assignment({ officeId: 'office-kc-jkt' })]);
    const assigned = await capturedError(orgApi.deleteOffice('office-kc-jkt'));
    expect(assigned.message).toBe('Kantor sudah dipakai pada penempatan pegawai. Nonaktifkan saja jika tidak dipakai lagi.');
  });
});

describe('orgApi employee assignment bridge', () => {
  it('seeds real holder and office counts from employee placements', async () => {
    const positions = await orgApi.listPositions();
    expect(positions.find((position) => position.id === 'pos-frontend')!.holderCount).toBe(2);
    expect(positions.find((position) => position.id === 'pos-recruiter')!.holderCount).toBe(0);

    const offices = await orgApi.listOffices();
    expect(offices.find((office) => office.id === 'office-kp-bdg')!.employeeCount).toBe(5);
  });
});
