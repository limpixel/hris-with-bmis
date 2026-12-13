import { createLocalRepository } from './repository';
import type {
  BankRow,
  EducationRow,
  EmployeeRow,
  FamilyRow,
  IdentifierRow,
  PersonRow,
  WorkHistoryRow,
} from '../types/employeeStore';
import {
  defaultBankAccounts,
  defaultEducations,
  defaultEmployees,
  defaultFamily,
  defaultIdentifiers,
  defaultPeople,
  defaultWorkHistories,
} from '../data/employeeSeed';

export const peopleRepository = createLocalRepository<PersonRow>({ key: 'bmis_emp_people_v1', seed: defaultPeople, idOf: (row) => row.id });
export const employeeRepository = createLocalRepository<EmployeeRow>({ key: 'bmis_emp_employees_v1', seed: defaultEmployees, idOf: (row) => row.id });
export const identifierRepository = createLocalRepository<IdentifierRow>({ key: 'bmis_emp_identifiers_v1', seed: defaultIdentifiers, idOf: (row) => row.id });
export const workHistoryRepository = createLocalRepository<WorkHistoryRow>({ key: 'bmis_emp_work_histories_v1', seed: defaultWorkHistories, idOf: (row) => row.id });
export const educationRepository = createLocalRepository<EducationRow>({ key: 'bmis_emp_educations_v1', seed: defaultEducations, idOf: (row) => row.id });
export const familyRepository = createLocalRepository<FamilyRow>({ key: 'bmis_emp_family_v1', seed: defaultFamily, idOf: (row) => row.id });
export const bankRepository = createLocalRepository<BankRow>({ key: 'bmis_emp_banks_v1', seed: defaultBankAccounts, idOf: (row) => row.id });
