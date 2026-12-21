import {
  createGradeRepository,
  createKomponenRepository,
  createEchelonRepository,
  createPayrollApprovalRepository,
  createPayrollAssignmentRepository,
} from './payrollApi';

export const komponenRepository = createKomponenRepository();

export const gradeRepository = createGradeRepository();

export const eselonRepository = createEchelonRepository();

export const payrollApprovalRepository = createPayrollApprovalRepository();

export const payrollAssignmentRepository = createPayrollAssignmentRepository();
