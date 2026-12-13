import type {
  Office,
  OfficeInput,
  OrgReferences,
  OrgUnit,
  OrgUnitInput,
  Position,
  PositionHolder,
  PositionInput,
  TypeInput,
  TypeItem,
  TypeKind,
} from '../types/organization';
import type { AssignmentRow, OfficeRow, PositionRow, TypeRow, UnitRow } from '../types/organizationStore';
import type { Repository } from './repository';
import {
  assignmentRepository,
  officeRepository,
  officeTypeRepository,
  positionRepository,
  positionTypeRepository,
  unitRepository,
  unitTypeRepository,
} from './orgRepositories';
import { eselonRepository } from './payrollRepositories';
import { defaultCities, defaultDistricts, defaultProvinces, defaultVillages } from '../data/organizationSeed';
import { createsCycle, todayIso } from '../utils/organization';
import { isBlank, isPhone } from '../utils/validators';
import { newId } from '../utils/id';

export class OrgApiError extends Error {
  readonly fieldErrors: Record<string, string>;

  constructor(message: string, fieldErrors: Record<string, string> = {}) {
    super(message);
    this.name = 'OrgApiError';
    this.fieldErrors = fieldErrors;
  }
}

export interface OrgApi {
  getOrgReferences(): Promise<OrgReferences>;
  listTypes(kind: TypeKind): Promise<TypeItem[]>;
  saveType(kind: TypeKind, input: TypeInput, id?: string): Promise<void>;
  deleteType(kind: TypeKind, id: string): Promise<void>;
  listUnits(): Promise<OrgUnit[]>;
  saveUnit(input: OrgUnitInput, id?: string): Promise<void>;
  deleteUnit(id: string): Promise<void>;
  listPositions(): Promise<Position[]>;
  listPositionHolders(positionId: string): Promise<PositionHolder[]>;
  savePosition(input: PositionInput, id?: string): Promise<void>;
  deletePosition(id: string): Promise<void>;
  listOffices(): Promise<Office[]>;
  saveOffice(input: OfficeInput, id?: string): Promise<void>;
  deleteOffice(id: string): Promise<void>;
}

const live = <T extends { deleted: boolean }>(rows: T[]): T[] => rows.filter((row) => !row.deleted);
const norm = (value: string): string => value.trim().toLowerCase();

function typeRepository(kind: TypeKind): Repository<TypeRow> {
  if (kind === 'OFFICE') return officeTypeRepository;
  if (kind === 'POSITION') return positionTypeRepository;
  return unitTypeRepository;
}

function typeName(rows: TypeRow[], id: string): string {
  return rows.find((row) => row.id === id)?.name ?? '-';
}

async function typeUsage(kind: TypeKind, id: string): Promise<number> {
  if (kind === 'UNIT') return live(await unitRepository.list()).filter((row) => row.unitTypeId === id).length;
  if (kind === 'OFFICE') return live(await officeRepository.list()).filter((row) => row.officeTypeId === id).length;
  return live(await positionRepository.list()).filter((row) => row.positionTypeId === id).length;
}

function heldNow(assignment: AssignmentRow): boolean {
  const today = todayIso();
  return (!assignment.validFrom || assignment.validFrom <= today) && (!assignment.validTo || assignment.validTo >= today);
}

function holdersOf(assignments: AssignmentRow[], positionId: string): AssignmentRow[] {
  return assignments.filter((assignment) => assignment.positionId === positionId && heldNow(assignment));
}

function distinctEmployees(assignments: AssignmentRow[]): Set<string> {
  return new Set(assignments.map((assignment) => assignment.employeeId));
}

