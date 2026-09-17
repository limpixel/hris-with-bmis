# Todo: Kerangka Aplikasi Mobile HRIS

Spec: [SPEC.md](../docs/specs/SPEC.md) · Rencana: [plan.md](plan.md) · Branch: `feat/mobile-scaffold` dari
`origin/development`

Setiap tugas juga harus lolos Definition of Done bagian Kebenaran dan Mutu. Perintah `flutter` dan
`dart` dijalankan dari `apps/mobile/`.

---

## Fase 1: Fondasi

### T1: ADR-0003, Flutter untuk aplikasi mobile

**Deskripsi:** Mencatat keputusan memakai Flutter untuk `apps/mobile` dengan format yang sama
seperti ADR-0001 dan ADR-0002. Isinya konteks (tim Vue + Go, sasaran Android + iOS, kontrak
OpenAPI), keputusan, alternatif yang ditolak beserta alasannya (Expo/React Native, Capacitor + Vue,
Kotlin/Swift native), dan konsekuensinya (Dart terpisah dari TypeScript, klien API tidak berbagi
kode dengan web, build iOS butuh macOS).

**Acceptance criteria:**
- [x] `docs/decisions/0003-flutter-untuk-aplikasi-mobile.md` memakai bagian yang sama dengan ADR-0002
- [x] Setiap alternatif yang ditolak punya alasan yang bisa ditunjuk, bukan sekadar preferensi
- [x] Konsekuensi menyebut Pertanyaan Terbuka 2 di spec (codegen Dart) sebagai utang yang disadari

**Verifikasi:**
- [ ] Pemeriksaan manual: dibaca bersama Anda, status diubah ke Diterima setelah disetujui

**Ketergantungan:** Tidak ada

**Berkas:** `docs/decisions/0003-flutter-untuk-aplikasi-mobile.md`

**Cakupan:** S (1 berkas)

---

### T2: Scaffold `apps/mobile` yang bisa di-build jadi APK debug

**Deskripsi:** Menjalankan `flutter create --empty --org id.co.nusatekno --project-name hris_mobile
--platforms android,ios apps/mobile`, lalu menambahkan `http`, mengatur formatter ke lebar 100,
dan mengganti `main.dart` hasil template dengan `main.dart` + `app.dart` yang menampilkan
`MaterialApp` berjudul "HRIS". Tugas ini sekaligus membuktikan build Android berhasil di path repo
yang mengandung spasi.

**Acceptance criteria:**
- [x] `apps/mobile/` hanya punya folder platform `android/` dan `ios/`
- [x] `pubspec.yaml` hanya memuat `http` sebagai dependency runtime di luar SDK Flutter
- [x] `flutter build apk --debug` menghasilkan `build/app/outputs/flutter-apk/app-debug.apk`

**Verifikasi:**
- [x] `flutter analyze` → 0 issue
- [x] `dart format --output=none --set-exit-if-changed lib test` → exit 0
- [x] `flutter test` → smoke test `app_test.dart` lolos
- [x] `flutter build apk --debug` berhasil
- [x] `git status --short` tidak memuat `.dart_tool/`, `build/`, `local.properties`, `gradlew*`

**Ketergantungan:** Tidak ada

**Berkas:**
- `apps/mobile/pubspec.yaml`, `apps/mobile/analysis_options.yaml`
- `apps/mobile/lib/main.dart`, `apps/mobile/lib/app.dart`
- `apps/mobile/test/app_test.dart`
- (hasil generate: `android/`, `ios/`, `.gitignore`, `.metadata`, `pubspec.lock`)

**Cakupan:** M (5 berkas ditulis tangan)

---

### T3: `API_ORIGIN` divalidasi saat start, dengan layar error config

**Deskripsi:** `AppConfig.fromEnvironment` membaca `API_ORIGIN` dari `String.fromEnvironment` dan
memvalidasinya. `main.dart` menampilkan `ConfigErrorApp` yang menyebut `API_ORIGIN` kalau config
tidak valid, dan `App` kalau valid. `config/dev.example.json` di-commit, `config/dev.json`
di-ignore.

**Acceptance criteria:**
- [x] Ditolak: kosong, bukan URL absolut, skema selain http/https, ada path/query/trailing slash,
      `http` saat `isRelease: true`
- [x] Diterima: `http://10.0.2.2:8080` saat debug, `https://hris.example` saat release
- [x] `flutter run` tanpa `--dart-define-from-file` menampilkan layar error config, bukan crash

**Verifikasi:**
- [x] `flutter test test/core/config/` lolos
- [x] `flutter analyze` → 0 issue
- [x] Pemeriksaan manual: `flutter run` di emulator tanpa config → layar error `API_ORIGIN`
      — emulator `hris_pixel_api36` (Android 16): "Konfigurasi aplikasi tidak valid" /
      "API_ORIGIN is not set", tanpa crash.

