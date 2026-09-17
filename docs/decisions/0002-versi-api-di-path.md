# ADR-0002: Versi API di path `/api/v1`, probe health tetap tanpa versi

## Status
Diterima

## Tanggal
2026-09-17

## Konteks
- Endpoint yang ada saat ini hanya `GET /api/healthz` dan `GET /api/readyz`, ditambah
  `/api/docs` dan `/api/openapi.yaml` untuk dokumentasi. Belum ada satu pun endpoint bisnis.
- Modul HRIS (karyawan, cuti, absensi, dan seterusnya) akan ditambahkan paralel oleh beberapa
  anggota tim ([ADR-0001](0001-struktur-modul-backend.md)). Setiap modul menambah route Go, path
  di `apps/api/openapi.yaml`, dan pemanggilan dari web.
- Aturan kontrak API tim menyatakan perubahan yang merusak kompatibilitas (hapus atau ganti nama
  field, ubah tipe, opsional jadi wajib) membutuhkan versi baru.
- Belum ada versi apa pun di API: tidak di path, header, maupun query. `info.version` di spec
  (`0.1.0`) tidak dibaca oleh kode mana pun.
- Klien web memanggil API lewat satu fungsi, `getJson(path)` di `apps/web/src/http/client.ts`, yang
  selalu menempelkan `/api` di depan `path`. Nilai `path` sama dengan kunci path di spec, dan spec
  memakai `servers: /api`.
- Middleware `AccessLog` sengaja mencatat path tanpa query string, karena query bisa membawa
  data pribadi.
- `http.ServeMux` mencocokkan route berdasarkan metode, host, dan path, tidak berdasarkan
  header atau query.
- URL probe sudah dipakai di luar kode API: `apps/web/playwright.config.ts` menunggu
  `/api/healthz` sebelum E2E berjalan.
- Web dan API di-deploy bersamaan dari repo yang sama (`docker-compose.yml`, profil `full`). Klien
  lain di luar repo ini (aplikasi mobile, integrasi pihak ketiga) belum tercatat.

## Keputusan
Endpoint API diberi versi mayor di path, dimulai dari `/api/v1/`. Di spec, `servers` tetap `/api`
dan path berversi ditulis lengkap dengan prefiksnya (`/v1/employees`), sehingga kunci path di spec,
argumen `getJson`, dan pola route Go selalu sama persis. Probe health (`/api/healthz`,
`/api/readyz`) tetap di luar versi. Dokumentasi mengikuti versi yang digambarkannya:
`/api/v1/docs` dan `/api/v1/openapi.yaml`. Perubahan aditif (field opsional baru, endpoint baru)
masuk ke `v1`. Perubahan yang merusak kompatibilitas masuk ke versi mayor berikutnya, dan `v1` tetap
dilayani sampai pensiunnya diputuskan.

## Alternatif yang Dipertimbangkan

### Tanpa versi (tetap seperti sekarang)
- Kelebihan: tidak ada prefiks yang diulang di setiap path; paling sederhana selama web adalah
  satu-satunya klien dan selalu di-deploy bersama API.
- Kekurangan: perubahan yang merusak kompatibilitas tidak punya tempat selain menimpa endpoint yang
  sedang dipakai; menambahkan prefiks belakangan berarti mengubah setiap route, path spec, dan
  pemanggilan web.
- Ditolak karena: saat ini belum ada endpoint bisnis, jadi prefiks bisa dipasang tanpa mengubah
  pemanggilan yang sudah ada. Setelah modul-modul ADR-0001 masuk, biaya yang sama berlipat sesuai
  jumlah endpoint, dan aturan kontrak tim sudah mensyaratkan versi baru untuk perubahan yang merusak.

### Versi lewat header (`Accept: application/vnd.hris.v1+json` atau `API-Version: 1`)
- Kelebihan: URL tetap bersih dan tidak berubah antar versi.
- Kekurangan: versi tidak terlihat di URL, access log, maupun tab Network browser; setiap pemanggil
  (curl, Scalar, test) harus ingat mengirim header.
