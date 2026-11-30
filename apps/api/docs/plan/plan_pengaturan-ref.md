# Plan: Pengaturan API HRIS (hris_v2 Reference)

## Overview
Konfigurasi dan setup awal API HRIS menggunakan PostgreSQL `hris_v2` database, Redis session, dan Go stdlib (tanpa bcrypt dependency). Mengacu pada struktur tabel `authorize.tbl_user` legacy dan model role/permission Laravel-style.

---

## Database Configuration (Config)

### File: `internal/config/config.go`

Field yang perlu di-set dari environment variable `.env`:

| Field | Sumber .env | Catatan |
|-------|-------------|---------|
| `DBHost` | `DB_HOST=localhost` | Host PostgreSQL |
| `DBPort` | `DB_PORT=5432` | Port PostgreSQL |
| `DBUser` | `DB_USER=postgres` | User PostgreSQL |
| `DBPassword` | `DB_PASSWORD=neonjake19` | Password PostgreSQL |
| `DBName` | `DB_NAME=hris_v2` | **Nama database** — pastikan nama ini sesuai dengan nama database di PostgreSQL |

**Catatan krusial:** Barisan `config.go:47` tadi baca `getenv("NAME_DB")` yang salah. Harus baca `getenv("DB_NAME")`. Database name jadi kosong dan connection string break.

### Konfigurasi Lainnya

| Field | Nilai | Catatan |
|-------|-------|---------|
| `HTTP_ADDR` | `:8080` | Port HTTP server |
| `LOG_LEVEL` | `info` | Level logging |
| `REDIS_ADDR` | `localhost:6379` | Host Redis (mode development: standalone di host) |
| `REDIS_PASSWORD` | `` (kosong) | **Development mode**: Redis running tanpa password (dari `docker run`). **Production**: harus di-set password. |
| `REDIS_DB` | `0` | Database index Redis |

---

## Database Schema (hris_v2)

### Tabel Utama (6 tables di schema `authorize`):

| # | Tabel | Kolom Kunci | Fungsi |
|---|-------|-------------|--------|
| 1 | `tbl_user` | `id_user` (PK), `username` (varchar 25), `passwd` (varchar 64, MD5), `status` | **Tabel auth utama** — login, CRUD user |
| 2 | `roles` | `id`, `name`, `guard_name` | Daftar role (hanya ada `admin`) |
| 3 | `permissions` | `id`, `name`, `guard_name` | Daftar permission |
| 4 | `menus` | `id`, `name`, `uri`, `parent_id`, `application_id`, `active`, `permission`, `icon` | Daftar menu aplikasi |
| 5 | `model_has_roles` | `role_id`, `model_type` (= "tbl_user"), `model_id` (= `id_user`) | Map user ↔ role |
| 6 | `role_has_permissions` | `permission_id`, `role_id` | Map role ↔ permission |

### Tabel Pendukung (bisa di-CRUD atau skip):

| # | Tabel | Catatan |
|---|-------|---------|
| 7 | `model_has_permissions` | Permission langsung ke user (opsional) |
| 8 | `password_resets` | Token reset password (opsional) |
| 9 | `tbl_user_group` | Group user (FK dr tbl_user) |
| 10 | `tbl_menu` | **Duplikat** `menus` — bisa skip |
| 11 | `role` | **Duplikat** `roles` — bisa digantikan |
| 12 | `role_item` | Detail granular, bisa skip |
| 13 | `tbl_aplikasi`, `tbl_group_menu`, `tbl_non_aktif` | Bukan auth core — bisa skip |

---

## Verifikasi Password (Khusus `tbl_user`)

Karena `passwd` adalah **MD5** (64 karakter hash standar), di server lakukan:

```go
import (
    "crypto/md5"
    "encoding/hex"
    "strings"
)

// Di handler login:
// 1. Decode Basic Auth -> dapat username dan password
// 2. Hitung hash MD5 dari password yang dikirim kientan
hashInput := hex.EncodeToString(md5.Sum([]byte(passwordInput)))

// 3. Query DB ambil hash yang sudah disimpan
var storedHash string
db.QueryRow("SELECT passwd FROM authorize.tbl_user WHERE username = $1", username).Scan(&storedHash)

// 4. Bandingkan
if strings.EqualFold(hashInput, storedHash) {
    // login success
} else {
    // login gagal
}
```

**Catatan penting:**
- `strings.EqualFold` digunakan karena comparison case-insensitive untuk MD5
- Bisa juga pakai `==` kalau sudah pastikan case-nya konsisten di seluruh kode
- **Jangan pakai bcrypt** — butuh dependency eksternal, stdlib `crypto/md5` sudah cukup

---

## API Endpoints

