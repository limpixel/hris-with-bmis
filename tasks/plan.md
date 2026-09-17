# Rencana Implementasi: Kerangka Aplikasi Mobile HRIS

Sumber: [SPEC.md](../SPEC.md). Status: **disetujui.**

## Ikhtisar

Membuat `apps/mobile`, proyek Flutter untuk Android dan iOS, dengan satu layar **Status sistem**
yang membaca `GET /api/readyz`. Urutan kerja mengikuti risiko: pertama pastikan proyek bisa di-build
di path repo ini, lalu pastikan emulator bisa menjangkau API lokal, baru setelah itu jalur gagal dan
integrasi ke monorepo. Setiap tugas meninggalkan aplikasi yang bisa dijalankan.

## Keputusan Arsitektur

- **Bercabang dari `development`, bukan `main`.** `main` belum memuat pengecekan PostgreSQL di
  `/readyz` (93211a4) maupun ADR-0002. `origin/development` sudah memuat semuanya. Branch kerja:
  `feat/mobile-scaffold`.
- **`flutter create --empty`.** Tanpa aplikasi counter contoh, jadi tidak ada kode template yang
  harus dihapus. `SPEC.md` sudah diperbarui.
- **Layar menerima fungsi fetch lewat konstruktor** (`Future<Readiness> Function()`), bukan
  membuat `ApiClient` sendiri. Widget test cukup memakai fetcher palsu, dan `app.dart` jadi
  satu-satunya tempat merangkai `http.Client` → `ApiClient` → `fetchReadiness`.
- **Timeout diinjeksi ke `ApiClient`** (bawaan 10 d). Test timeout memakai beberapa milidetik
  sungguhan, tanpa `fake_async`, karena menambah dependency harus ditanyakan dulu.
- **Flag release diinjeksi ke validasi config** (`kReleaseMode` dari `main.dart`), supaya aturan
  "HTTP ditolak di release" bisa diuji tanpa build release.
- **Klien HTTP dibangun dua kali, bukan sekaligus.** Jalur sukses dibuat lebih dulu supaya irisan
  ujung ke ujung ke emulator (risiko terbesar) cepat terbukti. Jalur gagal menyusul dan bisa
  dikerjakan paralel dengan layar.
- **ADR-0003 ditulis pertama.** Pilihan Flutter adalah keputusan yang paling mahal dibalikkan.

## Graf Ketergantungan

```
T1 ADR-0003 ─────────────────────────────────────────────┐
                                                         │
T2 Scaffold ────────────────┬── T3 Config API_ORIGIN     │
                            │         │                  │
                            │   T4 Klien HTTP: sukses    │
                            │         │                  │
                            │   ┌─────┴──────┐           │
                            │   T5 Layar siap  T6 Klien HTTP: gagal
                            │   └─────┬──────┘           │
                            │   T7 Layar kondisi gagal   │
                            │                            │
                            ├── T8 iOS local networking  │
                            └── T9 Skrip root            │
                                      │                  │
                                T10 README ──────────────┘
```

## Daftar Tugas

Detail lengkap tiap tugas ada di [todo.md](todo.md).

### Fase 1: Fondasi

- [x] T1: ADR-0003, Flutter untuk aplikasi mobile (S)
- [x] T2: Scaffold `apps/mobile` yang bisa di-build jadi APK debug (M)
- [x] T3: `API_ORIGIN` divalidasi saat start, dengan layar error config (M)

### Titik Pemeriksaan A: Fondasi

- [x] `flutter analyze` 0 issue, cek format lolos, `flutter test` lolos
- [x] `flutter build apk --debug` berhasil di path repo yang mengandung spasi
- [x] `flutter run` tanpa config menampilkan layar error `API_ORIGIN` di emulator
- [x] Diganti satu persetujuan di awal `/build auto`

### Fase 2: Jalur siap, ujung ke ujung

- [x] T4: Klien HTTP jalur sukses dan pelanggaran kontrak (S)
- [x] T5: Layar status menampilkan "Semua layanan berjalan" dari API lokal di emulator (M)

### Titik Pemeriksaan B: Irisan ujung ke ujung

- [ ] Emulator → `http://10.0.2.2:8080/api/readyz` → layar menampilkan `postgres` dan `redis` — **sebagian:** terbukti dengan stub, belum dengan API Go (`.env` belum ada)
- [x] Semua test lolos
- [x] Diganti satu persetujuan di awal `/build auto`

### Fase 3: Jalur gagal

