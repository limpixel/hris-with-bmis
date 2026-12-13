import type {
  EducationLevelRef,
  EmploymentStatusRef,
  RefItem,
} from '../types/employee';
import type { AssignmentRow } from '../types/organizationStore';
import type {
  BankRow,
  EducationRow,
  EmployeeRow,
  FamilyRow,
  IdentifierRow,
  PersonRow,
  WorkHistoryRow,
} from '../types/employeeStore';

export const defaultEmployeeReligions: RefItem[] = [
  { id: 'ref-religion-islam', code: 'ISLAM', name: 'Islam' },
  { id: 'ref-religion-kristen', code: 'KRISTEN', name: 'Kristen' },
  { id: 'ref-religion-katolik', code: 'KATOLIK', name: 'Katolik' },
  { id: 'ref-religion-hindu', code: 'HINDU', name: 'Hindu' },
  { id: 'ref-religion-buddha', code: 'BUDDHA', name: 'Buddha' },
  { id: 'ref-religion-konghucu', code: 'KONGHUCU', name: 'Konghucu' },
];

export const defaultEmploymentTypes: RefItem[] = [
  { id: 'ref-type-permanent', code: 'PERMANENT', name: 'Tetap' },
  { id: 'ref-type-contract', code: 'CONTRACT', name: 'Kontrak' },
  { id: 'ref-type-intern', code: 'INTERN', name: 'Magang' },
];

export const defaultEmploymentStatuses: EmploymentStatusRef[] = [
  { id: 'ref-status-active', code: 'ACTIVE', name: 'Aktif', isTerminal: false },
  { id: 'ref-status-probation', code: 'PROBATION', name: 'Masa Percobaan', isTerminal: false },
  { id: 'ref-status-resigned', code: 'RESIGNED', name: 'Mengundurkan Diri', isTerminal: true },
  { id: 'ref-status-terminated', code: 'TERMINATED', name: 'Diberhentikan', isTerminal: true },
];

export const defaultEducationLevels: EducationLevelRef[] = [
  { id: 'ref-edu-sd', code: 'SD', name: 'SD' },
  { id: 'ref-edu-smp', code: 'SMP', name: 'SMP' },
  { id: 'ref-edu-sma', code: 'SMA', name: 'SMA/SMK' },
  { id: 'ref-edu-d3', code: 'D3', name: 'D3' },
  { id: 'ref-edu-s1', code: 'S1', name: 'S1' },
];

export const defaultBanks: RefItem[] = [
  { id: 'ref-bank-bca', code: 'BCA', name: 'BCA' },
  { id: 'ref-bank-mandiri', code: 'MANDIRI', name: 'Mandiri' },
  { id: 'ref-bank-bni', code: 'BNI', name: 'BNI' },
  { id: 'ref-bank-bri', code: 'BRI', name: 'BRI' },
  { id: 'ref-bank-cimb', code: 'CIMB', name: 'CIMB Niaga' },
];

export const defaultIdentifierTypes: RefItem[] = [
  { id: 'ref-id-nik', code: 'NIK', name: 'NIK' },
  { id: 'ref-id-npwp', code: 'NPWP', name: 'NPWP' },
  { id: 'ref-id-nip', code: 'NIP', name: 'NIP' },
];