### 1. Auth (Login & Logout)

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/login` | Login via Basic Auth header: `Authorization: Basic base64(username:password)` → verify `md5(password) = tbl_user.passwd` → buat Redis session → return token |
| `DELETE` | `/api/logout` | Hapus session dari Redis |

**Alur login:**
1. Client kirim `Authorization: Basic base64(username:password)`
2. Server decode base64 → dapat username:password
3. Query `SELECT passwd FROM authorize.tbl_user WHERE username = $1`
4. Hitung `md5(password)` dari input client
5. Bandingkan dengan `passwd` di DB
6. Jika cocok → generate random token → simpan di Redis `key=token, value=id_user, TTL=24h` → kirim token ke client
7. Selanjutnya tiap request pakai `Authorization: Bearer <token>`

---

### 2. Users CRUD (Admin Only)

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/users` | List semua user dari `tbl_user` (filter: username, status) |
| `GET` | `/api/users/{id_user}` | Get user by `id_user` |
| `POST` | `/api/users` | Create user baru → hash MD5 password sebelum simpan ke `tbl_user` |
| `PUT` | `/api/users/{id_user}` | Update user → boleh ubah password (hash MD5 baru) |
| `DELETE` | `/api/users/{id_user}` | Delete user |

---

### 3. Roles CRUD (Admin Only)

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/roles` | List semua role |
| `GET` | `/api/roles/{id}` | Get role by ID |
| `POST` | `/api/roles` | Create role |
| `PUT` | `/api/roles/{id}` | Update role |
| `DELETE` | `/api/roles/{id}` | Delete role |

---

### 4. Permissions CRUD (Admin Only)

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/permissions` | List semua permission |
| `GET` | `/api/permissions/{id}` | Get permission by ID |
| `POST` | `/api/permissions` | Create permission |
| `PUT` | `/api/permissions/{id}` | Update permission |
| `DELETE` | `/api/permissions/{id}` | Delete permission |

---

### 5. Menus CRUD (Admin Only)

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/menus` | List semua menu (recursive berdasarkan `parent_id`) |
| `GET` | `/api/menus/{id}` | Get menu by ID |
| `POST` | `/api/menus` | Create menu |
| `PUT` | `/api/menus/{id}` | Update menu |
| `DELETE` | `/api/menus/{id}` | Delete menu |

---

### 6. Mapping (User ↔ Role) — Admin Only

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/users/{id_user}/roles` | List role yang dimiliki user |
| `POST` | `/api/users/{id_user}/roles` | Assign role ke user → insert ke `model_has_roles` (`model_id`=`id_user`, `model_type`=`"tbl_user"`) |
| `DELETE` | `/api/users/{userId}/roles/{roleId}` | Remove role dari user → hapus dari `model_has_roles` |

---

