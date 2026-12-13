import type { OfficeInput, OrgUnitInput, PositionInput, TypeInput } from './organization';

export interface TypeRow extends TypeInput {
  id: string;
  deleted: boolean;
}

export interface UnitRow extends Omit<OrgUnitInput, 'parentUnitId'> {
  id: string;
  parentUnitId: string | null;
  deleted: boolean;
}

export interface PositionRow extends PositionInput {
  id: string;
  deleted: boolean;
}

export interface OfficeRow extends OfficeInput {
  id: string;
  deleted: boolean;
}

export interface AssignmentRow {
  id: string;
  employeeId: string;
  employeeNumber: string;
  fullName: string;
  positionId: string;
  officeId: string;
  validFrom: string;
  validTo: string;
  isPrimary?: boolean;
  reportsToEmployeeId?: string;
  note?: string;
}
