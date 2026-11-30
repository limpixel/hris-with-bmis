# Plan: BPPJS & Pajak Settings (hris_v2 Database Reference)

## Overview
Reference plan untuk konfigurasi BPPJS (Badan Perusahaan Penunjang Jasa/Security) dan pengaturan pajak di database `hris_v2`. Database ini memiliki schema yang kaya dengan tabel di berbagai namespace: `ref`, `payroll`, `master`, dan `authorize`.

---

## Database Schema Structure

### Nama Schema yang Digunakan

| Schema | Deskripsi | Contoh Tabel |
|--------|-----------|--------------|
| `ref` | Referensi/master data (bpjs, pajak, komponen gaji) | `bpjs_health_rates`, `progressive_tax_rates`, `ptkp_categories`, `salary_components` |
| `payroll` | Data gaji, cuti, absensi, pajak Karyawan | `employee_tax_profiles`, `payroll_items`, `payroll_item_tax_details`, `payroll_runs` |
| `master` | Data master karyawan, posisi, jabatan | `employees`, `positions`, `departments` |
| `authorize` | Tabel auth/user (legacy HRIS) | `tbl_user`, `roles`, `permissions`, `menus` |

---

## Tabel BPPJS & Pajak Utama

### 1. Tabel BPJS (Ref Schema)

Tabel ini berisi tarif dan konfigurasi BPJS Kesehatan serta BPJS Tenaga Kerja.

| Tabel | Fungsi | Kolom Penting |
|-------|--------|---------------|
| `bpjs_health_rates` | Tarif pemotongan BPJS Kesehatan per periode | `rate`, `effective_date`, `category` |
| `bpjs_labor_program_type` | Tipe program BPJS Tenaga Kerja (aspek pekerjaan) | `code`, `name`, `description` |
| `bpjs_labor_rates` | Tarif pemotongan BPJS TK per jenis program | `rate`, `program_type_id`, `effective_date` |

**Catatan:** Tabel-tabel BPJS ini digunakan untuk menghitung besaran pemotongan gaji karyawan sesuai regulasi BPJS yang berlaku.

---

### 2. Tabel Pajak (Ref Schema)

Tabel terkuitung dengan PPN, PPh, dan konfigurasi PTKP (Potongan Tangible Kewajiban Pajak).

| Tabel | Fungsi | Kolom Penting |
|-------|--------|---------------|
| `progressive_tax_rates` | Sata pajak progresif per tingkat penghasilan | `income_threshold`, `tax_rate`, `status` |
| `ptkp_categories` | Kategori PTKP (Potongan Tangible Kewajiban Pajak) berdasarkan status kahwin/terlentang | `category`, `annual_amount`, `status` |
| `ter_rates` | Tarif tunjangan keluarga atau insentif pajak | `rate`, `description`, `effective_date` |

**Catatan:** Tabel-tabel ini digunakan untuk menghitung pemotongan PPh bulanan karyawan berdasarkan penghasilan kotor dan status PTKP yang dipilih.

---

### 3. Tabel Pajak Karyawan (Payroll Schema)

Tabel ini menyimpan konfigurasi pajak per karyawan individual.

| Tabel | Fungsi | Kolom Penting |
|-------|--------|---------------|
| `employee_tax_profiles` | Profil pajak per karyawan | `employee_id`, `ptkp_category_id`, `status`, `created_at` |
| `payroll_item_tax_details` | Detail pemotongan pajak per item gaji | `payroll_item_id`, `tax_rate`, `tax_amount`, `calculation_basis` |

**Alur perhitungan pajak karyawan:**
1. Ambil `ptkp_category_id` dari `employee_tax_profiles` per karyawan
2. Ambil tarif dari `progressive_tax_rates` berdasarkan income threshold
3. Ambil besaran PTKP dari `ptkp_categories`
4. Hitung pajak: `pajak = (penghasilan_kotor - PTKP) x tarif_progresif`
5. Simpan detail ke `payroll_item_tax_details` saat proses payroll

---

### 4. Komponen Gaji & Potongan (Ref Schema)

Tabel ini mengatur komponen gaji yang kena pajak atau tidak.

| Tabel | Fungsi | Kolom Penting |
|-------|--------|---------------|
| `salary_components` | Daftar komponen gaji (potongan, tunjangan, dll) | `code`, `name`, `is_taxable`, `type` |
| `salary_component_categories` | Kategori komponen (tunangan, potongan, dsbl) | `code`, `name` |
| `salary_component_rules` | Aturan perhitungan komponan | `component_id`, `rule_type`, `value` |

**Contoh:** Komponen seperti *gaji pokok*, *tunjangan masakan*, *lembur* mungkin memiliki status `is_taxable = true/false` yang menentukan apakah komponen tersebut ikut dihitung pajak atau tidak.