export const defaultPeople: PersonRow[] = [
  { id: 'person-lucia', frontTitle: 'Ir.', fullName: 'Lucia Maria', backTitle: 'M.M.', birthDate: '1985-03-12', gender: 'FEMALE', bloodType: 'O', maritalStatus: 'MARRIED', religionId: 'ref-religion-kristen', phoneNumber: '0812 3456 7801', personalEmail: 'lucia.maria@gmail.com', addressLine: 'Jl. Dago Asri No. 10', provinceId: 'prov-jabar', cityId: 'city-bandung', districtId: 'dist-coblong', villageId: 'vill-dago' },
  { id: 'person-budi', frontTitle: '', fullName: 'Budi Raharjo', backTitle: 'S.T.', birthDate: '1990-07-21', gender: 'MALE', bloodType: 'A', maritalStatus: 'MARRIED', religionId: 'ref-religion-islam', phoneNumber: '0813 2211 4402', personalEmail: 'budi.raharjo@gmail.com', addressLine: 'Jl. Setiabudi Raya No. 8', provinceId: 'prov-dki', cityId: 'city-jaksel', districtId: 'dist-setiabudi', villageId: 'vill-setiabudi' },
  { id: 'person-asep', frontTitle: '', fullName: 'Asep Milo', backTitle: 'S.Kom.', birthDate: '1995-04-18', gender: 'MALE', bloodType: 'B', maritalStatus: 'MARRIED', religionId: 'ref-religion-islam', phoneNumber: '0812 9000 1111', personalEmail: 'asep.milo@gmail.com', addressLine: 'Jl. Merdeka No. 1', provinceId: 'prov-jabar', cityId: 'city-bandung', districtId: 'dist-coblong', villageId: 'vill-dago' },
  { id: 'person-ahmad', frontTitle: '', fullName: 'Ahmad Subagja', backTitle: '', birthDate: '1988-11-02', gender: 'MALE', bloodType: 'O', maritalStatus: 'MARRIED', religionId: 'ref-religion-islam', phoneNumber: '0815 7788 2201', personalEmail: '', addressLine: 'Jl. Kebayoran Lama No. 22', provinceId: 'prov-dki', cityId: 'city-jaksel', districtId: 'dist-kebayoran', villageId: 'vill-senayan' },
  { id: 'person-candra', frontTitle: '', fullName: 'Candra Wijaya', backTitle: 'A.Md.', birthDate: '1999-01-27', gender: 'MALE', bloodType: 'A', maritalStatus: 'NEVER_MARRIED', religionId: 'ref-religion-buddha', phoneNumber: '0817 4455 6602', personalEmail: 'candra.wijaya@gmail.com', addressLine: 'Jl. Bintara Jaya No. 5', provinceId: 'prov-jabar', cityId: 'city-bekasi', districtId: 'dist-bekasi-barat', villageId: 'vill-bintara' },
  { id: 'person-siti', frontTitle: 'Hj.', fullName: 'Siti Rahmawati', backTitle: 'S.E.', birthDate: '1992-06-09', gender: 'FEMALE', bloodType: 'AB', maritalStatus: 'MARRIED', religionId: 'ref-religion-islam', phoneNumber: '0812 3344 5503', personalEmail: 'siti.rahmawati@gmail.com', addressLine: 'Jl. Pasteur No. 17', provinceId: 'prov-jabar', cityId: 'city-bandung', districtId: 'dist-cicendo', villageId: 'vill-pasteur' },
  { id: 'person-rina', frontTitle: '', fullName: 'Rina Wulandari', backTitle: 'S.E.', birthDate: '1991-12-14', gender: 'FEMALE', bloodType: 'B', maritalStatus: 'MARRIED', religionId: 'ref-religion-islam', phoneNumber: '0818 2233 6604', personalEmail: 'rina.wulandari@gmail.com', addressLine: 'Jl. Lebak Siliwangi No. 3', provinceId: 'prov-jabar', cityId: 'city-bandung', districtId: 'dist-coblong', villageId: 'vill-lebak-siliwangi' },
  { id: 'person-fajar', frontTitle: '', fullName: 'Fajar Nugroho', backTitle: 'S.Ak.', birthDate: '1993-09-08', gender: 'MALE', bloodType: 'O', maritalStatus: 'MARRIED', religionId: 'ref-religion-islam', phoneNumber: '0819 5566 7705', personalEmail: 'fajar.nugroho@gmail.com', addressLine: 'Jl. Pajajaran No. 45', provinceId: 'prov-jabar', cityId: 'city-bandung', districtId: 'dist-cicendo', villageId: 'vill-pajajaran' },
  { id: 'person-dewi', frontTitle: '', fullName: 'Dewi Lestari', backTitle: 'S.Ak.', birthDate: '2000-02-23', gender: 'FEMALE', bloodType: 'A', maritalStatus: 'NEVER_MARRIED', religionId: 'ref-religion-hindu', phoneNumber: '0821 6677 8806', personalEmail: 'dewi.lestari@gmail.com', addressLine: 'Jl. Menteng Raya No. 9', provinceId: 'prov-dki', cityId: 'city-jakpus', districtId: 'dist-menteng', villageId: 'vill-menteng' },
  { id: 'person-hendra', frontTitle: '', fullName: 'Hendra Wijaya', backTitle: '', birthDate: '1994-10-30', gender: 'MALE', bloodType: 'B', maritalStatus: 'MARRIED', religionId: 'ref-religion-buddha', phoneNumber: '', personalEmail: '', addressLine: 'Jl. Kranji Raya No. 12', provinceId: 'prov-jabar', cityId: 'city-bekasi', districtId: 'dist-bekasi-barat', villageId: 'vill-kranji' },
  { id: 'person-putri', frontTitle: '', fullName: 'Putri Maharani', backTitle: '', birthDate: '2003-05-16', gender: 'FEMALE', bloodType: 'AB', maritalStatus: 'NEVER_MARRIED', religionId: 'ref-religion-islam', phoneNumber: '0822 7788 9907', personalEmail: 'putri.maharani@gmail.com', addressLine: 'Jl. Karet Kuningan No. 4', provinceId: 'prov-dki', cityId: 'city-jaksel', districtId: 'dist-setiabudi', villageId: 'vill-karet' },
  { id: 'person-rizky', frontTitle: '', fullName: 'Rizky Pratama', backTitle: 'A.Md.', birthDate: '2002-08-11', gender: 'MALE', bloodType: 'O', maritalStatus: '', religionId: 'ref-religion-islam', phoneNumber: '', personalEmail: '', addressLine: 'Jl. Selong No. 7', provinceId: 'prov-dki', cityId: 'city-jaksel', districtId: 'dist-kebayoran', villageId: 'vill-selong' },
];

