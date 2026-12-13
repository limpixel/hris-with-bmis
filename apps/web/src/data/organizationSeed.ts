import type {
  CityRef,
  DistrictRef,
  RegionRef,
  VillageRef,
} from '../types/organization';
import type {
  OfficeRow,
  PositionRow,
  TypeRow,
  UnitRow,
} from '../types/organizationStore';

export const defaultOrgUnitTypes: TypeRow[] = [
  { id: 'type-unit-direktorat', code: 'DIREKTORAT', name: 'Direktorat', description: 'Unit kerja setingkat direktorat.', isActive: true, deleted: false },
  { id: 'type-unit-departemen', code: 'DEPARTEMEN', name: 'Departemen', description: 'Unit kerja setingkat departemen.', isActive: true, deleted: false },
  { id: 'type-unit-divisi', code: 'DIVISI', name: 'Divisi', description: 'Unit kerja setingkat divisi.', isActive: true, deleted: false },
  { id: 'type-unit-tim', code: 'TIM', name: 'Tim', description: 'Unit kerja setingkat tim.', isActive: true, deleted: false },
];

export const defaultOrgOfficeTypes: TypeRow[] = [
  { id: 'type-office-pusat', code: 'PUSAT', name: 'Kantor Pusat', description: 'Kantor pusat perusahaan.', isActive: true, deleted: false },
  { id: 'type-office-cabang', code: 'CABANG', name: 'Kantor Cabang', description: 'Kantor cabang perusahaan.', isActive: true, deleted: false },
];

export const defaultOrgPositionTypes: TypeRow[] = [
  { id: 'type-pos-struktural', code: 'STRUKTURAL', name: 'Struktural', description: 'Jabatan dalam jalur struktural.', isActive: true, deleted: false },
  { id: 'type-pos-fungsional', code: 'FUNGSIONAL', name: 'Fungsional', description: 'Jabatan dalam jalur fungsional.', isActive: true, deleted: false },
  { id: 'type-pos-pelaksana', code: 'PELAKSANA', name: 'Pelaksana', description: 'Jabatan pelaksana operasional.', isActive: true, deleted: false },
];

export const defaultOrgUnits: UnitRow[] = [
  { id: 'unit-ti', parentUnitId: null, unitTypeId: 'type-unit-departemen', code: 'TI', name: 'Teknologi Informasi', description: 'Mengelola sistem dan infrastruktur teknologi informasi.', isActive: true, deleted: false },
  { id: 'unit-keu', parentUnitId: null, unitTypeId: 'type-unit-departemen', code: 'KEU', name: 'Keuangan', description: 'Mengelola keuangan dan akuntansi perusahaan.', isActive: true, deleted: false },
  { id: 'unit-ops', parentUnitId: null, unitTypeId: 'type-unit-departemen', code: 'OPS', name: 'Operasional', description: 'Mengelola kegiatan operasional harian.', isActive: true, deleted: false },
  { id: 'unit-mkt', parentUnitId: null, unitTypeId: 'type-unit-departemen', code: 'MKT', name: 'Marketing', description: 'Mengelola pemasaran dan komunikasi produk.', isActive: true, deleted: false },
  { id: 'unit-sdm', parentUnitId: null, unitTypeId: 'type-unit-departemen', code: 'SDM', name: 'Sumber Daya Manusia', description: 'Mengelola administrasi dan pengembangan SDM.', isActive: true, deleted: false },
  { id: 'unit-ti-app', parentUnitId: 'unit-ti', unitTypeId: 'type-unit-divisi', code: 'TI-APP', name: 'Divisi Pengembangan Aplikasi', description: 'Mengembangkan dan memelihara aplikasi internal.', isActive: true, deleted: false },
  { id: 'unit-ti-inf', parentUnitId: 'unit-ti', unitTypeId: 'type-unit-divisi', code: 'TI-INF', name: 'Divisi Infrastruktur', description: 'Mengelola jaringan dan infrastruktur pusat data.', isActive: true, deleted: false },
  { id: 'unit-sdm-rek', parentUnitId: 'unit-sdm', unitTypeId: 'type-unit-divisi', code: 'SDM-REK', name: 'Divisi Rekrutmen', description: 'Mengelola proses rekrutmen dan seleksi karyawan.', isActive: true, deleted: false },
];

