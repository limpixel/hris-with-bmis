import type {
  Assignment,
  BankAccount,
  Education,
  EmployeeDetail,
  EmployeeListItem,
  EmployeePage,
  EmployeeQuery,
  EmployeeReferences,
  EmployeeUser,
  FamilyMember,
  Person,
  PersonIdentifier,
  RefItem,
  WorkHistory,
} from '../types/employee';
import type { AssignmentRow } from '../types/organizationStore';
import type { PersonRow } from '../types/employeeStore';
import {
  bankRepository,
  educationRepository,
  employeeRepository,
  familyRepository,
  identifierRepository,
  peopleRepository,
  workHistoryRepository,
} from './employeeRepositories';
import {
  assignmentRepository,
  officeRepository,
  positionRepository,
  unitRepository,
} from './orgRepositories';
import {
  defaultBanks,
  defaultEducationLevels,
  defaultEmployeeReligions,
  defaultEmploymentStatuses,
  defaultEmploymentTypes,
  defaultIdentifierTypes,
} from '../data/employeeSeed';
import {
  defaultCities,
  defaultDistricts,
  defaultProvinces,
  defaultVillages,
} from '../data/organizationSeed';
import { descendantIds, unitPath } from '../utils/organization';
import { displayAssignment } from '../utils/employee';

export interface EmployeeApi {
  getReferences(): Promise<EmployeeReferences>;
  listEmployees(q: EmployeeQuery): Promise<EmployeePage>;
  getEmployee(id: string): Promise<EmployeeDetail | null>;
  getEmployeeForUser(user: EmployeeUser): Promise<EmployeeDetail | null>;
}

const norm = (value: string): string => value.trim().toLowerCase();
const live = <T extends { deleted: boolean }>(rows: T[]): T[] => rows.filter((row) => !row.deleted);
const refName = (rows: RefItem[], id: string): string => rows.find((row) => row.id === id)?.name ?? '-';

function mapPerson(row: PersonRow): Person {
  const village = defaultVillages.find((village) => village.id === row.villageId);
  return {
    frontTitle: row.frontTitle,
    fullName: row.fullName,
    backTitle: row.backTitle,
    birthDate: row.birthDate,
    gender: row.gender,
    bloodType: row.bloodType,
    maritalStatus: row.maritalStatus,
    religionId: row.religionId,
    religionName: refName(defaultEmployeeReligions, row.religionId),
    phoneNumber: row.phoneNumber,
    personalEmail: row.personalEmail,
    addressLine: row.addressLine,
    provinceId: row.provinceId,
    provinceName: defaultProvinces.find((province) => province.id === row.provinceId)?.name ?? '-',
    cityId: row.cityId,
    cityName: defaultCities.find((city) => city.id === row.cityId)?.name ?? '-',
    districtId: row.districtId,
    districtName: defaultDistricts.find((district) => district.id === row.districtId)?.name ?? '-',
    villageId: row.villageId,
    villageName: village?.name ?? '-',
    postalCode: village?.postalCode ?? '',
  };
}