export const defaultEmployees: EmployeeRow[] = [
  { id: 'emp-lucia', personId: 'person-lucia', accountUserId: 'usr-admin-1', employeeNumber: 'EMP-2018-0001', workEmail: 'lucia@bmis.id', workPhone: '022 1234 5601', startDate: '2018-02-01', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: 'ACTIVE' },
  { id: 'emp-budi', personId: 'person-budi', accountUserId: 'usr-employee-budi', employeeNumber: 'EMP-2021-0014', workEmail: 'budi@bmis.id', workPhone: '021 555 0114', startDate: '2021-03-01', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: 'ACTIVE' },
  { id: 'emp-asep', personId: 'person-asep', accountUserId: 'usr-employee-asep', employeeNumber: 'EMP-2022-0012', workEmail: 'asep@bmis.id', workPhone: '022 1234 5612', startDate: '2020-01-06', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: 'ACTIVE' },
  { id: 'emp-ahmad', personId: 'person-ahmad', accountUserId: 'usr-user-1', employeeNumber: 'EMP-2020-0101', workEmail: 'ahmad@bmis.id', workPhone: '021 555 0101', startDate: '2020-05-04', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: 'ACTIVE' },
  { id: 'emp-candra', personId: 'person-candra', accountUserId: 'usr-user-2', employeeNumber: 'EMP-2023-0021', workEmail: 'candra@bmis.id', workPhone: '021 888 0221', startDate: '2023-01-09', endDate: '', employmentTypeId: 'ref-type-contract', employmentStatusId: 'ref-status-probation', accountStatus: 'ACTIVE' },
  { id: 'emp-siti', personId: 'person-siti', accountUserId: 'usr-user-3', employeeNumber: 'EMP-2019-0033', workEmail: 'siti@bmis.id', workPhone: '022 1234 5633', startDate: '2019-07-01', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: 'ACTIVE' },
  { id: 'emp-rina', personId: 'person-rina', accountUserId: null, employeeNumber: 'EMP-2019-0042', workEmail: 'rina@bmis.id', workPhone: '022 1234 5642', startDate: '2015-02-02', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: null },
  { id: 'emp-fajar', personId: 'person-fajar', accountUserId: null, employeeNumber: 'EMP-2020-0051', workEmail: 'fajar@bmis.id', workPhone: '022 1234 5651', startDate: '2020-09-01', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: null },
  { id: 'emp-dewi', personId: 'person-dewi', accountUserId: null, employeeNumber: 'EMP-2023-0062', workEmail: 'dewi@bmis.id', workPhone: '021 555 0162', startDate: '2023-02-13', endDate: '', employmentTypeId: 'ref-type-contract', employmentStatusId: 'ref-status-probation', accountStatus: null },
  { id: 'emp-hendra', personId: 'person-hendra', accountUserId: null, employeeNumber: 'EMP-2021-0073', workEmail: 'hendra@bmis.id', workPhone: '021 888 0273', startDate: '2021-06-01', endDate: '', employmentTypeId: 'ref-type-permanent', employmentStatusId: 'ref-status-active', accountStatus: null },
  { id: 'emp-putri', personId: 'person-putri', accountUserId: null, employeeNumber: 'EMP-2024-0084', workEmail: 'putri@bmis.id', workPhone: '021 555 0184', startDate: '2024-07-01', endDate: '', employmentTypeId: 'ref-type-intern', employmentStatusId: 'ref-status-active', accountStatus: null },
  { id: 'emp-rizky', personId: 'person-rizky', accountUserId: null, employeeNumber: 'EMP-2024-0412', workEmail: 'rizky@bmis.id', workPhone: '021 555 0412', startDate: '2024-09-02', endDate: '2025-12-31', employmentTypeId: 'ref-type-contract', employmentStatusId: 'ref-status-resigned', accountStatus: null },
];

