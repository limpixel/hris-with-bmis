export type Gender = 'MALE' | 'FEMALE';
export type BloodType = 'A' | 'B' | 'AB' | 'O';
export type MaritalStatus = 'NEVER_MARRIED' | 'MARRIED' | 'DIVORCED' | 'WIDOWED';
export type FamilyRelationship = 'FATHER' | 'MOTHER' | 'HUSBAND' | 'WIFE' | 'CHILD' | 'SIBLING';
export type UserStatus = 'INVITED' | 'ACTIVE' | 'LOCKED' | 'DISABLED';

export interface RefItem {
  id: string;
  code: string;
  name: string;
}

export interface EmploymentStatusRef extends RefItem {
  isTerminal: boolean;
}

export interface EducationLevelRef extends RefItem {}

export interface Person {
  frontTitle: string;
  fullName: string;
  backTitle: string;
  birthDate: string;
  gender: Gender | '';
  bloodType: BloodType | '';
  maritalStatus: MaritalStatus | '';
  religionId: string;
  religionName: string;
  phoneNumber: string;
  personalEmail: string;
  addressLine: string;
  provinceId: string;
  provinceName: string;
  cityId: string;
  cityName: string;
  districtId: string;
  districtName: string;
  villageId: string;
  villageName: string;
  postalCode: string;
}

export interface PersonIdentifier {
  typeId: string;
  typeName: string;
  last4: string;
}

export interface Assignment {
  id: string;
  positionId: string;
  positionName: string;
  unitName: string;
  parentUnitName: string;
  officeId: string;
  officeName: string;
  reportsToEmployeeId: string;
  reportsToName: string;
  validFrom: string;
  validTo: string;
  isPrimary: boolean;
  note: string;
}

export interface WorkHistory {
  id: string;
  employerName: string;
  positionName: string;
  startDate: string;
  endDate: string;
  description: string;
}

export interface Education {
  id: string;
  educationLevelName: string;
  institutionName: string;
  fieldOfStudy: string;
  graduationYear: number | null;
  isHighest: boolean;
}

export interface FamilyMember {
  id: string;
  relationshipType: FamilyRelationship;
  fullName: string;
  gender: Gender | '';
  birthDate: string;
  phoneNumber: string;
  isDependent: boolean;
}

export interface BankAccount {
  id: string;
  bankName: string;
  last4: string;
  holderName: string;
  isPrimary: boolean;
  isActive: boolean;
}

export interface EmployeeListItem {
  id: string;
  employeeNumber: string;
  fullName: string;
  unitName: string;
  positionName: string;
  employmentType: RefItem;
  employmentStatus: EmploymentStatusRef;
}

export interface EmployeeQuery {
  search: string;
  unitId: string;
  statusId: string;
  typeId: string;
  page: number;
  pageSize: number;
}

export interface EmployeePage {
  data: EmployeeListItem[];
  total: number;
}

export interface EmployeeDetail {
  id: string;
  employeeNumber: string;
  person: Person;
  workEmail: string;
  workPhone: string;
  startDate: string;
  endDate: string;
  employmentType: RefItem;
  employmentStatus: EmploymentStatusRef;
  accountStatus: UserStatus | null;
  identifiers: PersonIdentifier[];
  assignments: Assignment[];
  workHistories: WorkHistory[];
  educations: Education[];
  family: FamilyMember[];
  banks: BankAccount[];
}

export interface EmployeeUnitRef {
  id: string;
  code: string;
  name: string;
  parentUnitId: string | null;
}

export interface EmployeeReferences {
  units: EmployeeUnitRef[];
  employmentTypes: RefItem[];
  employmentStatuses: EmploymentStatusRef[];
}

export interface EmployeeUser {
  id: string;
  nama: string;
  email: string;
  nip: string;
}

export interface User {
  id_user: number;
  username: string;
  email: string | null;
  status: number;
  id_identitas: string;
  id_user_group?: number;
  passwd?: string;
}

export interface UserListItem {
  id_user: number;
  username: string;
  email: string | null;
  status: number;
  id_identitas?: string;
  id_user_group?: number;
}

export interface UserPage {
  data: UserListItem[];
  total: number;
}

export interface Role {
  id: number;
  name: string;
  guard_name: string;
}

export interface RoleListItem {
  id: number;
  name: string;
  guard_name: string;
}

export interface RolePage {
  data: RoleListItem[];
  total: number;
}

export interface Permission {
  id: number;
  name: string;
  guard_name: string;
}

export interface PermissionListItem {
  id: number;
  name: string;
  guard_name: string;
}

export interface PermissionPage {
  data: PermissionListItem[];
  total: number;
}

export interface UserReferences {
  statuses: { id: string; name: string }[];
}
