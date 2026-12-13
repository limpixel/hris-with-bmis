import { createLocalRepository } from './repository';
import type { AssignmentRow, OfficeRow, PositionRow, TypeRow, UnitRow } from '../types/organizationStore';
import {
  defaultOrgOffices,
  defaultOrgPositions,
  defaultOrgUnitTypes,
  defaultOrgOfficeTypes,
  defaultOrgPositionTypes,
  defaultOrgUnits,
} from '../data/organizationSeed';
import { defaultEmployeeAssignments } from '../data/employeeSeed';

export const unitRepository = createLocalRepository<UnitRow>({ key: 'bmis_org_units_v1', seed: defaultOrgUnits, idOf: (row) => row.id });
export const positionRepository = createLocalRepository<PositionRow>({ key: 'bmis_org_positions_v1', seed: defaultOrgPositions, idOf: (row) => row.id });
export const officeRepository = createLocalRepository<OfficeRow>({ key: 'bmis_org_offices_v1', seed: defaultOrgOffices, idOf: (row) => row.id });
export const unitTypeRepository = createLocalRepository<TypeRow>({ key: 'bmis_org_unit_types_v1', seed: defaultOrgUnitTypes, idOf: (row) => row.id });
export const officeTypeRepository = createLocalRepository<TypeRow>({ key: 'bmis_org_office_types_v1', seed: defaultOrgOfficeTypes, idOf: (row) => row.id });
export const positionTypeRepository = createLocalRepository<TypeRow>({ key: 'bmis_org_position_types_v1', seed: defaultOrgPositionTypes, idOf: (row) => row.id });
export const assignmentRepository = createLocalRepository<AssignmentRow>({ key: 'bmis_org_assignments_v2', seed: defaultEmployeeAssignments, idOf: (row) => row.id });
