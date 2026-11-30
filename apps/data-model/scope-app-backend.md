# Scope Aplikasi HRIS — Backend

**Status:** Draf untuk ditinjau  
**Tanggal:** 30 November 2026  
**Cakupan iterasi:** Backend API (`apps/api`) dan database PostgreSQL 5 schema  
**Belum termasuk iterasi ini:** Web (`apps/web`), mobile (`apps/mobile`), deployment produksi

---

## 1. Ringkasan

HRIS 2.0 adalah aplikasi untuk mengelola data kepegawaian, kehadiran, cuti, lembur,
referensi penggajian (BPJS, pajak, komponen gaji), dan payroll. Backend menyediakan
REST API JSON untuk web dan mobile. PostgreSQL menyimpan data; Redis menyimpan session
login.

Data model target ada di `apps/data-model/query-log.sql` dan `erd_hris_group_3.html`:
5 schema, 88 tabel.

| Schema | Jumlah tabel | Isi |
| ------ | ------------ | --- |
| `master` | 13 | Karyawan, orang, identitas, kantor, posisi, eselon, golongan, penempatan, status kepegawaian, keluarga, rekening bank |
| `bmis` | 5 | Jenis cuti, roster, kehadiran, pengajuan cuti, penugasan lembur |
| `authorize` | 16 | User, role, permission, menu, dan tabel legacy |
| `ref` | 27 | Referensi gaji, BPJS, pajak, grade, komponen gaji, hari libur, kontrol payroll |
| `payroll` | 27 | Kontrak, penetapan gaji, BPJS, pajak, pinjaman, periode, run, item gaji, slip, pembayaran |

`docs/data-model/hris.mermaid.md` dan `docs/data-model/bmis_development.mermaid.md`
adalah database legacy/referensi, bukan target aplikasi ini.

---

## 2. Tujuan

1. Menyediakan satu API kontrak-first yang dipakai web dan mobile, dengan bentuk error
   dan versi yang konsisten.
2. Menyediakan CRUD dan riwayat data karyawan sebagai sumber acuan payroll.
3. Menyediakan pengelolaan kehadiran, cuti, dan lembur beserta alur persetujuannya.
4. Menyediakan konfigurasi referensi gaji, BPJS, dan pajak yang bisa diubah tanpa
   mengubah kode.
5. Menyediakan proses payroll bulanan: perhitungan, persetujuan, slip gaji, dan catatan
   pembayaran.
6. Menjaga integritas data, keamanan akses, dan ketertelusuran perubahan.

**Non-goal iterasi ini:** tampilan web/mobile, migrasi data legacy, integrasi bank/pajak
eksternal, dan pelaporan/BI.

---

## 3. Aktor dan hak akses

| Aktor | Kebutuhan utama | Status saat ini |
| ----- | --------------- | --------------- |
| Admin / Super Admin | Kelola user, role, permission, menu; akses semua data | Sebagian — baru `RequireAdmin` |
| HR Staff | Kelola master karyawan, penempatan, status, referensi | Belum |
| Payroll Staff | Setup komponen, BPJS, pajak, periode, jalankan payroll | Belum |
| Supervisor / Approver | Setujui cuti, lembur, dan payroll | Belum — workflow ada, masih admin |
| Karyawan | Absen, ajukan cuti/lembur, lihat slip | Belum |

**Catatan:** saat ini seluruh endpoint terproteksi hanya memeriksa role `admin`.
Permission per endpoint sudah tersimpan di database tetapi belum ditegakkan. Penegakan
RBAC per permission masuk Fase 1.

---

## 4. Ruang lingkup backend

### 4.1 Fondasi platform — selesai

- Konfigurasi environment, koneksi PostgreSQL (`pgx`), Redis, graceful shutdown.
- Health check `/api/healthz` dan readiness `/api/readyz`.
- Request ID, access log, panic recovery, body limit 1 MiB, error envelope seragam.
- Dokumentasi API (Scalar) dari `openapi.yaml` yang tertanam di binary.
- Feature flag dari database dan laporan bug.

**Endpoint yang sudah ada:** `/api/healthz`, `/api/readyz`, `/api/v1/feature-flags`,
`/api/v1/bug-reports`.

### 4.2 Autentikasi dan otorisasi — sebagian

**Sudah ada:**

- Login Basic Auth (`GET /api/login`) dan logout (`DELETE /api/logout`), session Redis
  TTL 24 jam.
