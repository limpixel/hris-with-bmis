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
- **Satu flag = satu keputusan on/off**, dengan nama yang mengikuti cakupannya:
  - seluruh modul: `<modul>` (`bug_report`);
  - satu fungsi atau tombol di dalam modul: `<modul>_<fitur>` (`leave_bulk_approve`);
  - kemampuan yang dipakai beberapa modul dan harus mati bersamaan: `<kemampuan>` (`pdf_export`).
- **Fitur bernama sama di beberapa modul mendapat flag sendiri-sendiri** dengan awalan modul
  (`leave_export_pdf`, `payroll_export_pdf`). Satu flag tanpa awalan hanya dipakai kalau
  kemampuannya memang harus dimatikan serentak di semua modul.
- **Gerbang untuk satu fitur** dipasang di route fitur itu saja. Kalau fitur hanya mengubah perilaku
  endpoint yang sudah ada, `router.New` mengoper fungsi pembaca flag ke service modulnya. Saat flag
  mati atau tidak terbaca, service memakai perilaku lama, bukan menggagalkan endpoint.
- **Flag bertumpuk berlaku sebagai "dan"**: route dibungkus kedua gerbang, dan klien memeriksa kedua
  flag. Tidak ada pewarisan otomatis antar-flag.
- **Tabel "Daftar flag" di README adalah daftar resmi**, berisi cakupan, modul, dan apa yang
  digerbangi tiap flag. Flag baru tidak di-merge tanpa baris di tabel itu.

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

### Kolom `module` terpisah di tabel, atau key bertitik (`leave.export_pdf`)
- Kelebihan: modul dan fitur terbaca tanpa menebak dari garis bawah.
- Kekurangan: klien menerima flag sebagai properti JSON; properti bertitik merepotkan di TypeScript
  dan Dart, dan dengan kolom terpisah key tidak lagi unik tanpa pasangan modulnya.
- Ditolak karena: tabel "Daftar flag" di README sudah menjawab modul mana yang digerbangi, tanpa
  mengubah kontrak atau skema.

### Hierarki flag (flag fitur otomatis mati kalau flag modulnya mati)
- Kelebihan: satu saklar modul mematikan semua fitur di dalamnya.
- Kekurangan: keadaan sebuah fitur bergantung pada flag lain yang tidak terlihat di route; mencari
  alasan tombol tidak muncul berarti menelusuri rantai induk.
- Ditolak karena: menumpuk gerbang secara eksplisit di `router.New` memberi hasil yang sama untuk
  kasus yang membutuhkannya, dan terbaca langsung di satu tempat.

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
- Menambah flag menyentuh lima tempat: `domain.Known`, schema `FeatureFlags` di `openapi.yaml`,
  satu migration, klien yang menampilkan menunya, dan tabel "Daftar flag" di README.
- Menghapus flag dari schema `FeatureFlags` merusak kontrak `v1` (field wajib hilang); flag yang
  sudah selesai dibiarkan menyala di schema sampai versi mayor berikutnya, atau kodenya dibiarkan
  melapor `true`.
- Garis bawah dipakai sebagai pemisah kata sekaligus pemisah modul, jadi `bug_report` bisa dibaca
  sebagai modul `bug` dengan fitur `report`. Nama flag tidak bisa dipahami tanpa tabel di README, dan
  tabel itu hanya benar selama review menjaganya.
- Flag untuk satu fitur menambah dua jalur (menyala dan mati) yang masing-masing harus punya test.
  Flag tidak dipasang di setiap tombol, hanya pada fitur yang perlu di-deploy mati atau perlu bisa
  dimatikan cepat.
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
- Tabel "Daftar flag" di README sering tidak sinkron dengan `domain.Known`, atau nama flag mulai
  tertukar dalam review: pertimbangkan pemeriksaan otomatis atau pemisah modul yang eksplisit.
- Autentikasi selesai: flag perlu diubah dari layar admin dengan otorisasi dan audit siapa yang
  mengubahnya, dan kebijakan `bug_report` di staging/production diputuskan ulang.
- Dibutuhkan rollout bertahap (per peran, per unit kerja, atau per persentase pegawai).
- Pengukuran menunjukkan query flag berarti bagi latensi atau beban PostgreSQL.
- Deskripsi laporan bug terbukti memuat data pribadi: tetapkan masa simpan dan penghapusan otomatis
  `bug_reports`.
