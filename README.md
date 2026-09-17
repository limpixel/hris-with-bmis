# HRIS

Monorepo Human Resource Information System: frontend Vue 3, backend Go, dan Redis.

```
.
├── apps/
│   ├── api/          Go 1.25 — net/http, go-redis, slog
│   │   ├── openapi.yaml    kontrak API — sumber kebenaran web ↔ api
│   │   ├── cmd/api/        entrypoint
│   │   ├── internal/
│   │   │   ├── config/     env → Config tervalidasi
│   │   │   ├── httpapi/    error envelope, middleware, server
│   │   │   ├── health/     /api/healthz, /api/readyz
│   │   │   └── router/     susunan route + middleware
│   │   └── tests/integration/   test dengan Redis sungguhan
│   └── web/          Vue 3 + Vite + TypeScript, Pinia, TanStack Query, Zod
│       ├── src/
│       │   ├── http/       fetch client + tipe hasil generate dari OpenAPI
│       │   └── features/   satu folder per fitur (api, components, composables)
│       └── tests/e2e/      Playwright: browser → web → API → Redis
└── docker-compose.yml
```

## Prasyarat

- Go 1.25+
- Node.js 24 (atau 22.18+) dan pnpm 10 (`corepack enable`)
- Docker (untuk Redis)
- golangci-lint v2 (untuk `pnpm lint:api`)

## Menjalankan secara lokal

```bash
# 1. Salin berkas env, lalu isi REDIS_PASSWORD yang sama di kedua berkas
cp .env.example .env
cp apps/api/.env.example apps/api/.env

# 2. Pasang dependency dan nyalakan Redis
pnpm install
pnpm infra:up

# 3. Jalankan API dan web di dua terminal
pnpm dev:api     # http://localhost:8080
pnpm dev:web     # http://localhost:5173 — /api diteruskan ke API
```

Buka http://localhost:5173. Halaman status menampilkan apakah API dan Redis bisa dihubungi.

Seluruh stack di dalam container (web di http://localhost:8000):

```bash
docker compose --profile full up --build
```

## Perintah

| Perintah          | Fungsi                                                     |
| ----------------- | ---------------------------------------------------------- |
| `pnpm dev:api`    | Menjalankan API                                            |
| `pnpm dev:web`    | Menjalankan Vite dev server                                |
| `pnpm infra:up`   | Menyalakan Redis (`infra:down` untuk mematikan)            |
| `pnpm test`       | Unit test web (Vitest) dan API (`go test`)                 |
| `pnpm test:integration` | Integration test API dengan Redis sungguhan          |
| `pnpm test:e2e`   | Build web, lalu E2E test Playwright                        |
| `pnpm lint`       | oxlint + ESLint untuk web, golangci-lint untuk API         |
| `pnpm build`      | Build web ke `apps/web/dist`, API ke `apps/api/bin/api`    |
| `pnpm gen:api`    | Generate ulang tipe TypeScript dari `apps/api/openapi.yaml` |

## Testing

| Jenis | Lokasi | Butuh |
| ----- | ------ | ----- |
| Unit (Go) | `internal/<package>/tests/` | — |
| Unit & komponen (web) | `src/features/<fitur>/<folder>/tests/` | — |
| Integration (Go) | `apps/api/tests/integration/` | Redis (`pnpm infra:up`) |
| E2E | `apps/web/tests/e2e/` | Redis (`pnpm infra:up`), Go, Chromium |

Integration dan E2E membaca `REDIS_PASSWORD` dari `.env` di root, sama dengan yang dipakai docker compose.
Sebelum E2E pertama kali, pasang browser-nya:

```bash
pnpm --filter web exec playwright install chromium
```

E2E menjalankan tiga stack sekaligus di port terpisah (4173–4175 untuk web, 18080–18081 untuk API),
masing-masing dalam kondisi berbeda: semua sehat, Redis mati, dan API mati. Jalur gagal diuji
sungguhan, bukan di-mock.

Unit test Go ada di package terpisah (`tests/`), jadi hanya bisa menguji yang diekspor. Untuk
coverage package yang diuji, pakai `-coverpkg`:

```bash
go -C apps/api test -coverpkg=./internal/... ./...
```

## Konvensi

- **Kontrak dulu.** Endpoint baru ditulis di `apps/api/openapi.yaml`, lalu `pnpm gen:api`. Spec, handler Go, dan klien web berubah di merge request yang sama.
- **Bentuk error seragam.** Semua error API berbentuk `{"error": {"code", "message", "details", "request_id"}}`. Klien boleh bercabang berdasarkan `code`, tidak berdasarkan `message`.
- **Request ID.** Setiap respons membawa header `X-Request-ID` yang sama dengan field `request_id` di log server.
- **Frontend per fitur.** Kode baru masuk ke `src/features/<fitur>/`. Data dari server lewat TanStack Query; Pinia hanya untuk state yang dipakai lintas halaman.
- **Validasi di batas sistem.** Env var (Go: `internal/config`, web: `src/env.ts`) dan respons API (Zod) divalidasi sebelum dipakai.
- **Rahasia.** `.env` tidak pernah di-commit. Variabel `VITE_*` masuk ke bundle browser, jadi jangan isi dengan rahasia.
