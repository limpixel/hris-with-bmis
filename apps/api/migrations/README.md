# Migrations

Skema database berubah hanya lewat berkas di folder ini. Berkas di-embed ke binary `migrate`
dan dijalankan oleh [goose](https://github.com/pressly/goose) secara berurutan menurut versi.

```bash
pnpm db:new create_employees   # buat berkas kosong <yyyymmddhhmmss>_create_employees.sql
pnpm db:migrate                # jalankan semua migration yang belum diterapkan
pnpm db:status                 # daftar migration beserta statusnya
```

## Aturan

- **Maju saja.** Tidak ada `-- +goose Down` dan tidak ada perintah `down`. Perubahan yang perlu
  dibatalkan dibatalkan dengan migration baru, supaya semua environment mencapai skema yang sama
  lewat riwayat yang sama. `migrate` menolak berkas yang punya bagian Down.
- **Jangan edit berkas yang sudah di-merge.** Environment yang sudah menjalankannya tidak akan
  menjalankannya lagi, jadi editnya hanya berlaku di database baru dan skemanya jadi berbeda.
- **Satu perubahan per berkas.** Satu tabel, satu kolom, atau satu indeks. Berkas yang gagal
  di-rollback seluruhnya, jadi berkas kecil lebih mudah diperbaiki.
- **Urutan versi harus sesuai urutan merge.** Versi berupa timestamp saat berkas dibuat. Kalau
  branch Anda di-merge setelah migration yang lebih baru sudah jalan, `migrate up` menolak
  berjalan. Buat ulang berkasnya dengan `pnpm db:new` supaya versinya paling baru.
- **Expand → migrate → contract.** Jangan ganti nama atau hapus kolom yang masih dibaca kode yang
  sedang berjalan. Tambah dulu yang baru, pindahkan data dan kode, hapus yang lama di rilis
  terpisah.

## Perilaku saat dijalankan

- Setiap berkas berjalan dalam transaksinya sendiri. Kalau gagal, perubahannya dibatalkan dan
  berkas sesudahnya tidak dijalankan.
- `lock_timeout` 10 detik: DDL yang menunggu lock tabel sibuk akan gagal, bukan mengantre dan
  memblokir semua query API di belakangnya. Jalankan ulang saat trafik lebih sepi.
- Tanpa `statement_timeout`, karena backfill dan pembuatan indeks memang bisa lama.
- Beberapa `migrate up` yang jalan bersamaan saling menunggu lewat advisory lock PostgreSQL
  (maksimal 5 menit), jadi setiap migration tetap hanya diterapkan sekali.

`CREATE INDEX CONCURRENTLY` tidak boleh ada di dalam transaksi. Taruh di berkasnya sendiri dan
matikan transaksinya:

```sql
-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY employees_department_id_idx ON employees (department_id);
```

Statement yang memuat `;` di dalamnya, seperti fungsi PL/pgSQL, dibungkus
`-- +goose StatementBegin` dan `-- +goose StatementEnd`.

## Deploy

Migration dijalankan sebagai langkah terpisah **sebelum** API versi baru di-rollout, memakai image
yang sama:

```bash
docker run --rm --entrypoint /migrate -e DATABASE_URL=... <image-api> up
```

Dengan `docker compose --profile full up`, service `migrate` jalan lebih dulu dan API baru
menyala setelah migration selesai tanpa error.