- CRUD role, permission, menu; mapping user–role dan role–permission.
- Tabel: `authorize.tbl_user`, `roles`, `permissions`, `menus`, `model_has_roles`,
  `role_has_permissions`.

**Belum:**

- User CRUD belum terpasang di router; update user belum ada.
- Permission per endpoint belum ditegakkan.
- Password masih MD5; login masih `GET` + Basic Auth; belum ada rate limit.
- Endpoint baru belum masuk `openapi.yaml`.

**Target:**

- User CRUD lengkap (termasuk update dan reset password).
- RBAC per permission, bukan hanya role `admin`.
- Rate limit login, hash password yang layak, dan sesi yang bisa dicabut.
- Semua endpoint terdokumentasi di kontrak.

### 4.3 Master karyawan — belum

**Tabel:** `employees`, `people`, `person_identifiers`, `offices`, `positions`,
`echelons`, `civil_service_ranks`, `employment_assignments`, `employment_types`,
`employment_statuses`, `employment_status_histories`, `family_members`,
`employee_bank_accounts`.

**Lingkup:**

- CRUD karyawan, data pribadi, identitas, keluarga, rekening bank.
- CRUD kantor, posisi, eselon, golongan, jenis/status kepegawaian.
- Penempatan dan riwayat status berlaku per tanggal; validasi rentang tanggal.
- Kolom sensitif (`person_identifiers`, `employee_bank_accounts`) wajib dilindungi;
  metode enkripsi dan pengelolaan kunci masih keputusan terbuka.

**Ketergantungan:** menjadi acuan payroll dan BMIS.

### 4.4 Referensi dan konfigurasi — sebagian besar selesai

**Tabel:** 27 tabel `ref`, termasuk BPJS, pajak, grade/level, komponen gaji, skema gaji,
hari libur, dan kontrol payroll.

**Sudah ada:**

- Generic CRUD untuk 23 tabel referensi lewat `/api/ref/{table}`.
- Endpoint khusus salary component, category, dan rule.
- Soft delete untuk tabel yang memiliki `deleted_at`; audit `created_by/updated_by`.

**Belum:**

- Validasi domain pada generic CRUD masih terbatas.
- `config_revisions` (audit perubahan konfigurasi) belum diekspos.
- Beberapa tabel memerlukan endpoint khusus dan validasi tumpang tindih tanggal
  berlaku (`effective_from`/`effective_to`).

**Target:** konfigurasi BPJS, pajak, dan komponen gaji bisa diubah dan diaudit tanpa
deploy ulang.

### 4.5 BMIS — selesai untuk admin, belum self-service

**Tabel:** `ref_leave_types`, `trx_employee_rosters`, `trx_attendances`,
`trx_leave_requests`, `trx_overtime_assignments`.

**Sudah ada:**

- CRUD jenis cuti, roster, kehadiran (termasuk input massal), pengajuan cuti, dan
  penugasan lembur.
- Alur cuti: submit, approve, reject, cancel.
- Alur lembur: verify, reject, lock.

**Belum:**

- Endpoint self-service karyawan (absen masuk/pulang, ajukan cuti/lembur, sisa cuti).
- Persetujuan oleh supervisor; saat ini semua aksi admin.
- Rekap kehadiran per periode yang siap dipakai payroll.
- Kuota cuti dan validasi saldo cuti.

**Aturan data model:** hanya cuti `APPROVED` dan lembur `VERIFIED` yang dipakai payroll.

### 4.6 Payroll — belum

**Tabel:** 27 tabel `payroll`.

**Lingkup MVP:**

- Setup karyawan: kontrak, penetapan skema gaji, komponen gaji, grade/level, BPJS,
  profil pajak, tanggungan keluarga, tunjangan keluarga.
- Periode dan run payroll, item gaji, komponen pendapatan/potongan, penyesuaian.
- Perhitungan: gaji bruto, potongan BPJS karyawan, PPh 21, pinjaman, potongan lain,
  dan gaji bersih.
- Persetujuan payroll dan log proses.
- Slip gaji dan dokumen slip.

**Lingkup lanjutan (setelah MVP stabil):**

- Pinjaman karyawan dan cicilan.
- Tunjangan variabel dan komponen insidental (THR, bonus).
- Batch/transaksi pembayaran — pencatatan saja, tanpa integrasi bank.
- Payroll otomatis terjadwal.
- Penyelesaian akhir tahun (year-end settlement).

