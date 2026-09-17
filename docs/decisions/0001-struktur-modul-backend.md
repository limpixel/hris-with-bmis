# ADR-0001: Struktur modul backend per fitur dengan subfolder per lapisan

## Status
Diterima

## Tanggal
2026-09-17

## Konteks
Backend (`apps/api`, Go) baru berisi fondasi: config, database, httpapi, router,
dan satu modul `health`. Modul HRIS (karyawan, cuti, absensi, dan seterusnya)
akan segera ditambahkan oleh beberapa anggota tim magang secara paralel.
Tanpa pola yang disepakati, tiap modul berisiko punya susunan berbeda dan
aturan bisnis bocor ke handler.

Kendala yang berlaku:
- Dependensi menunjuk satu arah: masuk (handler) → aturan bisnis (service) →
  infrastruktur (repository).
- Response API mengikuti `apps/api/openapi.yaml`, bukan bentuk tabel.
- Di Go, satu folder adalah satu package.

## Keputusan
Setiap fitur punya folder sendiri di `apps/api/internal/<modul>/`, dengan
subfolder per lapisan:

```
internal/<modul>/
├── domain/       entity, sentinel error, aturan bisnis murni — tidak mengimpor lapisan lain
├── dto/          bentuk request/response JSON sesuai openapi.yaml
├── repository/   query pgx; menerima dan mengembalikan tipe domain
├── service/      aturan bisnis dan batas transaksi; tidak tahu *http.Request
├── handler/      decode → validasi → panggil service → encode; memetakan dto ↔ domain
└── route/        Register(mux, handler) — daftar endpoint modul
```

Aturan pemakaian:
- **Hanya folder yang dipakai yang dibuat.** Modul tanpa aturan bisnis boleh
  tanpa `service/` (handler memanggil repository langsung); modul tanpa
  penyimpanan tidak punya `repository/`. Tidak ada `.gitkeep`.
- Arah impor: `route → handler → service → repository → domain`, dan
  `handler → dto`. Tidak boleh terbalik.
- Service memakai struct repository secara langsung. Interface baru dibuat di
  sisi pemakai kalau memang muncul implementasi kedua.
- `router.New` memanggil `route.Register` milik tiap modul. Impor yang namanya
  bentrok diberi alias `<modul><lapisan>`, misalnya `healthroute`.
- Test unit tetap di subfolder `tests/` di dalam package yang diuji, misalnya
  `internal/health/handler/tests/`.

Modul `health` dipindahkan ke pola ini (`handler/`, `dto/`, `route/`) sebagai
contoh acuan.

## Alternatif yang Dipertimbangkan

### Satu package per modul, lapisan dipisah per berkas
`internal/employee/{handler.go, service.go, repository.go, ...}` dalam satu package.
- Kelebihan: nama tidak perlu diekspor, jadi internal modul tertutup dari modul
  lain oleh bahasanya; tidak ada alias impor.
- Kekurangan: batas lapisan hanya konvensi nama berkas — handler bisa memanggil
  query secara langsung tanpa terlihat di daftar impor.
- Ditolak: tim ingin lapisan terlihat jelas sebagai folder, dan pelanggaran
  arah dependensi terlihat di daftar impor saat review.

### Package per lapisan di tingkat atas
`internal/handler/`, `internal/service/`, `internal/repository/` berisi semua modul.
- Kelebihan: familiar dari framework MVC.
- Kekurangan: satu perubahan fitur menyebar ke banyak folder; batas modul hilang.
- Ditolak: bertentangan dengan pengelompokan berdasarkan fitur.

## Konsekuensi
- Semua yang dipakai lintas lapisan harus diekspor, sehingga modul lain secara
  teknis bisa mengimpor `repository/` milik modul tetangga. Penjaganya adalah
  review: lintas modul hanya lewat `service/` modul tersebut.
- Nama package `handler`, `service`, dan lainnya berulang di tiap modul, sehingga
  alias impor diperlukan di `router.go` dan saat memanggil modul lain.
- Modul baru bisa disalin dari pola yang sama, dan letak kode untuk satu
  perubahan fitur mudah ditebak.
