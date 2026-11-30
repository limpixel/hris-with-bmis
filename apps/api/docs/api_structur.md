# API Struktur — HRIS

Dokumen ini merupakan mapping lengkap antara **data model** (`apps/data-model`), **kontrak API** (`apps/api/openapi.yaml`), **implementasi Go** (`apps/api/internal/**`), dan **klien web** (`apps/web/src/http/**`).

## 1. Struktur folder API

```
apps/api/
├── cmd/api/main.go              # titik masuk binary Go
├── openapi.yaml                 # sumber kuncinya: definisi endpoint & respons
├── go.mod / go.sum              # dependensi Go
├── Dockerfile
├── tests/integration/router_test.go
└── internal/
    ├── config/                  # pemuatan konfigurasi (.env / environment)
    ├── health/                  # handler liveness + readiness
    ├── httpapi/                 # plumbing HTTP (server, responder JSON, middleware)
    └── router/                  # pendaftaran route + assemble middleware
```

## 2. Data model (`apps/data-model/`)

### File sumber
- `db_hris_group_3.sql` — skema PostgreSQL lengkap (CREATE SCHEMA, TYPE, TABLE, INDEX, COMMENT)
- `erd_hris_group_3.html` — diagram ER

### Skema database

| Skema | Tujuan |
|-------|--------|
| `master` | Data karyawan, jabatan, kantor, echelon, golongan, status kepegawaian, keluarga |
| `bmis` | Kehadiran, cuti, lembur, roster |
| `authorize` | User dan autentikasi |
| `ref` | Referensi: libur, BPJS, grade, komponen gaji, pajak, tarif, dll. |
| `payroll` | Transaksi payroll, item gaji, pemotongan, pembayaran, slip gaji |

### Tabel inti (ringkasan)

**master**
- `employees` — karyawan (titik acuan semua data payroll)
- `people` — data pribadi
- `person_identifiers` — identitas pribadi (NIK, NPWP, dll.)
- `offices` — kantor
- `positions` — posisi jabatan
- `echelons` — echelon
- `civil_service_ranks` — pangkat ASN
- `employment_assignments` — penempatan karyawan ke jabatan/kantor
- `employment_types` — jenis kepegawaian
- `employment_statuses` — status kepegawaian
- `employment_status_histories` — riwayat perubahan status
- `family_members` — anggota keluarga
- `employee_bank_accounts` — rekening bank karyawan

**bmis**
- `ref_leave_types` — jenis cuti
- `trx_employee_rosters` — roster karyawan
- `trx_attendances` — transaksi kehadiran
- `trx_leave_requests` — permintaan cuti
- `trx_overtime_assignments` — asignasi lembur

**authorize**
- `users` — user aplikasi (terkait karyawan)

**ref**
- `ref_holidays` — hari libur
- `bpjs_health_rates` / `bpjs_labor_program_type` / `bpjs_labor_rates` — tarif BPJS
- `config_revisions` — audit perubahan konfigurasi
- `grade_salary_matrix` — matriks gaji pokok per grade
- `job_levels` — level jabatan
- `daily_rate_configs` — konfigurasi tarif harian
- `leave_payroll_rules` — aturan pengaruh cuti ke gaji
- `monthly_component_configs` — konfigurasi komponen bulanan
- `office_job_levels` — mapping kantor × level jabatan × grade
- `office_level_component_amounts` — jumlah komponen per kantor/level/grade
- `pay_grades` — grade gaji
- `pay_scheme_employment_types` / `pay_schemes` — skema gaji
- `payroll_auto_controls` — kontrol otomatisasi payroll
- `position_job_levels` — mapping posisi × level jabatan
- `progressive_tax_rates` — tarif pajak progresif
- `ptkp_categories` — kategori PTKP
- `salary_component_categories` / `salary_components` / `salary_component_eligibilities` / `salary_component_rules` — komponen gaji
- `ter_rates` — tarif TER
- `work_injury_office_tiers` / `work_injury_rates` — tingkat kecelakaan kerja

**payroll**
- `attendance_summaries` — ringkasan kehadiran per periode
- `employee_bpjs_memberships` — keanggotaan BPJS karyawan
- `employee_component_assignments` — asignasi komponen gaji karyawan
- `employee_contracts` — kontrak karyawan
- `employee_dependent_history` — riwayat tanggungan
- `employee_family_allowance_status` — status tunjangan keluarga
- `employee_grade_level_assignments` — asignasi grade/level karyawan
- `employee_loan_installments` / `employee_loans` — pinjaman karyawan
- `employee_pay_assignments` — asignasi skema gaji karyawan
- `employee_tax_profiles` — profil pajak karyawan
- `employee_variable_allowances` — tunjangan variabel
- `payment_batches` / `payment_transactions` — batch dan transaksi pembayaran
- `payroll_approvals` — persetujuan payroll
- `payroll_item_adjustments` / `payroll_item_lines` / `payroll_item_social_security_details` / `payroll_item_tax_details` / `payroll_items` — item payroll dan detailnya
- `payroll_periods` / `payroll_run_logs` / `payroll_runs` / `payroll_trigger_logs` / `payroll_year_end_settlements` — periode, run, log, dan penyelesaian akhir tahun payroll
- `payslip_documents` / `payslips` — slip gaji

### Tipe enumerasi
- `master.worker_category`: PERMANENT, CONTRACT, DAILY
- `bmis.attendance_status`: ON_TIME, LATE, ABSENT, PERMITTED, LEAVE
- `bmis.attendance_source`: SELF_SERVICE, MANUAL_ENTRY, SYSTEM_LEAVE
- `bmis.leave_request_status`: DRAFT, SUBMITTED, APPROVED, REJECTED, CANCELLED
- `bmis.overtime_assignment_status`: PLANNED, COMPLETED, VERIFIED, REJECTED
- `bmis.day_type`: WORKDAY, REST_DAY, PUBLIC_HOLIDAY