**Ketergantungan:** T2

**Berkas:**
- `apps/mobile/lib/core/config/app_config.dart`
- `apps/mobile/test/core/config/app_config_test.dart`
- `apps/mobile/lib/main.dart`, `apps/mobile/lib/app.dart`
- `apps/mobile/config/dev.example.json`, `apps/mobile/.gitignore`

**Cakupan:** M (4 berkas kode + 2 baris config)

---

### Titik Pemeriksaan A: Fondasi

- [x] `flutter analyze`, cek format, dan `flutter test` lolos
- [x] APK debug ter-build
- [x] Layar error config tampil di emulator
- [x] Diganti satu persetujuan di awal `/build auto`

---

## Fase 2: Jalur siap, ujung ke ujung

### T4: Klien HTTP jalur sukses dan pelanggaran kontrak

**Deskripsi:** `ApiClient.getJson<T>(path, decode)` memanggil `<origin>/api<path>` dengan
`Accept: application/json`, membaca `X-Request-ID`, dan mengembalikan `ApiSuccess<T>` untuk `2xx`
yang lolos `decode`. Kalau `2xx` tidak lolos `decode`, klien melempar `ApiContractError` berisi
path dan request ID. `ApiResult` berupa sealed class (`ApiSuccess`/`ApiFailure`), dan `ApiError`
berbentuk sama dengan web. Untuk sementara, respons non-`2xx` dikembalikan sebagai `ApiFailure`
dengan `CLIENT_UNEXPECTED_RESPONSE`, lalu disempurnakan di T6.

**Acceptance criteria:**
- [x] Kasus wajib 1 (200 valid → `ApiSuccess`) punya test
- [x] Kasus wajib 2 (200 tidak cocok → `ApiContractError` dengan path dan request ID) punya test
- [x] Kasus wajib 7 (URL `<origin>/api/readyz` dan header `Accept`) punya test

**Verifikasi:**
- [x] `flutter test test/core/http/` lolos memakai `MockClient` dari `package:http/testing.dart`
- [x] `flutter analyze` → 0 issue

**Ketergantungan:** T3 (origin berasal dari `AppConfig`)

**Berkas:**
- `apps/mobile/lib/core/http/api_result.dart`
- `apps/mobile/lib/core/http/api_client.dart`
- `apps/mobile/test/core/http/api_client_test.dart`

**Cakupan:** S (3 berkas)

---

### T5: Layar status menampilkan "Semua layanan berjalan" dari API lokal di emulator

**Deskripsi:** Membuat `Readiness` (sealed, baru varian `Ready`), `ReadinessDto.fromJson` yang
memvalidasi `status == "ok"` dan setiap nilai `checks == "ok"`, `fetchReadiness`, dan
`SystemStatusScreen` yang menerima fetcher lewat konstruktor dan menampilkan "Memeriksa layanan…"
lalu "Semua layanan berjalan" dengan dependency urut abjad. `app.dart` merangkai `ApiClient` dan
layar ini. HTTP tanpa TLS diizinkan hanya di build debug Android.

**Acceptance criteria:**
- [x] Widget test: fetcher yang belum selesai → "Memeriksa layanan…"; `Ready(['postgres','redis'])`
      → "Semua layanan berjalan" + `postgres: ok`, `redis: ok`
- [x] `usesCleartextTraffic` hanya ada di `android/app/src/debug/AndroidManifest.xml`, tidak di
      manifest `main`
- [x] Emulator dengan `config/dev.json` → layar menampilkan `postgres` dan `redis` dari API lokal

**Verifikasi:**
- [x] `flutter test` lolos
- [x] `flutter analyze` → 0 issue
- [x] Pemeriksaan manual: `pnpm infra:up`, `pnpm dev:api`, lalu `flutter run
      --dart-define-from-file=config/dev.json` → "Semua layanan berjalan"

**Ketergantungan:** T4

**Berkas:**
- `apps/mobile/lib/features/system_status/domain/readiness.dart`
- `apps/mobile/lib/features/system_status/data/fetch_readiness.dart`
- `apps/mobile/lib/features/system_status/presentation/system_status_screen.dart`
- `apps/mobile/test/features/system_status/presentation/system_status_screen_test.dart`
- `apps/mobile/lib/app.dart`
- `apps/mobile/android/app/src/debug/AndroidManifest.xml`

**Cakupan:** M (6 berkas, satu di antaranya hanya satu atribut)

**Catatan pelaksanaan:**
- Varian `Unreachable` beserta pemetaan dan tampilannya ikut dibangun di sini supaya `fetchReadiness`
  tidak punya cabang tanpa hasil. `fetch_readiness_test.dart` juga dibuat di sini.
