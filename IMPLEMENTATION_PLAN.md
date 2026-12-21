# Implementation Plan - HRIS BMIS Full Feature Rollout

## Phase 1: Auth Foundation (User/Role/Menu) - **START HERE**

### 1.1 Manajemen User
- [ ] Page: `/kepegawaian/user` (list, search, pagination)
- [ ] Page: `/kepegawaian/user/tambah` (form create)
- [ ] Page: `/kepegawaian/user/:id/ubah` (form edit)
- [ ] API: Backend sudah ada (`/api/users` - perlu check)

### 1.2 Manajemen Role
- [ ] Page: `/kepegawaian/role` (list)
- [ ] Page: `/kepegawaian/role/tambah` & `:id/ubah`
- [ ] API: ✅ Backend ada (`/api/roles` CRUD)

### 1.3 Manajemen Permission
- [ ] Page: `/kepegawaian/permission` (list)
- [ ] Page: `/kepegawaian/permission/tambah` & `:id/ubah`
- [ ] API: ✅ Backend ada (`/api/permissions` CRUD)

### 1.4 Manajemen Menu
- [ ] Page: `/kepegawaian/menu` (tree/list)
- [ ] Page: `/kepegawaian/menu/tambah` & `:id/ubah`
- [ ] API: ✅ Backend ada (`/api/menus` CRUD)

### 1.5 User-Role Mapping
- [ ] Page: `/kepegawaian/user/:id/role` (assign roles)
- [ ] API: ✅ Backend ada (`/api/users/{id}/roles`)

### 1.6 Role-Permission Mapping
- [ ] Page: `/kepegawaian/role/:id/permission` (assign permissions)
- [ ] API: ✅ Backend ada (`/api/roles/{id}/permissions`)

### 1.7 Feature Flag
- [ ] Page: `/pengaturan/feature-flag`
- [ ] API: ❌ Perlu buat backend

---

## Phase 2: Payroll Core - Penetapan Gaji Pegawai

### 2.1 Penetapan Gaji Pegawai (Main)
- [ ] Page: `/payroll/penetapan-gaji` (daftar pegawai + filter)
- [ ] Page: `/payroll/penetapan-gaji/:id` (detail slip preview)
- [ ] Page: `/payroll/penetapan-gaji/tambah` (form pilih pegawai, skema, golongan, gaji pokok, komponen)
- [ ] API: `/api/payroll/employee-pay-assignments` (perlu buat handler)

### 2.2 Setup Parameter Payroll
- [ ] Page: `/payroll/setup-parameter` (tab: BPJS, PTKP, PPh, TER, Daily Rate)
- [ ] API: Sudah ada di ref tables, perlu endpoint gabungan

### 2.3 Dashboard Payroll & Approval Hasil
- [ ] Page: `/payroll/dashboard` (trigger manual, config popup, list run, approve, lock)
- [ ] API: `POST /api/payroll/runs/{id}/calculate` ✅, perlu CRUD payroll_runs + approval

---

## Phase 3: Master Data Lengkap

### 3.1 Identitas Pegawai
- [ ] Page: `/kepegawaian/identitas` (CRUD person_identifiers)

### 3.2 Golongan (Civil Service Ranks)
- [ ] Page: `/kepegawaian/golongan` (CRUD civil_service_ranks)

### 3.3 Penempatan (Employment Assignments)
- [ ] Page: `/kepegawaian/penempatan` (CRUD employment_assignments)

### 3.4 Status Kepegawaian
- [ ] Page: `/kepegawaian/status` (CRUD employment_statuses)

### 3.5 Keluarga
- [ ] Page: `/kepegawaian/keluarga` (CRUD family_members)

### 3.6 Rekening Bank
- [ ] Page: `/kepegawaian/rekening` (CRUD employee_bank_accounts)

---

## Phase 4: Referensi Payroll Lengkap