export const defaultOrgPositions: PositionRow[] = [
  { id: 'pos-frontend', organizationUnitId: 'unit-ti-app', code: 'POS-001', name: 'Frontend Developer', positionTypeId: 'type-pos-fungsional', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Staf', description: 'Mengembangkan antarmuka aplikasi web.', isActive: true, deleted: false },
  { id: 'pos-backend', organizationUnitId: 'unit-ti-app', code: 'POS-002', name: 'Backend Developer', positionTypeId: 'type-pos-fungsional', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Staf', description: 'Mengembangkan layanan dan basis data aplikasi.', isActive: true, deleted: false },
  { id: 'pos-qa', organizationUnitId: 'unit-ti-app', code: 'POS-003', name: 'QA Engineer', positionTypeId: 'type-pos-fungsional', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Staf', description: 'Memastikan kualitas perangkat lunak.', isActive: true, deleted: false },
  { id: 'pos-network', organizationUnitId: 'unit-ti-inf', code: 'POS-004', name: 'Administrator Jaringan', positionTypeId: 'type-pos-fungsional', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Staf', description: 'Mengelola jaringan dan perangkat infrastruktur.', isActive: true, deleted: false },
  { id: 'pos-ba', organizationUnitId: 'unit-ti', code: 'POS-005', name: 'Business Analyst', positionTypeId: 'type-pos-fungsional', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Staf', description: 'Menganalisis kebutuhan bisnis dan sistem.', isActive: true, deleted: false },
  { id: 'pos-accountant', organizationUnitId: 'unit-keu', code: 'POS-006', name: 'Akuntan', positionTypeId: 'type-pos-fungsional', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Staf', description: 'Menyusun laporan keuangan perusahaan.', isActive: true, deleted: false },
  { id: 'pos-tax', organizationUnitId: 'unit-keu', code: 'POS-007', name: 'Staf Pajak', positionTypeId: 'type-pos-pelaksana', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Pelaksana', description: 'Mengelola kewajiban perpajakan perusahaan.', isActive: true, deleted: false },
  { id: 'pos-warehouse', organizationUnitId: 'unit-ops', code: 'POS-008', name: 'Staf Gudang', positionTypeId: 'type-pos-pelaksana', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Pelaksana', description: 'Mengelola persediaan dan barang gudang.', isActive: true, deleted: false },
  { id: 'pos-hr-head', organizationUnitId: 'unit-sdm', code: 'POS-009', name: 'Kepala Departemen SDM', positionTypeId: 'type-pos-struktural', parentPositionId: '', echelonId: 'ESELON-III', allowsMultipleHolders: false, levelLabel: 'Manajer', description: 'Memimpin pengelolaan sumber daya manusia.', isActive: true, deleted: false },
  { id: 'pos-payroll', organizationUnitId: 'unit-sdm', code: 'POS-010', name: 'Staf Payroll', positionTypeId: 'type-pos-pelaksana', parentPositionId: 'pos-hr-head', echelonId: 'NON-ESELON', allowsMultipleHolders: true, levelLabel: 'Pelaksana', description: 'Mengelola administrasi penggajian karyawan.', isActive: true, deleted: false },
  { id: 'pos-recruiter', organizationUnitId: 'unit-sdm-rek', code: 'POS-011', name: 'Staf Rekrutmen', positionTypeId: 'type-pos-pelaksana', parentPositionId: 'pos-hr-head', echelonId: 'NON-ESELON', allowsMultipleHolders: true, levelLabel: 'Pelaksana', description: 'Melaksanakan proses rekrutmen dan seleksi.', isActive: true, deleted: false },
  { id: 'pos-marketing', organizationUnitId: 'unit-mkt', code: 'POS-012', name: 'Social Media Specialist', positionTypeId: 'type-pos-fungsional', parentPositionId: '', echelonId: '', allowsMultipleHolders: true, levelLabel: 'Staf', description: 'Mengelola konten dan kampanye media sosial.', isActive: true, deleted: false },
];

export const defaultOrgOffices: OfficeRow[] = [
  { id: 'office-kp-bdg', officeTypeId: 'type-office-pusat', parentOfficeId: '', code: 'KP-BDG', name: 'Kantor Pusat Bandung', addressLine: 'Jl. Ir. H. Juanda No. 100', provinceId: 'prov-jabar', cityId: 'city-bandung', districtId: 'dist-coblong', villageId: 'vill-dago', phoneNumber: '022 1234 5678', isActive: true, deleted: false },
  { id: 'office-kc-jkt', officeTypeId: 'type-office-cabang', parentOfficeId: 'office-kp-bdg', code: 'KC-JKT', name: 'Kantor Cabang Jakarta', addressLine: 'Jl. HR Rasuna Said No. 5', provinceId: 'prov-dki', cityId: 'city-jaksel', districtId: 'dist-setiabudi', villageId: 'vill-setiabudi', phoneNumber: '021 555 0101', isActive: true, deleted: false },
  { id: 'office-kc-bks', officeTypeId: 'type-office-cabang', parentOfficeId: 'office-kp-bdg', code: 'KC-BKS', name: 'Kantor Cabang Bekasi', addressLine: 'Jl. Ahmad Yani No. 12', provinceId: 'prov-jabar', cityId: 'city-bekasi', districtId: 'dist-bekasi-barat', villageId: 'vill-bintara', phoneNumber: '021 888 0202', isActive: true, deleted: false },
];

export const defaultProvinces: RegionRef[] = [
  { id: 'prov-jabar', code: '32', name: 'Jawa Barat' },
  { id: 'prov-dki', code: '31', name: 'DKI Jakarta' },
];

export const defaultCities: CityRef[] = [
  { id: 'city-bandung', code: '3273', name: 'Kota Bandung', provinceId: 'prov-jabar' },
  { id: 'city-bekasi', code: '3275', name: 'Kota Bekasi', provinceId: 'prov-jabar' },
  { id: 'city-jaksel', code: '3174', name: 'Kota Jakarta Selatan', provinceId: 'prov-dki' },
  { id: 'city-jakpus', code: '3173', name: 'Kota Jakarta Pusat', provinceId: 'prov-dki' },
];

export const defaultDistricts: DistrictRef[] = [
  { id: 'dist-coblong', code: '327309', name: 'Coblong', cityId: 'city-bandung' },
  { id: 'dist-cicendo', code: '327306', name: 'Cicendo', cityId: 'city-bandung' },
  { id: 'dist-bekasi-barat', code: '327505', name: 'Bekasi Barat', cityId: 'city-bekasi' },
  { id: 'dist-setiabudi', code: '317406', name: 'Setiabudi', cityId: 'city-jaksel' },
  { id: 'dist-kebayoran', code: '317404', name: 'Kebayoran Baru', cityId: 'city-jaksel' },
  { id: 'dist-menteng', code: '317301', name: 'Menteng', cityId: 'city-jakpus' },
];

export const defaultVillages: VillageRef[] = [
  { id: 'vill-dago', code: '3273091001', name: 'Dago', districtId: 'dist-coblong', postalCode: '40135' },
  { id: 'vill-lebak-siliwangi', code: '3273091002', name: 'Lebak Siliwangi', districtId: 'dist-coblong', postalCode: '40132' },
  { id: 'vill-pasteur', code: '3273061001', name: 'Pasteur', districtId: 'dist-cicendo', postalCode: '40161' },
  { id: 'vill-pajajaran', code: '3273061002', name: 'Pajajaran', districtId: 'dist-cicendo', postalCode: '40173' },
  { id: 'vill-bintara', code: '3275051001', name: 'Bintara', districtId: 'dist-bekasi-barat', postalCode: '17136' },
  { id: 'vill-kranji', code: '3275051002', name: 'Kranji', districtId: 'dist-bekasi-barat', postalCode: '17135' },
  { id: 'vill-setiabudi', code: '3174061001', name: 'Setiabudi', districtId: 'dist-setiabudi', postalCode: '12910' },
  { id: 'vill-karet', code: '3174061002', name: 'Karet Kuningan', districtId: 'dist-setiabudi', postalCode: '12940' },
  { id: 'vill-senayan', code: '3174041001', name: 'Senayan', districtId: 'dist-kebayoran', postalCode: '10270' },
  { id: 'vill-selong', code: '3174041002', name: 'Selong', districtId: 'dist-kebayoran', postalCode: '12110' },
  { id: 'vill-menteng', code: '3173011001', name: 'Menteng', districtId: 'dist-menteng', postalCode: '10310' },
  { id: 'vill-gondangdia', code: '3173011002', name: 'Gondangdia', districtId: 'dist-menteng', postalCode: '10350' },
];