Semua primary key adalah `uuid`. Tabel `ref.*` dan `payroll.*` sebagian besar memiliki kolom audit `created_by`, `created_at`, `updated_by`, `updated_at`, `deleted_by`, `deleted_at`.

## 3. Kontrak API (`apps/api/openapi.yaml`)

Format: OpenAPI 3.1.0. Base path: `/api`.

### Endpoint saat ini

| Method | Path | OperationId | Tags | Respons |
|--------|------|-------------|------|---------|
| GET | `/api/healthz` | `getLiveness` | health | 200 `Liveness` |
| GET | `/api/readyz` | `getReadiness` | health | 200 `Readiness` / 503 `ErrorEnvelope` |

### Skema respons (components/schemas)

- `Liveness`: `{ status: "ok" }`
- `Readiness`: `{ status: "ok", checks: { [name]: "ok" } }`
- `ErrorEnvelope`: `{ error: ErrorBody }`
- `ErrorBody`: `{ code, message, details?: ErrorDetail[], request_id }`
- `ErrorDetail`: `{ field, code }`

### Header respons
- `X-Request-ID`: request identifier, juga ditulis ke server log.

Catatan: `openapi.yaml` saat ini **hanya** mencakup endpoint health. Tabel di `apps/data-model` belum memiliki endpoint API. Endpoint baru harus ditambahkan ke `openapi.yaml`, lalu dijalankan `pnpm gen:api` untuk menghasilkan `apps/web/src/http/schema.gen.ts`, kemudian handler Go diimplementasikan di `apps/api/internal/`.

## 4. Implementasi Go (`apps/api/internal/`)

### `cmd/api/main.go`
- Memuat `.env` (opsional, tidak error jika hilang)
- Memuat konfigurasi melalui `config.Load(os.Getenv)`
- Inisialisasi Redis client (`go-redis/v9`)
- Membangun HTTP server melalui `httpapi.NewServer` dengan handler dari `router.New`
- Graceful shutdown dengan timeout 10 detik

### `internal/router/router.go`
- Membuat `http.Handler` dengan route:
  - `GET /api/healthz` → `healthHandler.Live`
  - `GET /api/readyz` → `healthHandler.Ready`
  - fallback `/` → `rs.NotFound`
- Middleware rantai (`httpapi.Chain`):
  1. `RequestID` — menambahkan request ID ke konteks
  2. `AccessLog` — log akses
  3. `Recover` — panik recovery + respons error
  4. `LimitBody` — batas body 1 MiB

### `internal/httpapi/`
- `server.go` — `http.Server` dengan timeout baca/tulis/idle
- `respond.go` — `Responder` untuk menulis JSON respons dan error envelope sesuai `openapi.yaml`
- `middleware.go` — implementasi middleware (RequestID, AccessLog, Recover, LimitBody)

### `internal/health/`
- `handler.go` — `Handler` dengan map `map[string]Check`
  - `Live`: selalu mengembalikan `{"status": "ok"}` tanpa memeriksa dependensi
  - `Ready`: menjalankan semua check (saat ini hanya `redis`), mengembalikan 503 jika ada yang gagal

### `internal/config/`
- `config.go` — pemuatan konfigurasi dari environment
- `config_test.go` — tes konfigurasi

## 5. Klien web (`apps/web/src/http/`)

### `schema.gen.ts`
- Dihasilkan otomatis oleh `openapi-typescript` dari `openapi.yaml`
- **Jangan diedit secara langsung**
- Berisi tipe TypeScript untuk `paths`, `components.schemas`, `operations`

### `client.ts`
- `getJson<T>(path, schema, options)` — pemanggilan `fetch` ke `${VITE_API_ORIGIN}/api${path}`
- Validasi respons dengan Zod schema
- Mengembalikan `ApiResult<T>` (`{ ok: true, data }` atau `{ ok: false, error }`)
- Menangani timeout, jaringan, error envelope, dan contract mismatch (`ApiContractError`)
- Error sisi klien: `CLIENT_TIMEOUT`, `CLIENT_NETWORK`, `CLIENT_UNEXPECTED_RESPONSE`

## 6. Alur mapping data → API

```
apps/data-model/db_hris_group_3.sql  (sumber data)
        │
        ▼
apps/api/openapi.yaml  (definisi endpoint, request, respons)
        │
        ├─► pnpm gen:api  ► apps/web/src/http/schema.gen.ts  (type TS)
        │
        ▼
apps/api/internal/router/  (pendaftaran route Go)
        │
        ▼
apps/api/internal/health/  (handler implementasi)
        │
        ▼
apps/web/src/http/client.ts  (fetch ke /api/...)
```

## 7. Catatan penting

1. **Tabel SQL belum semua punya endpoint API.** Hanya healthz/readyz yang tersedia. Endpoint baru harus diimplementasikan secara bertahap: tambah ke `openapi.yaml` → `pnpm gen:api` → tulis handler Go → daftarkan di `router.go`.
2. `packageManager` repo adalah `pnpm@10.30.3`. Engine Node: `^22.18.0` atau `>=24.12.0`.
3. Module Go: `gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api`, Go 1.25.0.
4. Base path API adalah `/api` (dilihat di `openapi.yaml` servers dan prefix route di `router.go`).
5. Semua tabel menggunakan `uuid` sebagai primary key. Respons API sebaiknya mengekspos ID sebagai string UUID.