- [x] T6: Klien HTTP jalur gagal: envelope, body bukan JSON, timeout, jaringan (S) — paralel dengan T5
- [x] T7: Layar menampilkan tidak siap, tidak terjangkau, kontrak dilanggar, dan periksa ulang (M)

### Titik Pemeriksaan C: Perilaku lengkap

- [ ] Kriteria keberhasilan 5 di spec lolos: Redis mati, API mati, lalu pulih lewat **Periksa ulang** — **sebagian:** semua transisi terbukti dengan stub dan port kosong, belum dengan API Go; satu kali layar berhenti menggambar setelah tarik-untuk-muat-ulang, tidak terulang
- [x] Semua kasus wajib di Strategi Pengujian punya test
- [x] Diganti satu persetujuan di awal `/build auto`

### Fase 4: Integrasi ke monorepo

- [x] T8: iOS mengizinkan HTTP ke jaringan lokal di debug (XS)
- [x] T9: Skrip `*:mobile` di `package.json` root dan `.editorconfig` untuk Dart (XS)
- [x] T10: README root dan `apps/mobile/README.md` (S)

### Titik Pemeriksaan D: Selesai

- [ ] Kriteria keberhasilan 1–9 di spec terpenuhi, dengan iOS dicatat belum diverifikasi — 1–4, 6, 7, dan 9 terpenuhi. 5 dan bukti 8 baru terbukti dengan stub, belum dengan API Go
- [x] `git diff --stat origin/development` tidak menyentuh `apps/api/`, `apps/web/`,
      `pnpm-workspace.yaml`, atau `docker-compose.yml`
- [x] Definition of Done: tidak ada kode mati atau `print` debug, tidak ada log body respons
- [x] Siap ditinjau sebagai merge request ke `development`

## Peluang Paralelisasi

| Bisa paralel | Syarat |
| --- | --- |
| T1 dengan semua tugas lain | Tidak ada |
| T5 dengan T6 | T4 selesai. T6 hanya menyentuh `api_client.dart` dan test-nya, T5 tidak |
| T8 dan T9 dengan Fase 2–3 | T2 selesai |

T7 harus menunggu T5 dan T6. T10 ditulis terakhir supaya perintah di README sama dengan yang
benar-benar sudah jalan.

## Risiko dan Mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| Path repo mengandung spasi (`Human Resource Information System`) membuat Gradle atau Flutter gagal build | Tinggi | Dibuktikan di T2 dengan `flutter build apk --debug` sebelum menulis kode apa pun. Kalau gagal, berhenti dan diskusikan (misalnya `subst` drive) |
| Android memblokir HTTP tanpa TLS, jadi emulator tidak bisa menjangkau API lokal | Tinggi | Dibuktikan di T5 lewat `src/debug/AndroidManifest.xml`, sebelum jalur gagal dibangun |
| Build Gradle pertama lambat karena mengunduh dependency | Sedang | Dijalankan di T2 dengan timeout panjang, di latar belakang |
| `http` membungkus `SocketException` menjadi `ClientException`, sehingga klasifikasi error keliru | Sedang | T6 menguji keduanya. Keduanya dipetakan ke `CLIENT_NETWORK` |
| iOS tidak bisa di-build atau diuji di Windows | Sedang | T8 hanya mengubah `Info.plist`. Spec dan README mencatat iOS **belum diverifikasi** |
| `.gitattributes` (`eol=lf`) berbenturan dengan berkas `.bat` hasil generate | Rendah | `gradlew.bat` sudah di-ignore oleh `android/.gitignore` bawaan Flutter. Dicek dengan `git status` di T2 |
| Berkas hasil generate ikut ter-commit (`.dart_tool/`, `build/`, `local.properties`) | Rendah | Dicek dengan `git status --short` sebelum commit T2 |

## Keputusan dan Pertanyaan Terbuka

Sudah diputuskan (lihat [SPEC.md](../SPEC.md#keputusan-yang-sudah-diambil)): `--org id.co.nusatekno`,
skrip `*:mobile` tidak ikut agregat, dan branch `feat/mobile-scaffold` dari `origin/development`.

Pertanyaan yang masih terbuka tidak memblokir rencana ini:

1. **Mac untuk iOS.** Tanpa Mac, iOS tercatat belum diverifikasi di T8 dan T10.
2. **Codegen Dart, FVM, dan minimum OS.** Angka minimum OS dicatat di README pada T10 dari hasil
   scaffold.
