import { createLocalRepository } from './repository';
import { createGradeRepository, createKomponenRepository } from './payrollApi';
import type {
  EselonJabatan,
  PayrollApproval,
} from '../types/payroll';
import {
  defaultEselonJabatanSeed,
  defaultPayrollApprovalSeed,
} from '../data/payrollSeed';

export const komponenRepository = createKomponenRepository();

export const gradeRepository = createGradeRepository();

export const eselonRepository = createLocalRepository<EselonJabatan>({
  key: 'bmis_shared_payroll_eselon_v1',
  seed: defaultEselonJabatanSeed,
  idOf: (item) => item.kode,
});

export const payrollApprovalRepository = createLocalRepository<PayrollApproval>({
  key: 'bmis_shared_payroll_approval_v1',
  seed: defaultPayrollApprovalSeed,
  idOf: (item) => item.id,
});
