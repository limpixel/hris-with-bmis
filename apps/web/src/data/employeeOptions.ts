import type {
  FamilyRelationship,
  Gender,
  MaritalStatus,
  UserStatus,
} from '../types/employee';

export const GENDER_LABEL: Record<Gender, string> = {
  MALE: 'Laki-laki',
  FEMALE: 'Perempuan',
};

export const MARITAL_LABEL: Record<MaritalStatus, string> = {
  NEVER_MARRIED: 'Belum Menikah',
  MARRIED: 'Menikah',
  DIVORCED: 'Cerai Hidup',
  WIDOWED: 'Cerai Mati',
};

export const RELATIONSHIP_LABEL: Record<FamilyRelationship, string> = {
  FATHER: 'Ayah',
  MOTHER: 'Ibu',
  HUSBAND: 'Suami',
  WIFE: 'Istri',
  CHILD: 'Anak',
  SIBLING: 'Saudara Kandung',
};

export const USER_STATUS_LABEL: Record<UserStatus, string> = {
  INVITED: 'Undangan Terkirim',
  ACTIVE: 'Aktif',
  LOCKED: 'Terkunci',
  DISABLED: 'Dinonaktifkan',
};

export function label<T extends string>(
  map: Record<T, string>,
  key: T | '' | null | undefined,
): string {
  return key ? map[key] ?? key : '-';
}