function assertRegion(input: OfficeInput, errors: Record<string, string>): void {
  if (isBlank(input.provinceId)) {
    errors.provinceId = 'Provinsi wajib dipilih.';
    return;
  }
  if (!defaultProvinces.some((province) => province.id === input.provinceId)) {
    errors.provinceId = 'Provinsi wajib dipilih.';
    return;
  }
  if (isBlank(input.cityId)) {
    errors.cityId = 'Kota/kabupaten wajib dipilih.';
    return;
  }
  const city = defaultCities.find((row) => row.id === input.cityId);
  if (!city || city.provinceId !== input.provinceId) {
    errors.cityId = 'Kota/kabupaten tidak berada di provinsi yang dipilih.';
    return;
  }
  if (input.districtId) {
    const district = defaultDistricts.find((row) => row.id === input.districtId);
    if (!district || district.cityId !== input.cityId) {
      errors.districtId = 'Kecamatan tidak berada di kota/kabupaten yang dipilih.';
      return;
    }
  }
  if (input.villageId) {
    const village = defaultVillages.find((row) => row.id === input.villageId);
    if (!village || village.districtId !== input.districtId) {
      errors.villageId = 'Kelurahan/desa tidak berada di kecamatan yang dipilih.';
    }
  }
}

function throwIfAny(errors: Record<string, string>): void {
  if (Object.keys(errors).length > 0) {
    throw new OrgApiError('Data belum valid. Periksa kolom yang ditandai.', errors);
  }
}

function fail(message: string, fieldErrors: Record<string, string> = {}): never {
  throw new OrgApiError(message, fieldErrors);
}

