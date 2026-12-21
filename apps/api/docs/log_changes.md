# Log Changes - API HRIS

## [1.2.0] - 2026-12-20

### Added
- **Payroll menu & generic CRUD frontend**: halaman config-driven di bawah sidebar **Pengaturan Payroll** untuk Dashboard Payroll, Validasi & Approval, Referensi Payroll (12 tab), Parameter Perhitungan (9 tab), Setup Gaji Pegawai (11 tab), Pasca Penggajian (18 tab), Presensi & Cuti BMIS (5 tab + rekap kehadiran), Master Kepegawaian (13 tab), dan Feature Flag. Total 68 konfigurasi CRUD memakai `genericCrud.ts`, `GenericCrudPanel.vue`, dan `CrudTabsPage.vue`.
- **Backend generic CRUD**: endpoint `/api/master/{table}` dan `/api/payroll/{table}`, perluasan `/api/ref/{table}` dengan `salary_component_categories`, `salary_component_rules`, dan `payroll_approvals`; migrasi `20261220000000_create_ref_payroll_approvals.sql`.
- **Payroll calculation & BMIS**: endpoint `POST /api/payroll/runs/{id}/calculate` dan `GET /api/bmis/attendance-recap`.
- **Feature flag admin**: endpoint `GET/POST/PUT /api/admin/feature-flags` di `featureflag/handler/admin.go` dan `featureflag/repository/repository.go`; menu Feature Flag dipindahkan ke `/pengaturan/feature-flag`.
- **Auth & access management**: perbaikan kontrak CRUD user/role/permission/menu di frontend (`userApi.ts`, `roleApi.ts`, `permissionApi.ts`, `menuApi.ts`), mapping user-role dan role-permission (`accessApi.ts`), modal mapping di `UserManagement.vue` dan `RoleManagement.vue`; backend `user/handler.go`, `user/store.go`, dan `access` telah diselaraskan.
- **Dokumentasi**: `docs/payroll_flow.md` berisi alur setup sampai approval dan tahap akhir payroll beserta endpoint, tabel, status, dan keterbatasan implementasi.
- **Testing CRUD menu (frontend Vitest)**:
  - `services/tests/genericCrud.test.ts`: request list/create/update/delete/action, error API, konversi payload field (number, boolean, JSON, partial), dan format nilai tabel.
  - `services/tests/payrollCrudConfigs.test.ts`: validasi kontrak 68 tab menu (key unik, endpoint unik, field/kolom/opsi/aksi valid), lifecycle list-create-update-delete untuk setiap tab, aturan `canDelete`, dan visibilitas aksi BMIS cuti/lembur.
  - `services/tests/accessCrudApi.test.ts`: CRUD user (filter, pagination, password opsional saat update), role, permission, menu (mapping `uri`/`order`/`parent_id`), dan feature flag.
  - `services/tests/payrollCrudRepositories.test.ts`: CRUD repository Komponen Gaji, Grade Pegawai, Eselon/Level Jabatan, Validasi & Approval, dan Penetapan Gaji Pegawai.
- **Testing backend Go**:
  - `internal/refdata/handler_test.go`: validasi body/field, `decodeValue`, `parseFilter`, handler table tidak dikenal/body invalid, dan mapping error CRUD (404/400/409/500).
  - `internal/refdata/tests/registry_test.go`: jumlah registry, tabel unik, dan keberadaan `payroll_approvals`.
  - `internal/router/tests/router_test.go`: verifikasi route CRUD menu (ref/master/payroll/bmis/access/feature flag) terdaftar dan terlindungi auth; memperbaiki signature `router.New` yang stale di test.

### Changed
- **Sidebar**: menu payroll dikelompokkan dalam dropdown **Pengaturan Payroll**; active state mencakup `/pengaturan/feature-flag`.
- **Referensi validasi approval**: repository frontend memakai `/ref/payroll_approvals` (bukan data lokal/seed).

### Fixed
- **internal/user/store.go**: `last_login_date` saat create user diisi `now()` (sebelumnya string kosong yang memicu PostgreSQL `SQLSTATE 22007` / HTTP 500).
- **internal/user/handler.go**: response user menyertakan `id_identitas`/`id_user_group`, validasi create, mapping duplicate ke 409, dan update hanya meng-hash password baru bila diisi.

### Test
- `npm run test -- --run` (apps/web): 25 file, 196 test lulus.
- `go test ./internal/refdata/... ./internal/router/tests` dan `go build ./internal/...` (apps/api): lulus.
- Catatan: `go test ./internal/...` masih gagal compile di `internal/config/tests` karena kontrak config legacy (`config.LoadMigration`/field lama) tidak cocok dengan `internal/config` saat ini; tidak terkait perubahan payroll/CRUD ini.

## [1.1.0] - 2026-11-27

