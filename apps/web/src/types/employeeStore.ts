import type {
  BloodType,
  FamilyRelationship,
  Gender,
  MaritalStatus,
  UserStatus,
} from './employee';

export interface PersonRow {
  id: string;
  frontTitle: string;
  fullName: string;
  backTitle: string;
  birthDate: string;
  gender: Gender | '';
  bloodType: BloodType | '';
  maritalStatus: MaritalStatus | '';
  religionId: string;
  phoneNumber: string;
  personalEmail: string;
  addressLine: string;
  provinceId: string;
  cityId: string;
  districtId: string;
  villageId: string;
}

export interface EmployeeRow {
  id: string;
  personId: string;
  accountUserId: string | null;
  employeeNumber: string;
  workEmail: string;
  workPhone: string;
  startDate: string;
  endDate: string;
  employmentTypeId: string;
  employmentStatusId: string;
  accountStatus: UserStatus | null;
}

export interface IdentifierRow {
  id: string;
  personId: string;
  typeId: string;
  last4: string;
}

export interface WorkHistoryRow {
  id: string;
  personId: string;
  employerName: string;
  positionName: string;
  startDate: string;
  endDate: string;
  description: string;
}

export interface EducationRow {
  id: string;
  personId: string;
  educationLevelId: string;
  institutionName: string;
  fieldOfStudy: string;
  graduationYear: number | null;
  isHighest: boolean;
}

export interface FamilyRow {
  id: string;
  personId: string;
  relationshipType: FamilyRelationship;
  gender: Gender | '';
  fullName: string;
  birthDate: string;
  phoneNumber: string;
  isDependent: boolean;
}

export interface BankRow {
  id: string;
  employeeId: string;
  bankId: string;
  last4: string;
  holderName: string;
  isPrimary: boolean;
  isActive: boolean;
}