- Manifest `main` hasil template tidak punya izin `INTERNET`, jadi build release tidak akan bisa
  memanggil API. Izin itu ditambahkan ke `android/app/src/main/AndroidManifest.xml`.
- `App` menerima `http.Client` dari `main.dart`, supaya widget test memakai `MockClient`.
- Manifest debug hasil merge sudah diperiksa: memuat `INTERNET` dan `usesCleartextTraffic="true"`.
- **Tertunda:** pemeriksaan di emulator, karena belum ada emulator Android.

---

### Titik Pemeriksaan B: Irisan ujung ke ujung

- [x] Emulator menjangkau API lokal dan layar menampilkan status siap
- [x] Semua test lolos, analyze bersih
- [x] Diganti satu persetujuan di awal `/build auto`

---

## Fase 3: Jalur gagal

### T6: Klien HTTP jalur gagal

**Deskripsi:** Menyempurnakan `ApiClient` untuk respons non-`2xx` dan kegagalan sebelum respons
diterima. Perilakunya mengikuti `apps/web/src/http/client.ts`: envelope valid dipetakan ke
`ApiFailure` dengan `code`/`message`/`details`/`request_id` dari body. Body yang bukan envelope
jadi `CLIENT_UNEXPECTED_RESPONSE`. Timeout jadi `CLIENT_TIMEOUT` dengan status `0`. Gagal jaringan
jadi `CLIENT_NETWORK` dengan status `0`. Body respons tidak pernah ditulis ke log.

**Acceptance criteria:**
- [x] Kasus wajib 3 (503 + envelope) dan 4 (502 + HTML, request ID dari header) punya test
- [x] Kasus wajib 5 (timeout, dengan timeout test beberapa milidetik) punya test
- [x] Kasus wajib 6 (`SocketException` dan `ClientException`) punya test

**Verifikasi:**
- [x] `flutter test test/core/http/` lolos, termasuk test T4
- [x] `flutter analyze` → 0 issue

**Ketergantungan:** T4. Bisa paralel dengan T5.

**Berkas:**
- `apps/mobile/lib/core/http/api_client.dart`
- `apps/mobile/test/core/http/api_client_test.dart`

**Cakupan:** S (2 berkas)

---

### T7: Layar menampilkan tidak siap, tidak terjangkau, kontrak dilanggar, dan periksa ulang

**Deskripsi:** Menambahkan varian `NotReady` ke `Readiness` (`Unreachable` sudah ada sejak T5),
memetakan `DEPENDENCY_UNAVAILABLE` di `fetchReadiness` dengan `switch` exhaustive, lalu
menampilkan setiap baris tabel perilaku di spec. `ApiContractError` ditangkap di layar dan
ditampilkan sebagai pesan kontrak. Tombol **Periksa ulang** dan tarik-untuk-muat-ulang memanggil
fetcher lagi.

**Acceptance criteria:**
- [x] `fetch_readiness_test.dart`: 200 → `Ready` urut abjad; 503 `DEPENDENCY_UNAVAILABLE` →
      `NotReady` dengan nama dependency dan request ID; error lain → `Unreachable`
- [x] Widget test: tiap kondisi (tidak siap, tidak terjangkau, kontrak dilanggar) menampilkan teks
      dari spec dan request ID bila ada; **Periksa ulang** memanggil fetcher lagi dan menampilkan
      hasil baru
- [x] Kriteria keberhasilan 5 di spec lolos di emulator

**Verifikasi:**
- [x] `flutter test` lolos
- [x] `flutter analyze` → 0 issue
- [x] Pemeriksaan manual: `docker compose stop redis` → tidak siap (`redis`); `docker compose start
      redis` → **Periksa ulang** → siap; hentikan API → tidak terjangkau
      — **lolos dengan API Go** di emulator `hris_pixel_api36`: ID permintaan di layar sama dengan
      log API. Sebelumnya juga dicoba dengan stub: port 8080 kosong → "API tidak dapat dihubungi"; stub 503
      `DEPENDENCY_UNAVAILABLE` → **Periksa ulang** → "redis: tidak tersedia" + ID permintaan; stub
      200 → tarik-untuk-muat-ulang → "Semua layanan berjalan".
      Sekali teramati layar berhenti menggambar setelah tarik-untuk-muat-ulang (stub sudah
      menjawab 200, spinner tidak bergerak lebih dari 1 menit); tidak terulang dalam 3 percobaan
      berikutnya, penyebab belum diketahui.

**Ketergantungan:** T5, T6

**Berkas:**
- `apps/mobile/lib/features/system_status/domain/readiness.dart`
- `apps/mobile/lib/features/system_status/data/fetch_readiness.dart`
- `apps/mobile/test/features/system_status/data/fetch_readiness_test.dart`
- `apps/mobile/lib/features/system_status/presentation/system_status_screen.dart`
- `apps/mobile/test/features/system_status/presentation/system_status_screen_test.dart`

