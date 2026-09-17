# HRIS

Monorepo Human Resource Information System: frontend Vue 3, aplikasi mobile Flutter, backend Go,
PostgreSQL, dan Redis.

```
.
├── apps/
│   ├── api/          Go 1.25 — net/http, pgx, go-redis, slog
│   │   ├── openapi.yaml    kontrak API — sumber kebenaran web/mobile ↔ api
│   │   ├── openapi.go      menyematkan openapi.yaml ke binary
│   │   ├── cmd/api/        entrypoint API
│   │   ├── cmd/migrate/    menjalankan migration skema
│   │   ├── migrations/     berkas SQL migration (lihat README di dalamnya)
│   │   ├── internal/
│   │   │   ├── config/     env → Config tervalidasi
│   │   │   ├── database/   koneksi PostgreSQL (pgx)
│   │   │   ├── migrate/    menjalankan dan memeriksa migration (goose)
│   │   │   ├── httpapi/    error envelope, middleware, server
│   │   │   ├── health/     /api/healthz, /api/readyz (handler, dto, route)
│   │   │   ├── featureflag/ /api/v1/feature-flags dan gerbang flag untuk modul lain
│   │   │   ├── bugreport/  /api/v1/bug-reports — contoh modul dengan semua lapisan
│   │   │   ├── apidocs/    /api/v1/docs (Scalar) dan /api/v1/openapi.yaml (handler, route)
│   │   │   └── router/     susunan route + middleware
│   │   └── tests/integration/   test dengan PostgreSQL dan Redis sungguhan
│   ├── mobile/       Flutter 3.44 (Dart) untuk Android dan iOS — lihat apps/mobile/README.md
│   │   ├── lib/core/       config (API_ORIGIN) dan klien HTTP
│   │   ├── lib/features/   satu folder per fitur (domain, data, presentation)
│   │   └── test/           unit dan widget test, cermin dari lib/
│   └── web/          Vue 3 + Vite + TypeScript, Pinia, TanStack Query, Zod
│       ├── src/
│       │   ├── http/       fetch client + tipe hasil generate dari OpenAPI
│       │   └── features/   satu folder per fitur (api, components, composables)
│       └── tests/e2e/      Playwright: browser → web → API → PostgreSQL/Redis
└── docker-compose.yml
```

Setiap fitur backend punya folder sendiri di `apps/api/internal/<modul>/` dengan subfolder
`domain`, `dto`, `handler`, `service`, `repository`, dan `route` — hanya yang dipakai. Aturan
dan alasannya ada di [ADR-0001](docs/decisions/0001-struktur-modul-backend.md).

## Prasyarat

- Go 1.25.7+ (versi lebih lama akan mengunduh toolchain 1.25.7 otomatis)
- Node.js 24 (atau 22.18+) dan pnpm 10 (`corepack enable`)
- Docker (untuk PostgreSQL dan Redis)
- golangci-lint v2 (untuk `pnpm lint:api`)
- Flutter 3.44 dan Android SDK (hanya untuk `apps/mobile`; lihat
  [apps/mobile/README.md](apps/mobile/README.md))

## Menjalankan secara lokal

```bash
# 1. Salin berkas env, lalu isi password (lihat di bawah)
cp .env.example .env
cp apps/api/.env.example apps/api/.env

# 2. Pasang dependency, nyalakan PostgreSQL dan Redis, lalu terapkan migration
pnpm install
pnpm infra:up
pnpm db:migrate

# 3. Jalankan API dan web di dua terminal
pnpm dev:api     # http://localhost:8080
pnpm dev:web     # http://localhost:5173 — /api diteruskan ke API
```

Isi berkas env:

- `.env` di root: `REDIS_PASSWORD` dan `POSTGRES_PASSWORD` (buat dengan `openssl rand -hex 24`).
- `apps/api/.env`: `REDIS_PASSWORD` yang sama, dan ganti `CHANGE_ME` di `DATABASE_URL` dengan
  `POSTGRES_PASSWORD`. Karakter khusus di password harus di-percent-encode; password hex aman.