- Ditolak karena: `AccessLog` hanya mencatat path, sehingga versi yang dipanggil tidak terlacak dari
  log, dan `http.ServeMux` tidak bisa memilih handler berdasarkan header sehingga routing versi harus
  ditulis tangan.

### Versi lewat query (`?version=1`)
- Kelebihan: mudah dicoba dari browser.
- Kekurangan: sama tidak terlihatnya di log dan sama tidak didukungnya oleh `http.ServeMux`.
- Ditolak karena: `AccessLog` sengaja membuang query string demi data pribadi, jadi versi tidak
  pernah tercatat; mengubah itu melemahkan perlindungan yang sudah ada.

### Semua endpoint, termasuk health, di bawah `/api/v1`
- Kelebihan: satu prefiks untuk semua, tanpa pengecualian.
- Kekurangan: URL probe terikat ke versi API; saat `v1` dipensiunkan, semua konfigurasi probe ikut
  berubah padahal perilaku probe tidak berubah.
- Ditolak karena: probe dipakai oleh infrastruktur dan tooling (`playwright.config.ts`), bukan oleh
  logika bisnis klien, dan bentuk responsnya tidak mengikuti siklus versi API.

### `servers: /api/v1` di spec, dengan override `servers: /api` per path untuk health
- Kelebihan: prefiks versi tidak diulang di setiap kunci path.
- Kekurangan: `getJson` hanya punya satu base URL, jadi klien harus tahu path mana yang di-override.
- Ditolak karena: daftar path yang di-override akan tersimpan dua kali, di spec dan di klien web,
  dan tipe hasil `openapi-typescript` tidak membawa informasi `servers`, sehingga salah base URL
  tidak tertangkap oleh type-check.

## Konsekuensi
Yang menjadi lebih mudah:
- Perubahan yang merusak kompatibilitas punya tempat (`/api/v2/...`) tanpa mematikan klien lama.
- Versi yang dipanggil terlihat langsung di access log, URL, dan tab Network browser.
- Kunci path spec, argumen `getJson`, dan pola route Go sama persis, jadi pencarian teks menemukan
  ketiganya sekaligus.

Yang menjadi lebih sulit:
- Setiap path berversi mengulang prefiks `/v1` di spec, route Go, dan pemanggilan web.
- Saat `v2` lahir, handler `v1` dan `v2` harus dipelihara bersamaan sampai `v1` dipensiunkan, dan
  bentuk spec untuk dua versi (satu berkas atau berkas per versi) belum diputuskan.
- Ada dua jenis endpoint yang aturannya berbeda (berversi dan probe tanpa versi); peninjau harus
  memastikan endpoint bisnis baru tidak didaftarkan tanpa `/v1`.

Yang harus dikerjakan:
- Pindahkan dokumentasi ke `/api/v1/docs` dan `/api/v1/openapi.yaml` (dikerjakan bersama ADR ini).
- Setiap modul baru mendaftarkan route sebagai `"<METHOD> /api/v1/<resource>"` dan menulis path spec
  sebagai `/v1/<resource>`.
- Saat perubahan pertama yang merusak kompatibilitas dibutuhkan: putuskan bentuk spec untuk dua
  versi dan kebijakan pensiun `v1` dalam ADR baru.

## Pemicu Peninjauan Ulang
- Perubahan pertama yang merusak kompatibilitas `v1` diusulkan.
- Klien di luar repo ini (aplikasi mobile atau integrasi pihak ketiga) mulai memakai API. Pada saat
  itu masa dukungan versi lama perlu dijanjikan secara eksplisit.
- Dipastikan API hanya akan dipakai oleh web dari repo ini yang selalu di-deploy bersamaan. Pada
  saat itu prefiks versi hanya menambah beban tanpa manfaat.