### 7. Mapping (Role ↔ Permission) — Admin Only

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/roles/{id}/permissions` | List permission milik role |
| `POST` | `/api/roles/{id}/permissions` | Assign permission ke role → insert ke `role_has_permissions` |
| `DELETE` | `/api/roles/{roleId}/permissions/{permId}` | Remove permission dari role → hapus dari `role_has_permissions` |

---

## Alur Autentikasi (Flow)

```
Client                      Server
│                           │
│ 1. GET /api/login         │
│    Header: Authorization: Basic base64(username:password) │
│                           │
│ 2. Query tbl_user by username │
│ 3. Hitung md5(password) dari client │
│ 4. Bandingkan dengan tbl_user.passwd │
│ 5. Jika cocok → generate random token │
│ 6. Simpan di Redis: key=token, value=id_user, TTL=24h │
│ 7. Kembalikan token ke client │
│                           │
│ 8. Selanjutnya tiap request: │
│    Header: Authorization: Bearer <token> │
│    Middleware cek Redis → ambil id_user │
│    Cek di model_has_roles: user punya role admin? │
│    Jika iya → lanjut, kalau ngga → 403 Forbidden │
```

---

## Struktur File (Yang Akan Dibuat/Diubah)

```
apps/api/
├ go.mod                          # + pgx/v5 (ga butuh bcrypt, pake stdlib crypto/md5)
├ .env                            # sudah ada: DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME, REDIS_ADDR, dll
├ cmd/api/main.go                 # + init pgx pool, pass ke router, close Redis
├ internal/
│   ├── config/config.go          # fields DB sudah ada, baca dari env
│   ├── database/
│   │   └── postgres.go           # pgxpool.New(), koneksi ke PostgreSQL
│   ├── auth/
│   │   ├── handler.go            # GET /login (verify md5), DELETE /logout
│   │   ├── session.go            # Redis: Create/Get/Delete session
│   │   └── middleware.go         # RequireAdmin: cek Bearer token + role admin
│   ├── user/
│   │   ├── handler.go              # CRUD handler pake id_user, username
│   │   └── store.go                # SQL queries ke tbl_user
│   ├── role/
│   │   ├── handler.go              # CRUD handler authorize.roles
│   │   └── store.go                # SQL queries ke roles
│   ├── permission/
│   │   ├── handler.go              # CRUD handler authorize.permissions
│   │   └── store.go
│   ├── menu/
│   │   ├── handler.go              # CRUD handler authorize.menus
│   │   └── store.go
│   └── mapping/
│       ├── handler.go              # Assign/remove role ke user
│       └── store.go                # SQL ke model_has_roles + role_has_permissions
└── internal/router/router.go     # + semua route baru + RequireAdmin middleware
└── openapi.yaml                    # + semua endpoint baru
```

---

## Tahapan Implementasi

### Step 1: Inisialisasi DB Connection
1. Cek `go.mod` — hanya butuh `pgx/v5`, ga perlu `bcrypt` atau library MD5 eksternal (sudah ada di stdlib `crypto/md5`)
2. Pastikan `config.go` baca `getenv("DB_NAME")` (bukan `NAME_DB`)
3. Buat `internal/database/postgres.go` — init `pgxpool.Pool`
4. Update `main.go` — buat pool, pass ke router, close pada shutdown
5. Update health check — tambah PostgreSQL ping

### Step 2: Auth (Login & Session)
1. Buat `internal/auth/session.go` — fungsi Create, Get, Delete di Redis
2. Buat `internal/auth/handler.go`:
   - `GET /api/login` — decode Basic Auth → query `tbl_user` by username → `md5(password) == passwd` → buat session Redis → return token
   - `DELETE /api/logout` — hapus session dari Redis
3. Buat `internal/auth/middleware.go` — `RequireAdmin`: parse Bearer token → lookup Redis → cek user punya role admin di `model_has_roles`

### Step 3: Users CRUD
1. Buat `internal/user/store.go` — List, GetByID, Create (hash MD5), Update, Delete
2. Buat `internal/user/handler.go` — 5 endpoint CRUD, semua behind `RequireAdmin`

### Step 4: Roles & Permissions
1. Buat `internal/role/store.go` + `handler.go`
2. Buat `internal/permission/store.go` + `handler.go`

### Step 5: Menus
1. Buat `internal/menu/store.go` + `handler.go`

### Step 6: Mapping
1. Buat `internal/mapping/store.go` + `handler.go`
   - Assign role: insert `model_has_roles` (model_id, model_type="tbl_user", role_id)
   - Remove role: delete dari `model_has_roles`
   - Assign permission: insert `role_has_permissions` (role_id, permission_id)
   - Remove permission: delete dari `role_has_permissions`

### Step 7: Wiring
1. Update `internal/router/router.go` — daftarkan semua route baru + `RequireAdmin` middleware di awal
2. Update `openapi.yaml` — dokumentasi semua endpoint

### Step 8: Seed Admin Awal
1. Buat script SQL atau CLI untuk insert user admin pertama:
```sql
INSERT INTO authorize.tbl_user (username, passwd, email, status, id_user_group)
VALUES ('admin', MD5('password_admin'), 'admin@hris.local', 1, 1);
-- lalu assign role admin:
INSERT INTO authorize.model_has_roles (role_id, model_id, model_type)
VALUES ((SELECT id FROM authorize.roles WHERE name='admin'), 1, 'tbl_user');
```

---

## Risiko & Catatan

| Risk | Mitigasi |
|------|----------|
| `passwd` di `tbl_user` adalah MD5, bukan bcrypt | Verifikasi pakai `md5()` di Go, ga butuh library eksternal |
| Kolom `username` varchar(25) lebih pendek dari standar 191 | Pastikan username admin < 25 char, atau alter table kalau butuh panjang lebih |
| `model_type` di `model_has_roles` harus "tbl_user" | Harus konsisten di seluruh query, bukan boleh "App\\Models\\User" |
| Login pakai GET + Basic Auth | Password akan kelihat di browser history/log JIKA pakai HTTP (bukan HTTPS). Wajib pakai HTTPS di production. |
| Tabel `tbl_user` ga punya `email_verified_at` atau `remember_token` | Bisa tambah kolom kalau butuh fitur register lengkap, tapi untuk sekarang cukup username+password. |
| Redis password di development kosong | Hanya untuk development lokal. Production wajib pakai password Redis. |
| Connection string `sslmode=disable` | Pastikan tidak diparsing salah sebagai database name (lihat config.go:57). |

---

## Ringkasan

- **Total endpoint:** ~35 endpoint (Auth + Users CRUD + Roles CRUD + Permissions CRUD + Menus CRUD + Mapping)
- **Tabel utama:** `tbl_user`, `roles`, `permissions`, `menus`, `model_has_roles`, `role_has_permissions`
- **Password:** MD5 compare (stdlib Go, ga butuh dependency eksternal)
- **Session:** Redis dengan TTL 24 jam, token di `Authorization: Bearer`
- **Hanya admin:** Semua endpoint di protect oleh middleware cek role admin dari `model_has_roles`
- **Koneksi DB:** Pastikan `DB_NAME` di .env sesuai dengan nama database PostgreSQL
- **Redis:** Mode development bisa pakai standalone di host (`REDIS_ADDR=localhost:6379`, password kosong)

Selesaianya, API siap diuji dengan:
```
curl -X GET http://localhost:8080/api/login -H "Authorization: Basic YWRtaW46YWRtaW4xMjM="
→ Response: {"token":"..."}
```