Kalau PostgreSQL lokal (instalasi Windows/Homebrew) sudah memakai port 5432, set `POSTGRES_PORT`
di `.env` root ke port lain (misalnya `55432`) dan pakai port yang sama di `DATABASE_URL`.

Container PostgreSQL hanya membaca `POSTGRES_USER`, `POSTGRES_DB`, dan `POSTGRES_PASSWORD` saat
volume datanya pertama kali dibuat. Setelah itu mengganti nilainya di `.env` tidak berpengaruh;
hapus volumenya (`docker compose down -v` — seluruh data lokal hilang) untuk mulai ulang.

Buka http://localhost:5173. Halaman status menampilkan apakah API, PostgreSQL, dan Redis bisa dihubungi.

Dokumentasi API ([Scalar](https://scalar.com)) ada di http://localhost:5173/api/v1/docs, dibuat dari
`apps/api/openapi.yaml` yang tertanam di binary — restart API setelah mengubah spec. Halaman ini aktif
secara bawaan hanya saat `APP_ENV=development`; atur `API_DOCS_ENABLED=true|false` untuk menimpanya.
Fitur Scalar yang mengirim spec ke scalar.com (AI agent, Generate MCP, font CDN, telemetri) dimatikan.

Seluruh stack di dalam container (web di http://localhost:8000):

```bash
docker compose --profile full up --build
```

## Perintah

| Perintah          | Fungsi                                                     |
| ----------------- | ---------------------------------------------------------- |
| `pnpm dev:api`    | Menjalankan API                                            |
| `pnpm dev:web`    | Menjalankan Vite dev server                                |
| `pnpm dev:mobile` | Menjalankan aplikasi mobile (butuh `apps/mobile/config/dev.json`) |
| `pnpm infra:up`   | Menyalakan PostgreSQL dan Redis (`infra:down` untuk mematikan) |
| `pnpm test`       | Unit test web (Vitest) dan API (`go test`)                 |
| `pnpm test:integration` | Integration test API dengan PostgreSQL dan Redis sungguhan |
| `pnpm test:e2e`   | Build web, lalu E2E test Playwright                        |
| `pnpm lint`       | oxlint + ESLint untuk web, golangci-lint untuk API         |
| `pnpm test:mobile` | Unit dan widget test mobile (`flutter test`)              |
| `pnpm lint:mobile` | `flutter analyze` dan cek format Dart                     |
| `pnpm build:mobile` | Build APK debug ke `apps/mobile/build/app/outputs/flutter-apk/` |
| `pnpm build`      | Build web ke `apps/web/dist`, API ke `apps/api/bin/api`    |
| `pnpm db:migrate` | Menerapkan migration yang belum jalan (butuh `apps/api/.env`) |
| `pnpm db:status`  | Daftar migration dan statusnya                             |
| `pnpm db:new <nama>` | Membuat berkas migration kosong, nama dalam snake_case  |
| `pnpm gen:api`    | Generate ulang tipe TypeScript dari `apps/api/openapi.yaml` |

## Testing

| Jenis | Lokasi | Butuh |
| ----- | ------ | ----- |
| Unit (Go) | `internal/<package>/tests/` | — |
| Unit & komponen (web) | `src/features/<fitur>/<folder>/tests/` | — |
| Unit & widget (mobile) | `apps/mobile/test/`, cermin dari `lib/` | Flutter SDK |
| Integration (Go) | `apps/api/tests/integration/` | PostgreSQL dan Redis (`pnpm infra:up`) |
| E2E | `apps/web/tests/e2e/` | PostgreSQL dan Redis (`pnpm infra:up`), Go, Chromium |

`pnpm test` dan `pnpm lint` tidak menjalankan Flutter, supaya pekerjaan web dan API tidak wajib
memasang Flutter SDK. Jalankan `pnpm test:mobile` dan `pnpm lint:mobile` untuk perubahan di
`apps/mobile`.

Integration dan E2E membaca `REDIS_PASSWORD`, `POSTGRES_PASSWORD`, `POSTGRES_PORT`, `POSTGRES_USER`,
dan `POSTGRES_DB` dari `.env` di root, sama dengan yang dipakai docker compose.

Test migration membuat database sementara (`hris_test_*`) dan menghapusnya setelah selesai, jadi
database development tidak tersentuh.

Sebelum E2E pertama kali, pasang browser-nya:

```bash
pnpm --filter web exec playwright install chromium
```

E2E menjalankan empat stack sekaligus di port terpisah (4173–4176 untuk web, 18080–18083 untuk API),
masing-masing dalam kondisi berbeda: semua sehat, Redis mati, PostgreSQL mati, dan API mati. Jalur
gagal diuji sungguhan, bukan di-mock.

Unit test Go ada di package terpisah (`tests/`), jadi hanya bisa menguji yang diekspor. Untuk
coverage package yang diuji, pakai `-coverpkg`:

```bash
go -C apps/api test -coverpkg=./internal/... ./...
```

## Konvensi

- **Kontrak dulu.** Endpoint baru ditulis di `apps/api/openapi.yaml`, lalu `pnpm gen:api`. Spec, handler Go, dan klien web berubah di merge request yang sama.
- **Versi di path.** Endpoint bisnis didaftarkan di `/api/v1/...` dan ditulis sebagai `/v1/...` di spec;
  perubahan yang merusak kompatibilitas masuk ke versi berikutnya. Probe `/api/healthz` dan
  `/api/readyz` tetap tanpa versi. Alasannya ada di [ADR-0002](docs/decisions/0002-versi-api-di-path.md).
- **Bentuk error seragam.** Semua error API berbentuk `{"error": {"code", "message", "details", "request_id"}}`. Klien boleh bercabang berdasarkan `code`, tidak berdasarkan `message`.
- **Request ID.** Setiap respons membawa header `X-Request-ID` yang sama dengan field `request_id` di log server.
- **Frontend per fitur.** Kode baru masuk ke `src/features/<fitur>/`. Data dari server lewat TanStack Query; Pinia hanya untuk state yang dipakai lintas halaman.
- **Skema lewat migration.** Tabel dan kolom hanya berubah lewat berkas di `apps/api/migrations/`,
  maju saja, dan tidak diedit setelah di-merge. Aturan lengkapnya ada di
  [apps/api/migrations/README.md](apps/api/migrations/README.md).
- **Database.** SQL eksplisit lewat `pgx`, selalu berparameter, tanpa ORM. Setiap koneksi
  mendapat `statement_timeout` 30 detik dan `idle_in_transaction_session_timeout` 60 detik,
  kecuali `DATABASE_URL` menentukan sendiri. `DATABASE_URL` berisi password, jadi jangan pernah di-log.
- **Validasi di batas sistem.** Env var (Go: `internal/config`, web: `src/env.ts`, mobile:
  `lib/core/config/app_config.dart`) dan respons API (web: Zod, mobile: decoder Dart) divalidasi
  sebelum dipakai.
- **Mobile mengikuti kontrak yang sama.** Klien Dart ditulis manual, bukan hasil generate
  ([ADR-0003](docs/decisions/0003-flutter-untuk-aplikasi-mobile.md)). Perubahan
  `apps/api/openapi.yaml` pada endpoint yang dipakai mobile harus memperbarui decoder dan test di
  `apps/mobile` dalam merge request yang sama.
- **Feature flag.** Fitur yang belum siap digerbangi flag di tabel `feature_flags`. API yang
  menegakkannya; web dan mobile hanya menyembunyikan menu. Alasannya ada di
  [ADR-0004](docs/decisions/0004-feature-flag-di-database.md), cara pakainya di bagian
  [Feature flag](#feature-flag).
- **Rahasia.** `.env` tidak pernah di-commit. Variabel `VITE_*` masuk ke bundle browser, jadi jangan isi dengan rahasia.

## Feature flag

Menyalakan atau mematikan flag berlaku seketika di semua instance API, tanpa restart. Web dan mobile
menampilkan menunya setelah halaman dimuat ulang atau layar ditarik ke bawah.

```bash
docker compose exec postgres psql -U hris -d hris -c "UPDATE feature_flags SET enabled = true, updated_at = now() WHERE key = 'bug_report';"
```

### Nama dan cakupan

Satu flag = satu keputusan on/off. Nama flag mengikuti cakupannya:

| Cakupan | Nama | Contoh |
| ------- | ---- | ------ |
| Seluruh modul | `<modul>` | `bug_report`, `leave` |
| Satu fitur (fungsi atau tombol) di dalam modul | `<modul>_<fitur>` | `leave_bulk_approve` |
| Kemampuan yang dipakai beberapa modul dan harus mati bersamaan | `<kemampuan>` | `pdf_export` |

- **Fitur bernama sama di dua modul** diberi dua flag dengan awalan modul
  (`leave_export_pdf`, `payroll_export_pdf`), supaya satu bisa dimatikan tanpa mengganggu yang lain.
  Satu flag tanpa awalan hanya dipakai kalau keduanya memang harus menyala dan mati bersamaan.
- **Flag bertumpuk** (kemampuan lintas modul dan saklar per modul) berlaku sebagai "dan": bungkus
  route dengan kedua gerbang, dan di klien periksa kedua flag. Pakai hanya kalau perlu, karena setiap
  lapis menggandakan kombinasi keadaan yang harus diuji.
- Garis bawah dipakai sebagai pemisah kata sekaligus pemisah modul, jadi nama flag tidak bisa dibaca
  tanpa tabel di bawah. **Setiap flag baru wajib didaftarkan di tabel ini**, dan reviewer
  memeriksanya.

### Daftar flag

| Flag | Cakupan | Modul | Yang digerbangi | Catatan |
| ---- | ------- | ----- | --------------- | ------- |
| `bug_report` | Seluruh modul | `bugreport` | Form "Laporkan bug" di web (`/bug-report`) dan mobile (tombol di layar Status sistem), `POST /api/v1/bug-reports` | Endpoint anonim tanpa rate limit dan tanpa `Idempotency-Key`. **Jangan nyalakan di staging atau production** sebelum autentikasi ada. Laporan dibaca dari tabel `bug_reports`. |

### Menambah flag

1. Pilih nama sesuai tabel "Nama dan cakupan", lalu daftarkan di tabel "Daftar flag".
2. `pnpm db:new seed_<nama>_flag`, isi dengan `INSERT INTO feature_flags (key, description) VALUES (...)`.
   Flag selalu masuk dalam keadaan mati.
3. Tambahkan konstanta ke `apps/api/internal/featureflag/domain` dan ke `Known()`.
4. Tambahkan properti boolean ke schema `FeatureFlags` di `apps/api/openapi.yaml`, lalu `pnpm gen:api`.
5. Pasang gerbangnya di `router.New`:
   - Seluruh modul, atau fitur yang punya endpoint sendiri: bungkus route-nya dengan
     `gate.Require(featureflagdomain.<Nama>)`. Untuk satu fitur, bungkus hanya route fitur itu.
   - Fitur yang mengubah perilaku endpoint yang sudah ada: oper
     `func(ctx context.Context) (bool, error) { return flags.Enabled(ctx, featureflagdomain.<Nama>) }`
     ke service modulnya, dan pakai perilaku lama kalau flag mati atau tidak terbaca. Respons tidak
     boleh berubah secara merusak; data tambahan masuk sebagai field opsional di `openapi.yaml`.
6. Web: tambahkan ke `featureFlagsSchema` di `src/features/feature-flags/api/fetchFeatureFlags.ts`, lalu
   `useFeatureFlag('<nama>')` untuk menyembunyikan menu atau tombolnya. Mobile: tambahkan field ke
   `FeatureFlags` dan decoder-nya.
