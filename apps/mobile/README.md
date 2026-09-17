# HRIS Mobile

Aplikasi mobile HRIS untuk Android dan iOS, dibangun dengan Flutter. Alasan memilih Flutter ada di
[ADR-0003](../../docs/decisions/0003-flutter-untuk-aplikasi-mobile.md).

Saat ini aplikasi berisi satu layar, **Status sistem**, yang membaca `GET /api/readyz` dan
menampilkan apakah API, PostgreSQL, dan Redis bisa dihubungi.

| | |
| --- | --- |
| Application ID | `id.co.nusatekno.hris_mobile` |
| Android minimum | API 24 (Android 7.0), bawaan Flutter 3.44 |
| iOS minimum | 13.0 |
| Status iOS | **Belum diverifikasi.** Build iOS butuh macOS dan belum pernah dijalankan |

## Prasyarat

- Flutter 3.44 (Dart 3.12). Cek dengan `flutter --version`.
- Android SDK beserta emulator, atau perangkat Android dengan USB debugging. Cek dengan
  `flutter doctor`.
- API berjalan secara lokal: `pnpm infra:up`, `pnpm db:migrate`, lalu `pnpm dev:api` dari root repo
  (lihat [README root](../../README.md#menjalankan-secara-lokal)).

## Config

Alamat API dikirim saat build lewat `--dart-define-from-file`, bukan dibaca saat aplikasi berjalan.
Salin contoh config sekali:

```bash
cp apps/mobile/config/dev.example.json apps/mobile/config/dev.json
```

`config/dev.json` tidak di-commit. Isinya hanya `API_ORIGIN`, yaitu skema, host, dan port API tanpa
path. Aplikasi menambahkan `/api` sendiri.

| Tempat aplikasi berjalan | `API_ORIGIN` |
| --- | --- |
| Emulator Android | `http://10.0.2.2:8080` (alamat komputer host dari dalam emulator) |
| Perangkat Android fisik | `http://<IP LAN komputer>:8080`. Perangkat dan komputer harus di jaringan yang sama, dan firewall harus mengizinkan port 8080 |
| Simulator iOS | `http://localhost:8080` |

Kalau `API_ORIGIN` kosong atau tidak valid, aplikasi menampilkan layar **Konfigurasi aplikasi tidak
valid** beserta alasannya. Aplikasi tidak memakai alamat bawaan.

HTTP tanpa TLS hanya bisa dipakai saat pengembangan:

- **Android:** hanya diizinkan di build debug (`android/app/src/debug/AndroidManifest.xml`).
- **iOS:** `NSAllowsLocalNetworking` di `ios/Runner/Info.plist` hanya membuka alamat lokal.
- **Build release:** menolak `API_ORIGIN` yang memakai `http`.

## Menjalankan

Dari root repo, dengan emulator atau perangkat yang sudah menyala:

```bash
pnpm dev:mobile
```

Perintah itu sama dengan `flutter run --dart-define-from-file=config/dev.json` di `apps/mobile`.
Kalau ada lebih dari satu perangkat, pilih dengan `-d <id>` dari `flutter devices`.

## Perintah

| Dari root | Di `apps/mobile` | Fungsi |
| --- | --- | --- |
| `pnpm test:mobile` | `flutter test` | Unit dan widget test |
| `pnpm lint:mobile` | `flutter analyze` lalu `dart format --output=none --set-exit-if-changed lib test` | Analisis statis dan cek format |
| `pnpm build:mobile` | `flutter build apk --debug --dart-define-from-file=config/dev.json` | APK debug di `build/app/outputs/flutter-apk/app-debug.apk` |
| — | `flutter test --coverage` | Coverage di `coverage/lcov.info` |
| — | `dart format lib test` | Merapikan format (lebar baris 100) |

## Struktur

```
lib/
├── main.dart               validasi config, lalu App atau ConfigErrorApp
├── app.dart                MaterialApp dan perangkaian ApiClient → layar
├── core/
│   ├── config/             AppConfig: API_ORIGIN tervalidasi
│   └── http/               ApiClient dan ApiResult
└── features/<fitur>/
    ├── domain/             state yang ditampilkan (sealed class)
    ├── data/               panggilan API dan decoder respons
    └── presentation/       layar dan widget
test/                       cermin dari lib/
```

## Konvensi

- **Hasil API berupa `ApiResult`.** `ApiClient.getJson` mengembalikan `ApiSuccess` atau
  `ApiFailure`. Bentuk error dan kode error klien (`CLIENT_TIMEOUT`, `CLIENT_NETWORK`,
  `CLIENT_UNEXPECTED_RESPONSE`) sama dengan klien web. Timeout 10 detik membatalkan request.
- **Respons 2xx yang tidak cocok kontrak adalah bug server.** Decoder melempar `FormatException`,
  lalu klien melemparnya ulang sebagai `ApiContractError`. Layar menampilkan pesan agar pengguna
  menghubungi tim pengembang.
- **Decoder ditulis manual.** Ubah decoder dan test-nya di merge request yang sama dengan perubahan
  `apps/api/openapi.yaml`.
- **Bercabang berdasarkan `code`, tidak pernah berdasarkan `message`.**
- **Layar menerima fungsi fetch lewat konstruktor**, supaya widget test cukup memakai fetcher palsu.
  `app.dart` adalah satu-satunya tempat merangkai `http.Client`, `ApiClient`, dan layar.
- **Test HTTP memakai `MockClient`** dari `package:http/testing.dart`, tanpa library mocking
  tambahan.
- **Teks UI dalam bahasa Indonesia.** Identifier dan komentar dalam bahasa Inggris.
- **Jangan menulis body respons atau data pegawai ke log.**