---

## API Endpoints yang Perlu Dibangun

Berikut endpoint yang perlu dibuat untuk mengelola BPPJS dan pengaturan pajak:

### A. BPJS Endpoints

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/bpjs/health-rates` | List tarif BPJS Kesehatan |
| `GET` | `/api/bpjs/labor-rates` | List tarif BPJS Tenaga Kerja |
| `GET` | `/api/bpjs/program-types` | List tipe program BPJS TK |

### B. Pajak Endpoints

| Method | Path | Deskripsi |
|--------|------|-----------|
| `GET` | `/api/pajak/progressive-rates` | List tarif pajak progresif |
| `GET` | `/api/pajak/ptkp-categories` | List kategori PTKP |
| `GET` | `/api/pajak/ter-rates` | List tarif tunjangan/insentif |
| `GET` | `/api/pajak/employee-profiles/{id}` | Ambil profil pajak karyawan |

### C. Payroll Integration Endpoints

| Method | Path | Deskripsi |
|--------|------|-----------|
| `POST` | `/api/payroll/calculate-tax` | Hitung pemotongan pajak untuk payroll periode |
| `GET` | `/api/payroll/employee-tax-profile/{id_employee}` | Ambil profil pajak karyawan untuk slip gaji |

---

## Alur Implementasi

### Step 1: Konfigurasi Data Referensi (Seed Data)
1. Populate tabel di schema `ref`:
   - `bpjs_health_rates` - tarif terbaru menurut BPJS
   - `bpjs_labor_rates` - tarif BPJS TK
   - `progressive_tax_rates` - bracket pajak menurut PPh 21
   - `ptkp_categories` - kategori PTKP (1, 2, dll)
   - `salary_components` - komponen yang kena/pakai pajak

### Step 2: Buat Handler API
1. Buat `internal/bppjs/handler.go` - endpoint BPJS
2. Buat `internal/pajak/handler.go` - endpoint pajak
3. Buat `internal/payroll/handler.go` - integrasi perhitungan pajak karyawan

### Step 4: Tambahkan Kolom ke Employee
1. Tambah kolom `ptkp_category_id` ke tabel `employees` atau tabel terkait jika belum ada
2. Atur default value sesuai status kepemilikan keluarga/kahwin karyawan

### Step 5: Integrasi ke Payroll
1. Saat generate slip gaji, query profil pajak karyawan dari `employee_tax_profiles`
2. Ambil tarif progresif dari `progressive_tax_rates`
3. Hitung jumlah pemotongan pajak
4. Masukkan detail ke `payroll_item_tax_details`

---

## Risiko & Catatan

| Risk | Mitigasi |
|------|----------|
| **Peraturan BPJS/Pajak berubah rutin** | Buat konfigurasi tabel referensi bisa di-update tanpa code change, atau tambah kolom `effective_date`/`valid_until` |
| **PTKP categories tidak sesuai** | Sesuaikan dengan Peraturan Pemerintah terkait PTKP tahunannya |
| **Double counting pajak** | Pastikan komponen gaji yang `is_taxable = true` hanya dihitung sekali di payroll run |
| **Tabel di schema berbeda** | Perhatikan nama schema (`ref`, `payroll`, `master`) saat query - query cross-schema butuh nama schema prefix |
| **BPJS rates berbeda per perusahaan** | Tabel `bpjs_*` di schema `ref` bersifat global, sesuaikan dengan perjanjian perusahaan jika perlu |

---

## Ringkasan

- **Total tabel terkait:** ~40+ tabel di schema `ref`, `payroll`, `master`
- **Fokus Utama:** `bpjs_health_rates`, `bpjs_labor_rates`, `progressive_tax_rates`, `ptkp_categories`, `employee_tax_profiles`, `payroll_item_tax_details`
- **Schema:** Data tersebar di 4 schema (`ref`, `payroll`, `master`, `authorize`)
- **API dibutuhkan:** ~10 endpoint baru untuk BPPJS & pengaturan pajak
- **Integrasi:** Harus terkoneksi dengan sistem payroll/absensi yang sudah ada

---

**Catatan Penting:** Database `hris_v2` sudah menyediakan struktur tabel untuk BPPJS dan pengaturan pajak secara menyeluruh. Struktur yang ada di schema `ref` (tarif dan kategori) dan schema `payroll` (profil karyawan dan detail pemotongan) cukup complete untuk mengimplementasi fitur payroll dan pengaturan pajak. Prioritas awal adalah seed data referensi (`ref` schema) dan penambahan kolom `ptkp_category_id` ke tabel karyawan jika belum ada.