### 4.1 BPJS Kesehatan
- [ ] Page: `/payroll/ref/bpjs-kesehatan` (CRUD bpjs_health_rates)

### 4.2 BPJS Ketenagakerjaan
- [ ] Page: `/payroll/ref/bpjs-ketenagakerjaan` (program type + rates + injury tiers)

### 4.3 PTKP
- [ ] Page: `/payroll/ref/ptkp` (CRUD ptkp_categories)

### 4.4 Tarif Progresif PPh 21
- [ ] Page: `/payroll/ref/pph21` (CRUD progressive_tax_rates)

### 4.5 TER
- [ ] Page: `/payroll/ref/ter` (CRUD ter_rates)

### 4.6 Job Level
- [ ] Page: `/payroll/ref/job-level` (CRUD job_levels)

### 4.7 Hari Libur
- [ ] Page: `/payroll/ref/hari-libur` (CRUD ref_holidays)

### 4.8 Komponen Bulanan
- [ ] Page: `/payroll/ref/komponen-bulanan` (CRUD monthly_component_configs)

### 4.9 Aturan Cuti Payroll
- [ ] Page: `/payroll/ref/aturan-cuti` (CRUD leave_payroll_rules)

### 4.10 Kontrol Payroll Otomatis
- [ ] Page: `/payroll/ref/kontrol-otomatis` (CRUD payroll_auto_controls)

---

## Phase 5: Komponen Eselon & Gaji per Grade

### 5.1 Komponen Eselon per Kantor
- [ ] Page: `/payroll/komponen-eselon-kantor` (CRUD office_level_component_amounts)

### 5.2 Gaji per Grade (Matriks)
- [ ] Page: `/payroll/gaji-per-grade` (CRUD grade_salary_matrix)

---

## Phase 6: Kontrak, BPJS, Pajak Pegawai

### 6.1 Kontrak Pegawai
- [ ] Page: `/payroll/kontrak` (CRUD employee_contracts)

### 6.2 Kepesertaan BPJS Pegawai
- [ ] Page: `/payroll/bpjs-pegawai` (CRUD employee_bpjs_memberships)

### 6.3 Profil Pajak Pegawai
- [ ] Page: `/payroll/profil-pajak` (CRUD employee_tax_profiles)

---

## Phase 7: Pasca Penggajian

### 7.1 Pinjaman
- [ ] Page: `/payroll/pinjaman` (CRUD employee_loans + installments)

### 7.2 Periode & Run Payroll
- [ ] Page: `/payroll/periode` (CRUD payroll_periods)
- [ ] Page: `/payroll/run` (CRUD payroll_runs + trigger)

### 7.3 Item Gaji
- [ ] Page: `/payroll/item-gaji` (view payroll_items + lines)

### 7.4 Slip Gaji
- [ ] Page: `/payroll/slip-gaji` (view payslips + generate)

### 7.5 Pembayaran
- [ ] Page: `/payroll/pembayaran` (payment_batches + transactions)

---

## Technical Notes

### Frontend Pattern (ikuti yang ada):
- `PageList.vue` → list + search + pagination + actions
- `PageForm.vue` → create/edit (reuse same component)
- `useXxxStore.ts` → composable state + repository
- `xxxRepository.ts` → API calls (pakai generic ref handler)
- Types di `src/types/xxx.ts`

### Backend Pattern:
- Generic ref handler: `/api/ref/{table}` & `/api/master/{table}` ✅ sudah ada
- Dedicated handler untuk complex: salary_component, bmis, payroll
- Auth: `requireAdmin` middleware ✅

### UI/Layout Rules (JANGAN DIUBAH):
- Sidebar structure ✅
- Card/table/form components di `src/components/payroll/` & `src/components/common/`
- Toast, ConfirmDialog, FormField, StatusSwitch
- Tailwind + lucide-vue-next icons
- Breadcrumb dari router meta

---

## Current Status: Starting Phase 1.1 - Manajemen User