export const defaultIdentifiers: IdentifierRow[] = [
  { id: 'idn-001', personId: 'person-lucia', typeId: 'ref-id-nik', last4: '8842' },
  { id: 'idn-002', personId: 'person-lucia', typeId: 'ref-id-npwp', last4: '5521' },
  { id: 'idn-003', personId: 'person-lucia', typeId: 'ref-id-nip', last4: '3301' },
  { id: 'idn-004', personId: 'person-budi', typeId: 'ref-id-nik', last4: '7713' },
  { id: 'idn-005', personId: 'person-budi', typeId: 'ref-id-nip', last4: '4414' },
  { id: 'idn-006', personId: 'person-asep', typeId: 'ref-id-nik', last4: '0001' },
  { id: 'idn-007', personId: 'person-asep', typeId: 'ref-id-npwp', last4: '0000' },
  { id: 'idn-008', personId: 'person-asep', typeId: 'ref-id-nip', last4: '2001' },
  { id: 'idn-009', personId: 'person-ahmad', typeId: 'ref-id-nik', last4: '6402' },
  { id: 'idn-010', personId: 'person-ahmad', typeId: 'ref-id-nip', last4: '0101' },
  { id: 'idn-011', personId: 'person-candra', typeId: 'ref-id-nik', last4: '1188' },
  { id: 'idn-012', personId: 'person-candra', typeId: 'ref-id-nip', last4: '0021' },
  { id: 'idn-013', personId: 'person-siti', typeId: 'ref-id-nik', last4: '2905' },
  { id: 'idn-014', personId: 'person-siti', typeId: 'ref-id-npwp', last4: '7331' },
  { id: 'idn-015', personId: 'person-siti', typeId: 'ref-id-nip', last4: '0033' },
  { id: 'idn-016', personId: 'person-rina', typeId: 'ref-id-nik', last4: '4420' },
  { id: 'idn-017', personId: 'person-rina', typeId: 'ref-id-nip', last4: '0042' },
  { id: 'idn-018', personId: 'person-fajar', typeId: 'ref-id-nik', last4: '5510' },
  { id: 'idn-019', personId: 'person-fajar', typeId: 'ref-id-nip', last4: '0051' },
  { id: 'idn-020', personId: 'person-dewi', typeId: 'ref-id-nik', last4: '6627' },
  { id: 'idn-021', personId: 'person-dewi', typeId: 'ref-id-npwp', last4: '8844' },
  { id: 'idn-022', personId: 'person-dewi', typeId: 'ref-id-nip', last4: '0062' },
  { id: 'idn-023', personId: 'person-hendra', typeId: 'ref-id-nik', last4: '7739' },
  { id: 'idn-024', personId: 'person-hendra', typeId: 'ref-id-nip', last4: '0073' },
  { id: 'idn-025', personId: 'person-putri', typeId: 'ref-id-nik', last4: '8841' },
  { id: 'idn-026', personId: 'person-putri', typeId: 'ref-id-nip', last4: '0084' },
  { id: 'idn-027', personId: 'person-rizky', typeId: 'ref-id-nik', last4: '9953' },
  { id: 'idn-028', personId: 'person-rizky', typeId: 'ref-id-nip', last4: '0412' },
];

