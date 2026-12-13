export type TypeKind = 'UNIT' | 'OFFICE' | 'POSITION';

export interface OrgRefItem {
  id: string;
  code: string;
  name: string;
}

export interface TypeItem {
  id: string;
  code: string;
  name: string;
  description: string;
  isActive: boolean;
  usageCount: number;
}

export interface TypeInput {
  code: string;
  name: string;
  description: string;
  isActive: boolean;
}

export interface OrgUnit {
  id: string;
  parentUnitId: string | null;
  unitTypeId: string;
  unitTypeName: string;
  code: string;
  name: string;
  description: string;
  isActive: boolean;
  childCount: number;
  positionCount: number;
}

/** parentUnitId '' means a top-level unit */
export interface OrgUnitInput {
  parentUnitId: string;
  unitTypeId: string;
  code: string;
  name: string;
  description: string;
  isActive: boolean;
}

export interface Position {
  id: string;
  organizationUnitId: string;
  unitName: string;
  code: string;
  name: string;
  positionTypeId: string;
  positionTypeName: string;
  parentPositionId: string;
  parentPositionName: string;
  echelonId: string;
  echelonName: string;
  allowsMultipleHolders: boolean;
  levelLabel: string;
  description: string;
  isActive: boolean;
  holderCount: number;
}

export interface PositionInput {
  organizationUnitId: string;
  code: string;
  name: string;
  positionTypeId: string;
  parentPositionId: string;
  echelonId: string;
  allowsMultipleHolders: boolean;
  levelLabel: string;
  description: string;
  isActive: boolean;
}

export interface PositionHolder {
  employeeId: string;
  employeeNumber: string;
  fullName: string;
  validFrom: string;
}

export interface Office {
  id: string;
  officeTypeId: string;
  officeTypeName: string;
  parentOfficeId: string;
  parentOfficeName: string;
  code: string;
  name: string;
  addressLine: string;
  provinceId: string;
  cityId: string;
  districtId: string;
  villageId: string;
  provinceName: string;
  cityName: string;
  districtName: string;
  villageName: string;
  phoneNumber: string;
  isActive: boolean;
  employeeCount: number;
}

export interface OfficeInput {
  officeTypeId: string;
  parentOfficeId: string;
  code: string;
  name: string;
  addressLine: string;
  provinceId: string;
  cityId: string;
  districtId: string;
  villageId: string;
  phoneNumber: string;
  isActive: boolean;
}

/** Active choices for organisation forms */
export interface OrgReferences {
  unitTypes: OrgRefItem[];
  officeTypes: OrgRefItem[];
  positionTypes: OrgRefItem[];
  echelons: OrgRefItem[];
}

export interface UnitNode extends OrgUnit {
  children: UnitNode[];
}

export interface RegionRef extends OrgRefItem {}
export interface CityRef extends OrgRefItem {
  provinceId: string;
}
export interface DistrictRef extends OrgRefItem {
  cityId: string;
}
export interface VillageRef extends OrgRefItem {
  districtId: string;
  postalCode: string;
}