async function employeeDetail(id: string): Promise<EmployeeDetail | null> {
  const [
    employees,
    people,
    units,
    positions,
    offices,
    assignments,
    identifiers,
    workHistories,
    educations,
    family,
    banks,
  ] = await Promise.all([
    employeeRepository.list(),
    peopleRepository.list(),
    unitRepository.list(),
    positionRepository.list(),
    officeRepository.list(),
    assignmentRepository.list(),
    identifierRepository.list(),
    workHistoryRepository.list(),
    educationRepository.list(),
    familyRepository.list(),
    bankRepository.list(),
  ]);

  const employee = employees.find((row) => row.id === id);
  if (!employee) return null;

  const personRow = people.find((row) => row.id === employee.personId);
  if (!personRow) return null;

  const liveUnits = live(units);
  const livePositions = live(positions);
  const liveOffices = live(offices);
  const peopleById = new Map(people.map((row) => [row.id, row]));
  const assignmentsByEmployee = new Map<string, AssignmentRow[]>();
  for (const assignment of assignments) {
    const list = assignmentsByEmployee.get(assignment.employeeId) ?? [];
    list.push(assignment);
    assignmentsByEmployee.set(assignment.employeeId, list);
  }

  const toName = (employeeId: string): string => {
    if (!employeeId) return '';
    const target = employees.find((row) => row.id === employeeId);
    const targetPerson = target ? peopleById.get(target.personId) : undefined;
    return targetPerson?.fullName ?? '';
  };

  const assignmentRows = [...(assignmentsByEmployee.get(employee.id) ?? [])].sort((a, b) =>
    b.validFrom.localeCompare(a.validFrom),
  );

  const mappedAssignments: Assignment[] = assignmentRows.map((row) => {
    const position = livePositions.find((item) => item.id === row.positionId);
    const unit = position ? liveUnits.find((item) => item.id === position.organizationUnitId) : undefined;
    const parentUnit = unit?.parentUnitId
      ? liveUnits.find((item) => item.id === unit.parentUnitId)
      : undefined;
    return {
      id: row.id,
      positionId: row.positionId,
      positionName: position?.name ?? '-',
      unitName: unit?.name ?? '-',
      parentUnitName: parentUnit?.name ?? '',
      officeId: row.officeId,
      officeName: liveOffices.find((office) => office.id === row.officeId)?.name ?? '-',
      reportsToEmployeeId: row.reportsToEmployeeId ?? '',
      reportsToName: toName(row.reportsToEmployeeId ?? ''),
      validFrom: row.validFrom,
      validTo: row.validTo,
      isPrimary: Boolean(row.isPrimary),
      note: row.note ?? '',
    };
  });

  const mappedIdentifiers: PersonIdentifier[] = identifiers
    .filter((row) => row.personId === employee.personId)
    .map((row) => ({
      typeId: row.typeId,
      typeName: refName(defaultIdentifierTypes, row.typeId),
      last4: row.last4,
    }));

  const mappedWorkHistories: WorkHistory[] = workHistories
    .filter((row) => row.personId === employee.personId)
    .sort((a, b) => b.startDate.localeCompare(a.startDate))
    .map((row) => ({
      id: row.id,
      employerName: row.employerName,
      positionName: row.positionName,
      startDate: row.startDate,
      endDate: row.endDate,
      description: row.description,
    }));

  const mappedEducations: Education[] = educations
    .filter((row) => row.personId === employee.personId)
    .sort((a, b) => (b.graduationYear ?? 0) - (a.graduationYear ?? 0))
    .map((row) => ({
      id: row.id,
      educationLevelName: refName(defaultEducationLevels, row.educationLevelId),
      institutionName: row.institutionName,
      fieldOfStudy: row.fieldOfStudy,
      graduationYear: row.graduationYear,
      isHighest: row.isHighest,
    }));

  const mappedFamily: FamilyMember[] = family
    .filter((row) => row.personId === employee.personId)
    .map((row) => ({
      id: row.id,
      relationshipType: row.relationshipType,
      fullName: row.fullName,
      gender: row.gender,
      birthDate: row.birthDate,
      phoneNumber: row.phoneNumber,
      isDependent: row.isDependent,
    }));

  const mappedBanks: BankAccount[] = banks
    .filter((row) => row.employeeId === employee.id)
    .sort((a, b) => Number(b.isPrimary) - Number(a.isPrimary))
    .map((row) => ({
      id: row.id,
      bankName: refName(defaultBanks, row.bankId),
      last4: row.last4,
      holderName: row.holderName,
      isPrimary: row.isPrimary,
      isActive: row.isActive,
    }));

  return {
    id: employee.id,
    employeeNumber: employee.employeeNumber,
    person: mapPerson(personRow),
    workEmail: employee.workEmail,
    workPhone: employee.workPhone,
    startDate: employee.startDate,
    endDate: employee.endDate,
    employmentType: defaultEmploymentTypes.find((row) => row.id === employee.employmentTypeId) ?? {
      id: employee.employmentTypeId,
      code: '',
      name: '-',
    },
    employmentStatus: defaultEmploymentStatuses.find(
      (row) => row.id === employee.employmentStatusId,
    ) ?? { id: employee.employmentStatusId, code: '', name: '-', isTerminal: false },
    accountStatus: employee.accountStatus,
    identifiers: mappedIdentifiers,
    assignments: mappedAssignments,
    workHistories: mappedWorkHistories,
    educations: mappedEducations,
    family: mappedFamily,
    banks: mappedBanks,
  };
}