export const defaultWorkHistories: WorkHistoryRow[] = [
  { id: 'wh-001', personId: 'person-lucia', employerName: 'PT Karya Sentosa', positionName: 'HR Officer', startDate: '2009-07-01', endDate: '2012-02-28', description: 'Mengelola administrasi kepegawaian dan rekrutmen.' },
  { id: 'wh-002', personId: 'person-lucia', employerName: 'PT Bangun Nusantara', positionName: 'HR Manager', startDate: '2012-03-01', endDate: '2018-01-31', description: 'Memimpin operasional SDM dan program pengembangan karyawan.' },
  { id: 'wh-003', personId: 'person-budi', employerName: 'PT Teknologi Mandiri', positionName: 'Backend Developer', startDate: '2018-02-01', endDate: '2021-02-28', description: 'Membangun layanan API dan integrasi basis data.' },
  { id: 'wh-004', personId: 'person-asep', employerName: 'PT Solusi Digital Nusantara', positionName: 'QA Engineer', startDate: '2018-08-01', endDate: '2019-12-31', description: 'Menguji aplikasi web internal dan menyusun skenario regresi.' },
  { id: 'wh-005', personId: 'person-rina', employerName: 'PT Sinar Akuntansi', positionName: 'Staf Akuntansi', startDate: '2013-01-07', endDate: '2015-01-30', description: 'Menyusun jurnal dan rekonsiliasi laporan keuangan.' },
];

export const defaultEducations: EducationRow[] = [
  { id: 'edu-001', personId: 'person-lucia', educationLevelId: 'ref-edu-s1', institutionName: 'Universitas Indonesia', fieldOfStudy: 'Manajemen', graduationYear: 2008, isHighest: true },
  { id: 'edu-002', personId: 'person-budi', educationLevelId: 'ref-edu-s1', institutionName: 'Institut Teknologi Bandung', fieldOfStudy: 'Teknik Elektro', graduationYear: 2014, isHighest: true },
  { id: 'edu-003', personId: 'person-asep', educationLevelId: 'ref-edu-s1', institutionName: 'Universitas Padjadjaran', fieldOfStudy: 'Teknik Informatika', graduationYear: 2019, isHighest: true },
  { id: 'edu-004', personId: 'person-ahmad', educationLevelId: 'ref-edu-sma', institutionName: 'SMK Negeri 1 Jakarta', fieldOfStudy: 'Teknik Jaringan', graduationYear: 2009, isHighest: true },
  { id: 'edu-005', personId: 'person-candra', educationLevelId: 'ref-edu-d3', institutionName: 'Politeknik Negeri Bandung', fieldOfStudy: 'Teknik Komputer', graduationYear: 2021, isHighest: true },
  { id: 'edu-006', personId: 'person-siti', educationLevelId: 'ref-edu-s1', institutionName: 'Universitas Padjadjaran', fieldOfStudy: 'Akuntansi', graduationYear: 2013, isHighest: true },
  { id: 'edu-007', personId: 'person-rina', educationLevelId: 'ref-edu-s1', institutionName: 'Universitas Brawijaya', fieldOfStudy: 'Manajemen', graduationYear: 2013, isHighest: true },
  { id: 'edu-008', personId: 'person-fajar', educationLevelId: 'ref-edu-s1', institutionName: 'Universitas Indonesia', fieldOfStudy: 'Akuntansi', graduationYear: 2015, isHighest: true },
  { id: 'edu-009', personId: 'person-dewi', educationLevelId: 'ref-edu-s1', institutionName: 'Universitas Indonesia', fieldOfStudy: 'Perpajakan', graduationYear: 2021, isHighest: true },
  { id: 'edu-010', personId: 'person-hendra', educationLevelId: 'ref-edu-sma', institutionName: 'SMK Negeri 1 Bekasi', fieldOfStudy: 'Teknik Otomotif', graduationYear: 2012, isHighest: true },
  { id: 'edu-011', personId: 'person-putri', educationLevelId: 'ref-edu-sma', institutionName: 'SMK Negeri 2 Bandung', fieldOfStudy: 'Rekayasa Perangkat Lunak', graduationYear: 2023, isHighest: true },
  { id: 'edu-012', personId: 'person-rizky', educationLevelId: 'ref-edu-d3', institutionName: 'Universitas Pendidikan Indonesia', fieldOfStudy: 'Manajemen Informatika', graduationYear: 2023, isHighest: true },
];