export const orgApi: OrgApi = {
  async getOrgReferences() {
    const [unitTypes, officeTypes, positionTypes, echelons] = await Promise.all([
      unitTypeRepository.list(),
      officeTypeRepository.list(),
      positionTypeRepository.list(),
      eselonRepository.list(),
    ]);
    const active = (rows: TypeRow[]) => live(rows).filter((row) => row.isActive);
    return {
      unitTypes: active(unitTypes).map(({ id, code, name }) => ({ id, code, name })),
      officeTypes: active(officeTypes).map(({ id, code, name }) => ({ id, code, name })),
      positionTypes: active(positionTypes).map(({ id, code, name }) => ({ id, code, name })),
      echelons: echelons.filter((row) => row.status === 'Aktif').map((row) => ({ id: row.kode, code: row.kode, name: row.nama })),
    };
  },

  async listTypes(kind) {
    const rows = live(await typeRepository(kind).list());
    return Promise.all(rows.map(async (row) => ({
      id: row.id,
      code: row.code,
      name: row.name,
      description: row.description,
      isActive: row.isActive,
      usageCount: await typeUsage(kind, row.id),
    })));
  },

  async saveType(kind, input, id) {
    const repo = typeRepository(kind);
    const rows = await repo.list();
    const errors: Record<string, string> = {};
    const code = input.code.trim().toUpperCase();
    const name = input.name.trim();
    if (isBlank(input.name)) errors.name = 'Nama jenis wajib diisi.';
    if (isBlank(input.code)) errors.code = 'Kode wajib diisi.';
    else if (live(rows).some((row) => norm(row.code) === norm(code) && row.id !== id)) {
      errors.code = 'Kode sudah digunakan.';
    }
    throwIfAny(errors);

    const row: TypeRow = {
      id: id ?? newId('type'),
      code,
      name,
      description: input.description.trim(),
      isActive: input.isActive,
      deleted: false,
    };
    if (id) await repo.update(id, row);
    else await repo.create(row);
  },

  async deleteType(kind, id) {
    const repo = typeRepository(kind);
    const row = await repo.get(id);
    if (!row) fail('Data tidak ditemukan.');
    if (await typeUsage(kind, id) > 0) {
      fail('Jenis ini masih dipakai. Nonaktifkan saja jika tidak dipakai lagi.');
    }
    await repo.update(id, { deleted: true });
  },

  async listUnits() {
    const [units, types, positions] = await Promise.all([
      unitRepository.list(),
      unitTypeRepository.list(),
      positionRepository.list(),
    ]);
    const liveUnits = live(units);
    const livePositions = live(positions);
    return liveUnits.map((unit) => ({
      id: unit.id,
      parentUnitId: unit.parentUnitId,
      unitTypeId: unit.unitTypeId,
      unitTypeName: typeName(types, unit.unitTypeId),
      code: unit.code,
      name: unit.name,
      description: unit.description,
      isActive: unit.isActive,
      childCount: liveUnits.filter((child) => child.parentUnitId === unit.id).length,
      positionCount: livePositions.filter((position) => position.organizationUnitId === unit.id).length,
    }));
  },

  async saveUnit(input, id) {
    const rows = await unitRepository.list();
    const liveRows = live(rows);
    const errors: Record<string, string> = {};
    const code = input.code.trim().toUpperCase();
    const name = input.name.trim();
    const parentUnitId = input.parentUnitId || null;

    if (isBlank(input.name)) errors.name = 'Nama unit wajib diisi.';
    if (isBlank(input.code)) errors.code = 'Kode unit wajib diisi.';
    else if (liveRows.some((row) => norm(row.code) === norm(code) && row.id !== id)) {
      errors.code = 'Kode unit sudah digunakan.';
    }
    if (!live(await unitTypeRepository.list()).some((row) => row.id === input.unitTypeId)) {
      errors.unitTypeId = 'Jenis unit tidak valid.';
    }
    if (parentUnitId) {
      if (id && parentUnitId === id) {
        errors.parentUnitId = 'Unit tidak boleh menjadi induk bagi dirinya sendiri.';
      } else if (!liveRows.some((row) => row.id === parentUnitId)) {
        errors.parentUnitId = 'Unit induk tidak ditemukan.';
      } else if (id && createsCycle(rows, id, parentUnitId, (row) => row.parentUnitId)) {
        errors.parentUnitId = 'Unit induk tidak boleh berupa subunit dari unit ini.';
      }
    }
    throwIfAny(errors);

    const row: UnitRow = {
      id: id ?? newId('unit'),
      parentUnitId,
      unitTypeId: input.unitTypeId,
      code,
      name,
      description: input.description.trim(),
      isActive: input.isActive,
      deleted: false,
    };
    if (id) await unitRepository.update(id, row);
    else await unitRepository.create(row);
  },

  async deleteUnit(id) {
    const row = await unitRepository.get(id);
    if (!row) fail('Unit tidak ditemukan.');
    const [units, positions] = await Promise.all([unitRepository.list(), positionRepository.list()]);
    if (live(units).some((unit) => unit.parentUnitId === id)) {
      fail('Unit masih memiliki subunit. Pindahkan atau hapus subunit terlebih dahulu.');
    }
    if (live(positions).some((position) => position.organizationUnitId === id)) {
      fail('Unit masih memiliki jabatan. Pindahkan atau hapus jabatannya terlebih dahulu.');
    }
    await unitRepository.update(id, { deleted: true });
  },

  async listPositions() {
    const [positions, units, types, echelons, assignments] = await Promise.all([
      positionRepository.list(),
      unitRepository.list(),
      positionTypeRepository.list(),
      eselonRepository.list(),
      assignmentRepository.list(),
    ]);
    const livePositions = live(positions);
    return livePositions.map((position) => ({
      id: position.id,
      organizationUnitId: position.organizationUnitId,
      unitName: live(units).find((unit) => unit.id === position.organizationUnitId)?.name ?? '-',
      code: position.code,
      name: position.name,
      positionTypeId: position.positionTypeId,
      positionTypeName: typeName(types, position.positionTypeId),
      parentPositionId: position.parentPositionId,
      parentPositionName: livePositions.find((row) => row.id === position.parentPositionId)?.name ?? '',
      echelonId: position.echelonId,
      echelonName: echelons.find((row) => row.kode === position.echelonId)?.nama ?? '-',
      allowsMultipleHolders: position.allowsMultipleHolders,
      levelLabel: position.levelLabel,
      description: position.description,
      isActive: position.isActive,
      holderCount: distinctEmployees(holdersOf(assignments, position.id)).size,
    }));
  },

  async listPositionHolders(positionId) {
    const assignments = await assignmentRepository.list();
    return holdersOf(assignments, positionId).map((assignment) => ({
      employeeId: assignment.employeeId,
      employeeNumber: assignment.employeeNumber,
      fullName: assignment.fullName,
      validFrom: assignment.validFrom,
    }));
  },

  async savePosition(input, id) {
    const rows = await positionRepository.list();
    const liveRows = live(rows);
    const errors: Record<string, string> = {};
    const code = input.code.trim().toUpperCase();
    const name = input.name.trim();
    const parentPositionId = input.parentPositionId.trim();

    if (isBlank(input.name)) errors.name = 'Nama jabatan wajib diisi.';
    if (isBlank(input.code)) errors.code = 'Kode jabatan wajib diisi.';
    else if (liveRows.some((row) => norm(row.code) === norm(code) && row.id !== id)) {
      errors.code = 'Kode jabatan sudah digunakan.';
    }
    if (!live(await unitRepository.list()).some((row) => row.id === input.organizationUnitId)) {
      errors.organizationUnitId = 'Unit organisasi tidak valid.';
    }
    if (!live(await positionTypeRepository.list()).some((row) => row.id === input.positionTypeId)) {
      errors.positionTypeId = 'Jenis jabatan tidak valid.';
    }
    if (parentPositionId) {
      if (id && parentPositionId === id) {
        errors.parentPositionId = 'Jabatan tidak boleh menjadi atasan bagi dirinya sendiri.';
      } else if (!liveRows.some((row) => row.id === parentPositionId)) {
        errors.parentPositionId = 'Jabatan atasan tidak ditemukan.';
      } else if (id && createsCycle(rows, id, parentPositionId, (row) => row.parentPositionId || null)) {
        errors.parentPositionId = 'Jabatan atasan tidak boleh berupa bawahan dari jabatan ini.';
      }
    }
    if (id && !input.allowsMultipleHolders) {
      const count = distinctEmployees(holdersOf(await assignmentRepository.list(), id)).size;
      if (count > 1) {
        errors.allowsMultipleHolders = `Jabatan ini sedang dipegang ${count} pegawai, tidak bisa dibatasi satu pemegang.`;
      }
    }
    throwIfAny(errors);

    const row: PositionRow = {
      id: id ?? newId('pos'),
      organizationUnitId: input.organizationUnitId,
      code,
      name,
      positionTypeId: input.positionTypeId,
      parentPositionId,
      echelonId: input.echelonId.trim(),
      allowsMultipleHolders: input.allowsMultipleHolders,
      levelLabel: input.levelLabel.trim(),
      description: input.description.trim(),
      isActive: input.isActive,
      deleted: false,
    };
    if (id) await positionRepository.update(id, row);
    else await positionRepository.create(row);
  },

  async deletePosition(id) {
    const row = await positionRepository.get(id);
    if (!row) fail('Jabatan tidak ditemukan.');
    const [positions, assignments] = await Promise.all([positionRepository.list(), assignmentRepository.list()]);
    if (live(positions).some((position) => position.parentPositionId === id)) {
      fail('Jabatan ini masih menjadi atasan jabatan lain.');
    }
    if (assignments.some((assignment) => assignment.positionId === id)) {
      fail('Jabatan sudah dipakai pada riwayat penempatan pegawai. Nonaktifkan saja jika tidak dipakai lagi.');
    }
    await positionRepository.update(id, { deleted: true });
  },

  async listOffices() {
    const [offices, types, assignments] = await Promise.all([
      officeRepository.list(),
      officeTypeRepository.list(),
      assignmentRepository.list(),
    ]);
    const liveOffices = live(offices);
    return liveOffices.map((office) => ({
      id: office.id,
      officeTypeId: office.officeTypeId,
      officeTypeName: typeName(types, office.officeTypeId),
      parentOfficeId: office.parentOfficeId,
      parentOfficeName: liveOffices.find((row) => row.id === office.parentOfficeId)?.name ?? '',
      code: office.code,
      name: office.name,
      addressLine: office.addressLine,
      provinceId: office.provinceId,
      cityId: office.cityId,
      districtId: office.districtId,
      villageId: office.villageId,
      provinceName: defaultProvinces.find((row) => row.id === office.provinceId)?.name ?? '-',
      cityName: defaultCities.find((row) => row.id === office.cityId)?.name ?? '-',
      districtName: defaultDistricts.find((row) => row.id === office.districtId)?.name ?? '-',
      villageName: defaultVillages.find((row) => row.id === office.villageId)?.name ?? '-',
      phoneNumber: office.phoneNumber,
      isActive: office.isActive,
      employeeCount: distinctEmployees(assignments.filter((assignment) => assignment.officeId === office.id && heldNow(assignment))).size,
    }));
  },

  async saveOffice(input, id) {
    const rows = await officeRepository.list();
    const liveRows = live(rows);
    const errors: Record<string, string> = {};
    const code = input.code.trim().toUpperCase();
    const name = input.name.trim();
    const parentOfficeId = input.parentOfficeId.trim();

    if (isBlank(input.name)) errors.name = 'Nama kantor wajib diisi.';
    if (isBlank(input.code)) errors.code = 'Kode kantor wajib diisi.';
    else if (liveRows.some((row) => norm(row.code) === norm(code) && row.id !== id)) {
      errors.code = 'Kode kantor sudah digunakan.';
    }
    if (!live(await officeTypeRepository.list()).some((row) => row.id === input.officeTypeId)) {
      errors.officeTypeId = 'Jenis kantor tidak valid.';
    }
    if (parentOfficeId) {
      if (id && parentOfficeId === id) {
        errors.parentOfficeId = 'Kantor tidak boleh menjadi induk bagi dirinya sendiri.';
      } else if (!liveRows.some((row) => row.id === parentOfficeId)) {
        errors.parentOfficeId = 'Kantor induk tidak ditemukan.';
      } else if (id && createsCycle(rows, id, parentOfficeId, (row) => row.parentOfficeId || null)) {
        errors.parentOfficeId = 'Kantor induk tidak boleh berupa kantor di bawah kantor ini.';
      }
    }
    if (isBlank(input.addressLine)) errors.addressLine = 'Alamat wajib diisi.';
    assertRegion(input, errors);
    if (!isBlank(input.phoneNumber) && !isPhone(input.phoneNumber)) {
      errors.phoneNumber = 'Nomor telepon harus berupa angka, 10-15 digit.';
    }
    throwIfAny(errors);

    const row: OfficeRow = {
      id: id ?? newId('office'),
      officeTypeId: input.officeTypeId,
      parentOfficeId,
      code,
      name,
      addressLine: input.addressLine.trim(),
      provinceId: input.provinceId,
      cityId: input.cityId,
      districtId: input.districtId,
      villageId: input.villageId,
      phoneNumber: input.phoneNumber.trim(),
      isActive: input.isActive,
      deleted: false,
    };
    if (id) await officeRepository.update(id, row);
    else await officeRepository.create(row);
  },

  async deleteOffice(id) {
    const row = await officeRepository.get(id);
    if (!row) fail('Kantor tidak ditemukan.');
    const [offices, assignments] = await Promise.all([officeRepository.list(), assignmentRepository.list()]);
    if (live(offices).some((office) => office.parentOfficeId === id)) {
      fail('Kantor ini masih menjadi induk kantor lain.');
    }
    if (assignments.some((assignment) => assignment.officeId === id)) {
      fail('Kantor sudah dipakai pada penempatan pegawai. Nonaktifkan saja jika tidak dipakai lagi.');
    }
    await officeRepository.update(id, { deleted: true });
  },
};