**Cakupan:** M (5 berkas)

---

### Titik Pemeriksaan C: Perilaku lengkap

- [x] Semua kasus wajib di Strategi Pengujian spec punya test yang lolos
- [x] Kriteria keberhasilan 5 dan 6 di spec lolos di emulator
- [x] Diganti satu persetujuan di awal `/build auto`

---

## Fase 4: Integrasi ke monorepo

### T8: iOS mengizinkan HTTP ke jaringan lokal di debug

**Deskripsi:** Menambahkan `NSAppTransportSecurity` → `NSAllowsLocalNetworking = true` ke
`ios/Runner/Info.plist`. Kunci ini hanya membuka alamat lokal, dan `AppConfig` tetap menolak
`http` di release. Tugas ini tidak bisa diverifikasi di Windows.

**Acceptance criteria:**
- [x] `Info.plist` memuat `NSAllowsLocalNetworking`, bukan `NSAllowsArbitraryLoads`
- [x] Plist tetap XML yang valid

**Verifikasi:**
- [x] `flutter analyze` → 0 issue (plist tidak dianalisis, jadi ini hanya memastikan tidak ada
      regresi)
- [ ] Pemeriksaan manual: diff ditinjau. **iOS dicatat belum diverifikasi** sampai ada macOS

**Ketergantungan:** T2

**Berkas:** `apps/mobile/ios/Runner/Info.plist`

**Cakupan:** XS (1 berkas)

---

### T9: Skrip `*:mobile` di `package.json` root dan `.editorconfig` untuk Dart

**Deskripsi:** Menambahkan `dev:mobile`, `lint:mobile`, `test:mobile`, dan `build:mobile` persis
seperti di spec, tanpa mengubah `lint` dan `test` agregat. Menambahkan `dart` ke grup `indent_size = 2` / `max_line_length = 100` di `.editorconfig`.

**Acceptance criteria:**
- [x] `pnpm lint:mobile` dan `pnpm test:mobile` berjalan dari root di Windows
- [x] `pnpm build:mobile` menghasilkan APK debug
- [x] Skrip lain di `package.json` tidak berubah

**Verifikasi:**
- [x] `pnpm lint:mobile` → exit 0
- [x] `pnpm test:mobile` → exit 0
- [x] `pnpm build:mobile` → exit 0
- [x] `git diff package.json` hanya menambah empat baris (ditambah koma di baris `build` yang sebelumnya terakhir)

**Ketergantungan:** T2 (lebih bermakna setelah T7)

**Berkas:** `package.json`, `.editorconfig`

**Cakupan:** XS (2 berkas)

---

### T10: README root dan `apps/mobile/README.md`

**Deskripsi:** Root README: `apps/mobile` di pohon folder, Flutter 3.44 di prasyarat, perintah
`*:mobile` di tabel perintah, unit/widget test Flutter di tabel testing. `apps/mobile/README.md`:
prasyarat (Flutter, Android SDK, emulator), salin `config/dev.example.json`, arti `10.0.2.2` dan
cara memakai IP LAN untuk perangkat fisik, cara menjalankan, minimum OS hasil scaffold, dan status
iOS belum diverifikasi.

**Acceptance criteria:**
- [x] Setiap perintah di kedua README sudah dijalankan dan berhasil di T2–T9
      — kecuali `pnpm dev:mobile` dan nilai `API_ORIGIN` untuk perangkat fisik atau simulator
      iOS, yang butuh emulator, perangkat, atau macOS
- [x] Mengikuti `apps/mobile/README.md` dari clone baru cukup untuk mencapai kriteria keberhasilan 5
      — langkah README (`.env`, `infra:up`, `db:migrate`, `dev:api`, `config/dev.json`) dijalankan
      di mesin ini; belum dari clone yang benar-benar baru
- [x] Bahasa menggambarkan keadaan saat ini, bukan riwayat perubahan

**Verifikasi:**
- [x] Pemeriksaan manual: perintah dicocokkan satu per satu dengan `package.json` dan `SPEC.md`

**Ketergantungan:** T9

**Berkas:** `README.md`, `apps/mobile/README.md`

**Cakupan:** S (2 berkas)

---

### Titik Pemeriksaan D: Selesai

- [x] Kriteria keberhasilan 1–9 di spec terpenuhi, dengan iOS dicatat belum diverifikasi
- [x] `git diff --stat origin/development` tidak menyentuh `apps/api/`, `apps/web/`,
      `pnpm-workspace.yaml`, atau `docker-compose.yml`
- [x] Tidak ada kode mati, `print`/`debugPrint` sisa debug, atau log body respons
- [x] Siap ditinjau sebagai merge request ke `development`