export const defaultFamily: FamilyRow[] = [
  { id: 'fam-001', personId: 'person-lucia', relationshipType: 'HUSBAND', gender: 'MALE', fullName: 'Daniel Pratama', birthDate: '1983-01-19', phoneNumber: '0812 1100 2200', isDependent: false },
  { id: 'fam-002', personId: 'person-lucia', relationshipType: 'CHILD', gender: 'FEMALE', fullName: 'Mikaela Pratama', birthDate: '2015-06-02', phoneNumber: '', isDependent: true },
  { id: 'fam-003', personId: 'person-budi', relationshipType: 'WIFE', gender: 'FEMALE', fullName: 'Ratna Sari', birthDate: '1992-10-10', phoneNumber: '0813 9988 7766', isDependent: false },
  { id: 'fam-004', personId: 'person-asep', relationshipType: 'WIFE', gender: 'FEMALE', fullName: 'Aulia Rahma', birthDate: '1996-09-24', phoneNumber: '0813 1122 3344', isDependent: false },
  { id: 'fam-005', personId: 'person-asep', relationshipType: 'CHILD', gender: 'MALE', fullName: 'Ryan Adipati', birthDate: '2021-03-15', phoneNumber: '', isDependent: true },
  { id: 'fam-006', personId: 'person-siti', relationshipType: 'HUSBAND', gender: 'MALE', fullName: 'Arif Hidayat', birthDate: '1990-04-05', phoneNumber: '0812 5566 7788', isDependent: false },
  { id: 'fam-007', personId: 'person-siti', relationshipType: 'CHILD', gender: 'FEMALE', fullName: 'Nabila Hidayat', birthDate: '2018-12-01', phoneNumber: '', isDependent: true },
];

export const defaultBankAccounts: BankRow[] = [
  { id: 'bnk-001', employeeId: 'emp-lucia', bankId: 'ref-bank-bni', last4: '3344', holderName: 'Lucia Maria', isPrimary: true, isActive: true },
  { id: 'bnk-002', employeeId: 'emp-lucia', bankId: 'ref-bank-mandiri', last4: '7788', holderName: 'Lucia Maria', isPrimary: false, isActive: true },
  { id: 'bnk-003', employeeId: 'emp-budi', bankId: 'ref-bank-bca', last4: '1122', holderName: 'Budi Raharjo', isPrimary: true, isActive: true },
  { id: 'bnk-004', employeeId: 'emp-asep', bankId: 'ref-bank-mandiri', last4: '5678', holderName: 'Asep Milo', isPrimary: true, isActive: true },
  { id: 'bnk-005', employeeId: 'emp-asep', bankId: 'ref-bank-bca', last4: '4109', holderName: 'Asep Milo', isPrimary: false, isActive: true },
  { id: 'bnk-006', employeeId: 'emp-siti', bankId: 'ref-bank-bri', last4: '9900', holderName: 'Siti Rahmawati', isPrimary: true, isActive: true },
  { id: 'bnk-007', employeeId: 'emp-rina', bankId: 'ref-bank-mandiri', last4: '4455', holderName: 'Rina Wulandari', isPrimary: true, isActive: true },
  { id: 'bnk-008', employeeId: 'emp-fajar', bankId: 'ref-bank-bni', last4: '2233', holderName: 'Fajar Nugroho', isPrimary: true, isActive: true },
];