export const employeeApi: EmployeeApi = {
  async getReferences() {
    const units = live(await unitRepository.list())
      .map((unit) => ({
        id: unit.id,
        code: unit.code,
        name: unit.name,
        parentUnitId: unit.parentUnitId,
      }))
      .sort((a, b) => a.name.localeCompare(b.name, 'id'));

    return {
      units,
      employmentTypes: defaultEmploymentTypes,
      employmentStatuses: defaultEmploymentStatuses,
    };
  },

  async listEmployees(q) {
    const [employees, people, units, positions, assignments] = await Promise.all([
      employeeRepository.list(),
      peopleRepository.list(),
      unitRepository.list(),
      positionRepository.list(),
      assignmentRepository.list(),
    ]);

    const liveUnits = live(units);
    const livePositions = live(positions);
    const peopleById = new Map(people.map((row) => [row.id, row]));
    const assignmentsByEmployee = new Map<string, AssignmentRow[]>();
    for (const assignment of assignments) {
      const list = assignmentsByEmployee.get(assignment.employeeId) ?? [];
      list.push(assignment);
      assignmentsByEmployee.set(assignment.employeeId, list);
    }

    const unitFilter = q.unitId ? descendantIds(liveUnits, q.unitId) : null;
    const search = norm(q.search);

    const rows: EmployeeListItem[] = [];
    for (const employee of employees) {
      const person = peopleById.get(employee.personId);
      if (!person) continue;

      const assignment = displayAssignment(assignmentsByEmployee.get(employee.id) ?? []);
      const position = assignment
        ? livePositions.find((item) => item.id === assignment.positionId)
        : undefined;
      const unit = position
        ? liveUnits.find((item) => item.id === position.organizationUnitId)
        : undefined;
      const unitName = unit ? unitPath(unit.id, liveUnits) : '';

      if (unitFilter && (!unit || !unitFilter.has(unit.id))) continue;
      if (q.statusId && employee.employmentStatusId !== q.statusId) continue;
      if (q.typeId && employee.employmentTypeId !== q.typeId) continue;

      if (search) {
        const haystack = [
          person.fullName,
          employee.employeeNumber,
          unitName,
          position?.name ?? '',
        ]
          .join('\n')
          .toLowerCase();
        if (!haystack.includes(search)) continue;
      }

      rows.push({
        id: employee.id,
        employeeNumber: employee.employeeNumber,
        fullName: person.fullName,
        unitName,
        positionName: position?.name ?? '-',
        employmentType: defaultEmploymentTypes.find((row) => row.id === employee.employmentTypeId) ?? {
          id: employee.employmentTypeId,
          code: '',
          name: '-',
        },
        employmentStatus: defaultEmploymentStatuses.find(
          (row) => row.id === employee.employmentStatusId,
        ) ?? { id: employee.employmentStatusId, code: '', name: '-', isTerminal: false },
      });
    }

    rows.sort(
      (a, b) => a.fullName.localeCompare(b.fullName, 'id') || a.employeeNumber.localeCompare(b.employeeNumber),
    );

    const pageSize = Math.max(1, Math.floor(q.pageSize));
    const page = Math.max(1, Math.floor(q.page));
    const start = (page - 1) * pageSize;
    return {
      data: rows.slice(start, start + pageSize),
      total: rows.length,
    };
  },

  async getEmployee(id) {
    return employeeDetail(id);
  },

  async getEmployeeForUser(user) {
    const [employees, people] = await Promise.all([employeeRepository.list(), peopleRepository.list()]);

    let target = employees.find((employee) => employee.accountUserId === user.id);
    if (!target) {
      target = employees.find((employee) => norm(employee.workEmail) === norm(user.email));
    }
    if (!target) {
      target = employees.find((employee) => norm(employee.employeeNumber) === norm(user.nip));
    }
    if (!target) {
      target = employees.find((employee) => {
        const person = people.find((row) => row.id === employee.personId);
        return person ? norm(person.fullName) === norm(user.nama) : false;
      });
    }

    return target ? employeeDetail(target.id) : null;
  },
};
