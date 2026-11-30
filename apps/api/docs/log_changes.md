# Log Changes - API HRIS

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