**Di luar payroll:** integrasi H2H bank, e-filing pajak, dan ekspor jurnal akuntansi.

### 4.7 Operasional — selesai

- Feature flag untuk menggerbangi fitur yang belum siap.
- Laporan bug (anonim, di balik flag `bug_report`).
- Dokumentasi API dan log perubahan.

**Catatan:** laporan bug belum punya rate limit dan autentikasi; flag harus tetap mati
di staging/production sampai keduanya ada.

---

## 5. Ringkasan status implementasi

| Modul | Status | Catatan |
| ----- | ------ | ------- |
| Fondasi platform | Selesai | Health, Redis, PostgreSQL, error envelope, request ID |
| Feature flag | Selesai | Dari database, berlaku tanpa restart |
| Laporan bug | Selesai | Anonim; belum aman untuk production |
| Autentikasi | Sebagian | Login/logout jalan; MD5, Basic Auth, belum rate limit |
| User CRUD | Belum terpasang | Kode ada; route belum didaftarkan; update belum ada |
| Role, permission, menu, mapping | Selesai | Baru dicek lewat role `admin` |
| Referensi (23 tabel) | Selesai | Generic CRUD; validasi domain terbatas |
| Salary component, category, rule | Selesai | Endpoint khusus |
| BMIS (admin) | Selesai | CRUD + workflow cuti/lembur |
| BMIS self-service | Belum | Absen, pengajuan, persetujuan supervisor |
| Master karyawan | Belum | 13 tabel `master` belum punya endpoint |
| Payroll | Belum | 27 tabel `payroll` belum punya endpoint |
| Kontrak OpenAPI | Sebagian | Baru 4 endpoint; endpoint lain belum masuk spec |
| Migration skema | Sebagian | Baru feature flag dan bug report; skema HRIS dari script |

---

## 6. Di luar ruang lingkup iterasi ini

- Tampilan dan interaksi web (`apps/web`) serta mobile (`apps/mobile`).
- Migrasi data dari database legacy `hris` dan `bmis_development`.
- Integrasi bank (H2H), e-filing pajak, email/WhatsApp/push notification, SSO/LDAP.
- Pembuatan PDF dan penyimpanan file; backend hanya menyimpan metadata/URL.
- Dashboard, OLAP, dan laporan analitik.
- Multi-tenant atau multi-perusahaan.
- Deployment produksi, HA, backup, dan hardening infrastruktur.
- Payroll year-end dan penjadwalan otomatis pada MVP.

---

## 7. Batasan dan asumsi

- Satu organisasi, satu mata uang (IDR), zona waktu `Asia/Jakarta`.
- PostgreSQL 14+ dan Redis; tanpa ORM, SQL eksplisit dan berparameter.
- Database 5 schema adalah sumber kebenaran. ERD legacy hanya referensi.
- Tabel `authorize` legacy dipertahankan pada fase ini; perbaikan autentikasi
  direncanakan, bukan dilakukan diam-diam.
- Endpoint baru memakai `/api/v1/...`; endpoint lama tanpa versi dipertahankan sampai
  klien dimigrasikan.
- `openapi.yaml` adalah sumber kontrak; perubahan handler harus disertai perubahan spec.
- Tidak ada penyimpanan file; unggahan dokumen di luar cakupan sampai storage disepakati.
- Perhitungan BPJS dan PPh 21 harus divalidasi HR/finance sebelum dipakai produksi.

---

## 8. Kebutuhan non-fungsional

- **Keamanan:** autentikasi dan RBAC, rate limit login, hash password yang layak,
  HTTPS di produksi, rahasia tidak masuk log, data sensitif terlindungi.
- **Integritas:** foreign key, transaksi database untuk payroll run, audit kolom,
  soft delete sesuai model, validasi rentang tanggal.
- **Kinerja:** pagination dan filter pada daftar, index pada kolom pencarian, payroll
  run diproses per batch; `statement_timeout` 30 detik.
- **Observability:** request ID, log terstruktur, health/readiness.
- **Kontrak:** OpenAPI 3.1, tipe web digenerate, error envelope dan `X-Request-ID`.
- **Testing:** unit test untuk perhitungan payroll, integration test untuk query dan
  workflow, E2E setelah web tersedia.
- **Dokumentasi:** README, log perubahan, dan catatan keputusan diperbarui.

---

## 9. Tahapan