### Added
- **internal/refdata/registry.go, store.go, handler.go**: Generic CRUD untuk 23 tabel `ref.*` via endpoint `GET/POST /api/ref/{table}`, `GET/PUT/DELETE /api/ref/{table}/{id}`. Tabel: `bpjs_health_rates`, `bpjs_labor_program_type`, `bpjs_labor_rates`, `daily_rate_configs`, `grade_salary_matrix`, `job_expense_rates`, `job_levels`, `leave_payroll_rules`, `monthly_component_configs`, `office_job_levels`, `office_level_component_amounts`, `pay_grades`, `pay_scheme_employment_types`, `pay_schemes`, `payroll_auto_controls`, `position_job_levels`, `progressive_tax_rates`, `ptkp_categories`, `ref_holidays` (hard delete), `salary_component_eligibilities`, `ter_rates`, `work_injury_office_tiers`, `work_injury_rates`. Soft delete otomatis untuk tabel dengan `deleted_at`; audit `created_by/updated_by` diisi `gen_random_uuid()` (shortcut: integer user ID tidak kompatibel dengan uuid column). Error mapping: 404/409/400/500.
- **internal/access/store.go, handler.go**: CRUD roles, permissions (authorize.roles/permissions), menus (authorize.menus), mapping user↔role (model_has_roles) dan role↔permission (role_has_permissions) dengan validasi EXISTS. Delete hard (no soft delete).
- **internal/router/router.go**: Wire semua route baru (roles, permissions, menus, mapping, ref generic) dibungkus `auth.RequireAdmin`.
- **docs/testing_api.md**: Update total - hapus section Users/BPJS/Pajak/Payroll yang aspirasional (belum diimplementasikan), tambah section "Ref Master Data (Generic CRUD)" dengan daftar 23 tabel + contoh job_levels & ref_holidays, Quick Summary diperbarui.

### Changed
- **authorize.tbl_user**: Seed admin password di-set ke MD5(`admin123`) agar konsisten dengan login verification.
- **Salary endpoints**: Response delete sekarang `204 No Content` (sebelumnya `200 JSON`), konsisten dengan ref generic.

### Fixed
- **internal/access/store.go**: Cast eksplisit `::bigint` di INSERT mapping untuk menghindari SQLSTATE 42P08 "inconsistent type deduction" (parameter $2: bigint vs integer).

### Test
- Unit test smoke `TestSmokeRef` (job_levels, daily_rate_configs, ref_holidays CRUD + filter + soft/hard delete) dan `TestSmokeAccess` (roles/permissions/menus CRUD + mapping assign/list/remove) lolos.
- HTTP end-to-end smoke test via `GET /api/login` (Basic Auth admin:admin123) → semua 35+ endpoint baru lolos.

## [1.0.0] - 2026-11-25

### Fixed
- **internal/router/router.go**: Pindahkan route auth (`GET /api/login`, `DELETE /api/logout`) keluar dari middleware chain `RequireAdmin` - sebelumnya login selalu 401 karena dicek role admin sebelum bisa login
- **internal/auth/handler.go**: Tambahkan `LOWER()` di query SQL username agar case-insensitive - DB mungkin menyimpan username dengan case berbeda (Admin vs admin)
- **internal/config/config.go**: Perbaiki pembacaan env var `DB_NAME` - sebelumnya salah baca `NAME_DB` yang menyebabkan connection string break dan error `FATAL: database "sslmode=disable" tidak ada`
- **.env**: Hapus `REDIS_PASSWORD=db_hris_pass` - Redis development running tanpa password, password menyebabkan connect failure di awal server

### Fixed (Database)
- **authorize.tbl_user**: Lakukan `UPDATE ... SET passwd = TRIM(BOTH ' ' FROM passwd)` untuk user admin - hash MD5 memiliki spasi trailing yang menyebabkan perbandingan password selalu gagal

### Added
- **docs/plan/plan_bppjs_pajak.md**: Plan referensi untuk pengaturan BPPJS dan pajak di database hris_v2 - mencakup 60+ tabel di schema `ref`, `payroll`, `master`, beserta endpoint API yang dibutuhkan
- **docs/plan/plan_pengaturan-ref.md**: Plan referensi konfigurasi awal HRIS menggunakan tabel `authorize.tbl_user` legacy dan model role/permission Laravel-style

### Changed
- **Build**: `go build ./cmd/api/...` berhasil tanpa error setelah 3 fix di atas
- **Server**: `go run .\cmd\api\main.go` start berhasil di port `:8080`
- **Login test**: `curl -X GET http://localhost:8080/api/login -H "Authorization: Basic YWRtaW46YWRtaW4xMjM="` return token `{token}`

### Note
- Hanya melakukan perbaikan bug + penambahan dokumentasi
- Tidak menambah fitur baru, hanya memperbaiki alur yang sudah ada
- **Perbedaan schema di hris_v2:**
  - **`authorize`**: Tabel lama HRIS untuk otentikasi (tbl_user + MD5 password, roles/permissions untuk login). Digunakan oleh fitur login & CRUD user.
  - **`ref`**: Tabel referensi BPJS & pajak (bpjs_health_rates, progressive_tax_rates, ptkp_categories, dll). Digunakan oleh fitur BPPJS & pengaturan pajak.
- Redis mode development: password kosong, produksi wajib di-set
- Hanya admin role yang boleh akses endpoint terproteksi setelah login sukses