export const defaultEmployeeAssignments: AssignmentRow[] = [
  { id: 'asg-001', employeeId: 'emp-lucia', employeeNumber: 'EMP-2018-0001', fullName: 'Lucia Maria', positionId: 'pos-hr-head', officeId: 'office-kp-bdg', validFrom: '2018-02-01', validTo: '', isPrimary: true, reportsToEmployeeId: '', note: '' },
  { id: 'asg-002', employeeId: 'emp-budi', employeeNumber: 'EMP-2021-0014', fullName: 'Budi Raharjo', positionId: 'pos-backend', officeId: 'office-kc-jkt', validFrom: '2021-03-01', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-003', employeeId: 'emp-asep', employeeNumber: 'EMP-2022-0012', fullName: 'Asep Milo', positionId: 'pos-frontend', officeId: 'office-kp-bdg', validFrom: '2022-08-01', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-004', employeeId: 'emp-asep', employeeNumber: 'EMP-2022-0012', fullName: 'Asep Milo', positionId: 'pos-qa', officeId: 'office-kp-bdg', validFrom: '2020-01-06', validTo: '2022-07-31', isPrimary: false, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-005', employeeId: 'emp-ahmad', employeeNumber: 'EMP-2020-0101', fullName: 'Ahmad Subagja', positionId: 'pos-network', officeId: 'office-kc-jkt', validFrom: '2020-05-04', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-006', employeeId: 'emp-candra', employeeNumber: 'EMP-2023-0021', fullName: 'Candra Wijaya', positionId: 'pos-qa', officeId: 'office-kc-bks', validFrom: '2023-01-09', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-007', employeeId: 'emp-siti', employeeNumber: 'EMP-2019-0033', fullName: 'Siti Rahmawati', positionId: 'pos-payroll', officeId: 'office-kp-bdg', validFrom: '2019-07-01', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-008', employeeId: 'emp-rina', employeeNumber: 'EMP-2019-0042', fullName: 'Rina Wulandari', positionId: 'pos-ba', officeId: 'office-kp-bdg', validFrom: '2019-04-01', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-009', employeeId: 'emp-rina', employeeNumber: 'EMP-2019-0042', fullName: 'Rina Wulandari', positionId: 'pos-tax', officeId: 'office-kp-bdg', validFrom: '2017-06-01', validTo: '2019-03-31', isPrimary: false, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-010', employeeId: 'emp-rina', employeeNumber: 'EMP-2019-0042', fullName: 'Rina Wulandari', positionId: 'pos-accountant', officeId: 'office-kp-bdg', validFrom: '2015-02-02', validTo: '2017-05-31', isPrimary: false, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-011', employeeId: 'emp-fajar', employeeNumber: 'EMP-2020-0051', fullName: 'Fajar Nugroho', positionId: 'pos-accountant', officeId: 'office-kp-bdg', validFrom: '2020-09-01', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-012', employeeId: 'emp-dewi', employeeNumber: 'EMP-2023-0062', fullName: 'Dewi Lestari', positionId: 'pos-tax', officeId: 'office-kc-jkt', validFrom: '2023-02-13', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-013', employeeId: 'emp-hendra', employeeNumber: 'EMP-2021-0073', fullName: 'Hendra Wijaya', positionId: 'pos-warehouse', officeId: 'office-kc-bks', validFrom: '2021-06-01', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-014', employeeId: 'emp-putri', employeeNumber: 'EMP-2024-0084', fullName: 'Putri Maharani', positionId: 'pos-frontend', officeId: 'office-kc-jkt', validFrom: '2024-07-01', validTo: '', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
  { id: 'asg-015', employeeId: 'emp-rizky', employeeNumber: 'EMP-2024-0412', fullName: 'Rizky Pratama', positionId: 'pos-qa', officeId: 'office-kc-jkt', validFrom: '2024-09-02', validTo: '2025-12-31', isPrimary: true, reportsToEmployeeId: 'emp-lucia', note: '' },
];