| Fase | Lingkup | Kriteria selesai |
| ---- | ------- | ---------------- |
| **0 — Fondasi & admin** (selesai) | Platform, auth, access, ref, salary component, BMIS admin, flag, bug report | Login, CRUD referensi/BMIS, health check berjalan |
| **1 — Kontrak & master data** | OpenAPI untuk endpoint yang sudah ada, user CRUD, RBAC per permission, master karyawan, baseline migration | Master karyawan bisa dikelola via API; kontrak sinkron; akses per permission |
| **2 — BMIS self-service** | Absen, pengajuan cuti/lembur, kuota cuti, persetujuan supervisor, rekap kehadiran | Alur cuti/lembur end-to-end; data siap payroll |
| **3 — Payroll core** | Setup gaji/BPJS/pajak, periode, run, perhitungan, persetujuan, slip | Payroll satu periode berjalan dan bisa direview |
| **4 — Payroll lanjutan** (opsional) | Pinjaman, tunjangan variabel, batch pembayaran, auto-run, year-end | Sesuai kebutuhan bisnis |

Urutan ini mengikuti ketergantungan data: master → BMIS → payroll.

---

## 10. Definisi selesai

Sebuah endpoint atau modul dianggap selesai jika:

- [ ] Endpoint tercantum di `apps/api/openapi.yaml` dan tipe web sudah digenerate.
- [ ] Handler, service, dan repository mengikuti struktur modul yang disepakati.
- [ ] Input divalidasi di batas sistem; error memakai envelope dan kode yang konsisten.
- [ ] Ada unit test untuk logika non-trivial dan integration test untuk query/workflow.
- [ ] Perubahan skema lewat migration, bukan edit database langsung.
- [ ] Akses dibatasi sesuai role/permission.
- [ ] Tidak ada rahasia di kode/log; SQL berparameter.
- [ ] Dokumentasi dan log perubahan diperbarui.
- [ ] Fitur yang belum siap berada di balik feature flag.

---

## 11. Risiko dan keputusan terbuka

| Risiko / keputusan | Dampak | Usulan |
| ------------------ | ------ | ------ |
| Password MD5 dan login `GET` + Basic Auth | Kredensial lemah; password bisa tercatat di log/history | Ganti ke hash yang layak dan login `POST` sebelum produksi |
| Endpoint baru tidak masuk OpenAPI | Kontrak web/mobile melenceng; tipe tidak sinkron | Lengkapi spec di Fase 1 dan jadikan syarat merge |
| Skema HRIS tidak dikelola migration | Sulit dilacak dan diulang di environment lain | Buat baseline migration atau keputusan resmi schema dikelola di luar aplikasi |
| Tabel `authorize` duplikat (`users` vs `tbl_user`, `roles` vs `role`, `menus` vs `tbl_menu`) | Query dan data bisa terbelah | Tetapkan tabel kanonik dan dokumentasikan |
| Generic CRUD `ref` tanpa validasi domain | Data BPJS/pajak/gaji tidak valid bisa masuk | Validasi khusus untuk tabel kritikal |
| Perhitungan BPJS/PPh 21 | Salah hitung berdampak finansial | Review HR/finance dan test dengan kasus nyata |
| Data sensitif (NIK, NPWP, rekening) | Kebocoran data pribadi | Putuskan metode enkripsi dan pengelolaan kunci |
| Login dan laporan bug tanpa rate limit | Brute force/spam | Tambahkan rate limit sebelum production |
| Payroll masuk iterasi ini atau fase terpisah | Menentukan ukuran rilis backend | **Perlu keputusan:** MVP tanpa payroll, atau payroll core di Fase 3 |
| Self-service karyawan masuk iterasi ini | Menambah endpoint dan aturan approval | **Perlu keputusan:** admin-only dulu, atau self-service di Fase 2 |
| Data legacy perlu dimigrasi | Menambah pekerjaan cleaning dan mapping | **Perlu keputusan:** mulai kosong atau impor data |

---

## 12. Referensi

- `apps/data-model/query-log.sql` — skema target 5 schema.
- `apps/data-model/erd_hris_group_3.html` — ERD target.
- `apps/api/openapi.yaml` — kontrak API.
- `apps/api/docs/api_structur.md` — mapping data model, API, dan implementasi.
- `apps/api/docs/testing_api.md` — dokumentasi endpoint yang sudah ada.
- `docs/decisions/` — ADR struktur modul, versi API, mobile, dan feature flag.
- `docs/data-model/` — ERD database legacy (referensi saja).
