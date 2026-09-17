# ADR-0003: Flutter untuk aplikasi mobile di `apps/mobile`

## Status
Diterima

## Tanggal
2026-09-17

## Konteks
- HRIS akan punya aplikasi mobile untuk layanan mandiri pegawai (absensi, cuti, slip gaji). Sasaran
  platformnya Android dan iOS sekaligus.
- Monorepo saat ini berisi `apps/api` (Go) dan `apps/web` (Vue 3, TypeScript, Pinia, TanStack
  Query, Zod). Workspace pnpm hanya memuat `apps/web`.
- Kontrak antara klien dan API adalah `apps/api/openapi.yaml`. Web membangkitkan tipe TypeScript
  darinya dengan `openapi-typescript` (`pnpm gen:api`) dan memvalidasi respons dengan Zod.
- Semua error API berbentuk `{"error": {"code", "message", "details", "request_id"}}`, dan klien
  bercabang berdasarkan `code` ([README](../../README.md#konvensi)).
- Tim adalah anggota magang yang sudah memakai Vue dan Go. Belum ada yang memakai React di repo ini.
- Mesin pengembang yang tersedia saat ini adalah Windows dengan Flutter 3.44.6 dan Android SDK 36
  sudah terpasang. Belum ada macOS, padahal build dan penandatanganan iOS butuh Xcode.
- Belum ada fitur mobile apa pun. Keputusan ini diambil sebelum kode pertama supaya tidak ada yang
  harus ditulis ulang.

## Keputusan
Aplikasi mobile dibangun dengan **Flutter (Dart)** di `apps/mobile`, sebagai satu codebase untuk
Android dan iOS. Proyek dibuat dengan `--platforms android,ios` dan application ID
`id.co.nusatekno.hris_mobile`. Karena Flutter tidak memakai `package.json`, proyek ini tidak
masuk workspace pnpm. Integrasinya ke monorepo hanya lewat skrip `*:mobile` di `package.json` root,
yang tidak ikut dijalankan oleh `pnpm lint` dan `pnpm test`.

Aplikasi memanggil API langsung, tidak lewat proxy. Aplikasi native tidak terkena CORS, jadi API
tidak perlu diubah. Klien HTTP mobile mengikuti perilaku `apps/web/src/http/client.ts`: validasi
respons di batas sistem, bentuk error yang sama, dan kode error klien yang sama (`CLIENT_TIMEOUT`,
`CLIENT_NETWORK`, `CLIENT_UNEXPECTED_RESPONSE`). Cakupan awalnya satu layar Status sistem yang
membaca `GET /api/readyz`.

## Alternatif yang Dipertimbangkan

### Expo (React Native) dengan TypeScript
- Kelebihan: bisa masuk workspace pnpm, memakai TypeScript yang sama dengan web, dan bisa berbagi
  tipe hasil `openapi-typescript` serta skema Zod. EAS menyediakan build iOS di cloud tanpa Mac.
- Kekurangan: UI ditulis dengan React, sedangkan web memakai Vue. Pola state dan komponen tidak
  bisa dipindahkan dari web, jadi yang benar-benar bisa dibagi hanya tipe dan validasi.
- Ditolak karena: manfaat terbesarnya, berbagi kode TypeScript, hanya mencakup lapisan tipe dan
  validasi. Tim tetap harus belajar framework UI baru, sama seperti dengan Flutter. Selain itu,
  build iOS tanpa Mac lewat EAS berarti kode sumber dan kredensial penandatanganan diunggah ke
  layanan pihak ketiga, dan hal itu butuh keputusan tersendiri.

### Capacitor dengan Vue 3
- Kelebihan: bahasa, framework, dan pola sama dengan `apps/web` (Vue, Pinia, TanStack Query, Zod),
  jadi komponen dan klien HTTP bisa dipakai ulang.
- Kekurangan: UI berjalan di dalam WebView, jadi gestur, animasi, dan komponen tidak native. Akses
  fitur perangkat (kamera, lokasi untuk absensi) lewat plugin yang kualitasnya bergantung pada
  pihak ketiga.
- Ditolak karena: absensi dan pemakaian harian oleh pegawai menuntut pengalaman yang terasa native
  di kedua platform. Memakai ulang komponen web juga menyeret asumsi tata letak desktop ke layar
  ponsel.

### Kotlin (Android) dan Swift (iOS) native
- Kelebihan: akses penuh ke API platform, performa dan tampilan paling native.
- Kekurangan: dua codebase, dua bahasa, dan dua set test untuk setiap fitur. Pengembangan iOS
  butuh Mac sejak baris pertama.
- Ditolak karena: tim magang tidak punya kapasitas memelihara dua implementasi dari setiap fitur,
  dan belum ada Mac untuk mulai sisi iOS.

## Konsekuensi
Yang menjadi lebih mudah:
- Satu codebase dan satu suite test untuk Android dan iOS.
- UI dirender Flutter sendiri, jadi tampilan konsisten di kedua platform tanpa bergantung pada
  WebView.
- Android bisa dibangun dan diuji penuh di mesin Windows yang sudah ada.

Yang menjadi lebih sulit:
- Dart terpisah dari TypeScript. Tipe hasil `openapi-typescript` dan skema Zod di web tidak bisa
  dipakai, jadi DTO dan validasi respons ditulis ulang di Dart.
- **Utang yang disadari:** untuk layar status awal, DTO Dart ditulis manual. Alat pembangkit
  klien Dart dari OpenAPI (`openapi-generator`) butuh Java. Selama belum ada keputusan tooling,
  setiap perubahan `openapi.yaml` harus diperbarui manual di mobile, dan penyimpangan kontrak tidak
  tertangkap oleh compiler.
- Build dan penandatanganan iOS butuh macOS. Sampai ada Mac, iOS tidak diverifikasi.
- Engineer web dan Go tidak wajib memasang Flutter, sehingga `pnpm test` hijau tidak menjamin
  mobile ikut hijau.

Yang harus dikerjakan:
- Scaffold `apps/mobile` dengan layar Status sistem sebagai jalur ujung ke ujung pertama.
- Sebelum endpoint bisnis pertama dipakai mobile: putuskan cara membangkitkan klien Dart dari
  `openapi.yaml`, atau cara lain memeriksa kesesuaian kontrak.
- Tinjau ulang [ADR-0002](0002-versi-api-di-path.md). Aplikasi mobile yang sudah terpasang tidak
  ikut ter-update saat API di-deploy, jadi masa dukungan `v1` perlu dijanjikan secara eksplisit
  sebelum rilis pertama ke store.

## Pemicu Peninjauan Ulang
- Tim memutuskan untuk berbagi kode UI atau logika dengan web, bukan hanya kontrak API.
- Fitur yang dibutuhkan pegawai ternyata tidak didukung plugin Flutter yang terpelihara, sehingga
  sebagian besar kode harus ditulis sebagai platform channel native.
- Alat pembangkit klien Dart terbukti tidak bisa dipakai tim, dan menjaga DTO manual jadi sumber
  bug kontrak yang berulang.
