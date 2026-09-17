# ADR-0004: Feature flag disimpan di PostgreSQL dan ditegakkan oleh API

## Status
Diterima

## Tanggal
2026-09-17

## Konteks
- Modul HRIS akan ditambahkan paralel oleh beberapa anggota tim ([ADR-0001](0001-struktur-modul-backend.md)).
  Fitur yang belum siap perlu bisa di-merge ke `development` dan di-deploy tanpa terlihat pengguna,
  supaya tidak ada branch berumur panjang.
- Ada tiga aplikasi yang memakai kontrak yang sama: API Go, web Vue, dan mobile Flutter
  ([ADR-0003](0003-flutter-untuk-aplikasi-mobile.md)). Aplikasi mobile tidak bisa dipaksa update,
  jadi versi lama akan tetap memanggil endpoint yang mungkin sedang dimatikan.
- API bisa berjalan lebih dari satu instance. State di memori proses tidak dibagi antar-instance.
- Belum ada autentikasi, jadi belum ada peran yang boleh mengubah pengaturan dari aplikasi.
- Sudah ada PostgreSQL dengan migration goose yang maju saja, dan Redis yang saat ini hanya
  diperiksa oleh probe readiness.
- Tim ingin flag bisa dinyalakan dan dimatikan tanpa deploy ulang dan tanpa restart API.
- Modul contoh pertama yang digerbangi adalah pelaporan bug (`POST /api/v1/bug-reports`), endpoint
  anonim tanpa rate limit.

## Keputusan
Feature flag berupa saklar on/off per fitur, disimpan di tabel `feature_flags` (`key`, `enabled`,
`description`, `updated_at`), dan berlaku sama untuk semua pengguna dan semua klien.

- **API satu-satunya penegak.** `featureflag/handler.Gate.Require(key)` membungkus route modul;
  flag mati → `404 FEATURE_DISABLED`, flag tidak terbaca → `503 DEPENDENCY_UNAVAILABLE`.
  `router.New` yang memilih flag untuk tiap modul, jadi modul yang digerbangi tidak mengimpor
  modul `featureflag`.
- **Gagal tertutup.** Flag yang dikenal kode tetapi tidak punya baris dianggap mati. Migration yang
  menambah flag selalu menyisipkannya dalam keadaan mati; menyalakannya adalah keputusan terpisah.
- **Daftar flag ada di kode** (`featureflag/domain.Known`) dan di schema `FeatureFlags` di
  `openapi.yaml` sebagai properti eksplisit. Baris yang tidak dikenal kode tidak dikirim ke klien.
- **Dibaca setiap permintaan, tanpa cache**, supaya semua instance sepakat begitu baris berubah.
  Biayanya satu query primary key per permintaan ke route yang digerbangi.
- **Klien hanya menyembunyikan menu** berdasarkan `GET /api/v1/feature-flags`, dan menganggap
  semua flag mati kalau respons gagal atau tidak sesuai kontrak.
- **Diubah lewat SQL** oleh engineer sampai ada layar admin dengan autentikasi dan otorisasi.

## Alternatif yang Dipertimbangkan

### Env var di API (`FEATURE_BUG_REPORT=true`)
- Kelebihan: paling sederhana, tanpa tabel, divalidasi bersama config lain di `internal/config`.
- Kekurangan: mengubah flag butuh restart semua instance; nilai bisa berbeda antar-instance selama
  rollout konfigurasi.
- Ditolak karena: tim ingin menyalakan dan mematikan fitur tanpa restart.

### Redis
- Kelebihan: baca sangat cepat, sudah ada di infrastruktur.
- Kekurangan: tidak ada skema, constraint, atau riwayat migration; isinya bisa hilang saat Redis
  di-flush, dan flag yang hilang diam-diam mengubah perilaku produksi.
- Ditolak karena: flag adalah konfigurasi yang harus bertahan, bukan cache.

### Layanan atau library feature flag (Unleash, GrowthBook, OpenFeature)
- Kelebihan: rollout bertahap per persentase atau per pengguna, UI admin, audit bawaan.
- Kekurangan: dependency dan infrastruktur tambahan, serta satu layanan lagi yang bisa mati.
- Ditolak karena: kebutuhan saat ini hanya on/off global, dan belum ada identitas pengguna untuk
  penargetan.

### Flag terpisah di tiap klien (`VITE_*` di web, `--dart-define` di mobile)
- Kelebihan: tanpa panggilan API tambahan.
- Kekurangan: API tidak ikut menegakkan; mengubah flag butuh build ulang; mobile versi lama tidak
  pernah menerima perubahan.
- Ditolak karena: menyembunyikan menu di klien bukan pengaman, dan tiga sumber flag pasti berbeda
  isinya.

### Cache di memori API dengan TTL
- Kelebihan: menghemat satu query per permintaan.
- Kekurangan: flag yang dimatikan tetap aktif sampai TTL habis, dengan waktu berbeda di tiap instance.
- Ditolak untuk sekarang karena: belum ada pengukuran yang menunjukkan query itu mahal.

## Konsekuensi
Yang menjadi lebih mudah:
- Fitur yang belum siap bisa di-merge dan di-deploy dalam keadaan mati, lalu dinyalakan dengan satu
  `UPDATE` tanpa restart.
- Mematikan fitur bermasalah berlaku seketika di semua instance, termasuk untuk mobile versi lama.

Yang menjadi lebih sulit:
- Setiap permintaan ke route yang digerbangi menambah satu query. Kalau PostgreSQL tidak tersedia,
  fitur yang digerbangi ikut tidak tersedia.
- Menambah flag menyentuh empat tempat: `domain.Known`, schema `FeatureFlags` di `openapi.yaml`,
  satu migration, dan klien yang menampilkan menunya.
- Menghapus flag dari schema `FeatureFlags` merusak kontrak `v1` (field wajib hilang); flag yang
  sudah selesai dibiarkan menyala di schema sampai versi mayor berikutnya, atau kodenya dibiarkan
  melapor `true`.
- Siapa pun yang punya akses tulis ke database bisa mengubah flag, dan perubahannya hanya tercatat
  di `updated_at`, tanpa pelaku.

Penyimpangan yang disengaja untuk modul contoh pelaporan bug:
- `POST /api/v1/bug-reports` **tidak menerima `Idempotency-Key`**. Retry bisa menyimpan laporan
  ganda, dan itu dianggap tidak berbahaya untuk laporan bug.
- Endpointnya anonim dan tanpa rate limit, jadi **flag `bug_report` tidak boleh dinyalakan di
  staging atau production** sebelum autentikasi dan rate limit ada.
- Laporan tidak bisa dibaca lewat API, karena tanpa login siapa pun bisa membaca laporan orang lain.
  Tim membacanya langsung dari tabel `bug_reports`.

## Pemicu Peninjauan Ulang
- Autentikasi selesai: flag perlu diubah dari layar admin dengan otorisasi dan audit siapa yang
  mengubahnya, dan kebijakan `bug_report` di staging/production diputuskan ulang.
- Dibutuhkan rollout bertahap (per peran, per unit kerja, atau per persentase pegawai).
- Pengukuran menunjukkan query flag berarti bagi latensi atau beban PostgreSQL.
- Deskripsi laporan bug terbukti memuat data pribadi: tetapkan masa simpan dan penghapusan otomatis
  `bug_reports`.
