# ERD `hris`

Dibangkitkan dari dump PostgreSQL 18 tanggal 24 Agustus 2026 (struktur saja, tanpa data). 281 tabel, 181 foreign key yang dideklarasikan, 81 relasi tebakan.

- Garis `--` (solid) = foreign key yang dideklarasikan di database.
- Garis `..` (putus-putus) = relasi **tebakan** dari nama kolom (`id_x`, `x_id`, `nip`). Tidak ada constraint-nya; verifikasi dulu.
- Tabel dari skema lain yang dirujuk ditampilkan ringkas (hanya kolom yang dirujuk).
- Diagram dipecah per skema karena satu diagram berisi seluruh tabel tidak terbaca.

## Daftar isi

- [authorize](#skema-authorize) — 16 tabel · setting system global
- [datainduk](#skema-datainduk) — 41 tabel · saving for personal identity
- [jabatanpangkat](#skema-jabatanpangkat) — 4 tabel
- [layanan](#skema-layanan) — 19 tabel
- [letters](#skema-letters) — 33 tabel
- [master](#skema-master) — 68 tabel · saving for reference of master
- [pojok_aparatur](#skema-pojok-aparatur) — 28 tabel
- [portal](#skema-portal) — 12 tabel
- [public](#skema-public) — 10 tabel · standard public schema
- [sitibel](#skema-sitibel) — 50 tabel

## Skema authorize

_setting system global_

```mermaid
erDiagram
  authorize__menus {
    bigint id PK
    varchar name
    integer order
    varchar uri
    integer parent_id
    integer application_id
    bool active
    varchar permission
    varchar icon
  }
  authorize__model_has_permissions {
    bigint permission_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  authorize__model_has_roles {
    bigint role_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  authorize__password_resets {
    varchar email
    varchar token
    timestamp_without_time_zone created_at
  }
  authorize__permissions {
    bigint id PK
    varchar name
    varchar guard_name
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  authorize__role {
    bigint id PK
    varchar role_name
    bool superadmin
    varchar description
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    time_without_time_zone updatedtime
    integer app "1: SIAKANG; 2: Portal; 3: Layanan"
  }
  authorize__role_has_permissions {
    bigint permission_id PK, FK
    bigint role_id PK, FK
  }
  authorize__role_item {
    integer id PK
    bigint role_id PK
    bigint assignment_id
    integer value
    varchar key
    integer header
    integer level
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    time_without_time_zone updatedtime
  }
  authorize__roles {
    bigint id PK
    varchar name
    varchar guard_name
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  authorize__tbl_aplikasi {
    integer id_aplikasi PK
    varchar nama
    text deskripsi
  }
  authorize__tbl_group_menu {
    integer id_group_menu PK
    integer id_user_group
    integer id_menu FK
  }
  authorize__tbl_menu {
    integer id_menu PK
    varchar namamenu
    text deskripsi
    integer urutan
    varchar linkaction
    integer id_parent
    integer id_aplikasi
    integer aktif
  }
  authorize__tbl_non_aktif {
    integer id PK
    varchar no_sk
    date tgl_sk
    varchar nip FK
    date tmt
    bigint jenis
    bigint pejabat
    varchar alamat_jalan
    char alamat_rt
    char alamat_rw
    char alamat_telp
    char id_provinsi FK
    char id_kabupaten
    char id_kecamatan
    char id_desa
    char kode_pos
    text keterangan
    bigint flag
  }
  authorize__tbl_user {
    integer id_user PK
    varchar username
    bigint id_user_group
    varchar passwd
    varchar email
    integer status
    varchar id_identitas
    timestamp date_added
    timestamp date_updated
    varchar last_login_ip
    timestamp last_login_date
  }
  authorize__tbl_user_group {
    integer id_user_group PK
    varchar nama_group
    text deskripsi_group
  }
  authorize__users {
    bigint id PK
    varchar username
    varchar fullname
    varchar email UK
    timestamp_without_time_zone email_verified_at
    varchar password
    varchar remember_token
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
    integer id_user_group
    varchar nip FK
    integer status
    integer role_id
    text face_recognition
  }
  datainduk__d_identitas {
    varchar nip PK
  }
  master__mst_provinsi {
    char id PK
  }
  authorize__permissions ||--o{ authorize__model_has_permissions : "permission_id"
  authorize__roles ||--o{ authorize__model_has_roles : "role_id"
  authorize__permissions ||--o{ authorize__role_has_permissions : "permission_id"
  authorize__roles ||--o{ authorize__role_has_permissions : "role_id"
  authorize__menus |o..o{ authorize__tbl_group_menu : "id_menu (tebakan)"
  datainduk__d_identitas ||..o{ authorize__tbl_non_aktif : "nip (tebakan)"
  master__mst_provinsi |o..o{ authorize__tbl_non_aktif : "id_provinsi (tebakan)"
  datainduk__d_identitas |o..o{ authorize__users : "nip (tebakan)"
```

## Skema datainduk

_saving for personal identity_

```mermaid
erDiagram
  datainduk__d_cpns {
    varchar nip PK, FK
    varchar nota_bakn
    date tgl_nota_bakn
    bigint id_pejabat_pengangkat
    varchar no_sk_cpns
    date tgl_sk_cpns
    date tmt_cpns PK
    bigint id_golongan_ruang FK
    bigint lat_pra_jab
    bigint tahun_pra_jab
    date tmt_l_gas
    bigint tahun_masa_kerja
    bigint bulan_masa_kerja
    varchar ktpu
    float8 gaji_pokok
    varchar no_sttpp
    date tgl_sttpp
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__d_dokumen_pegawai {
    bigint id PK
    varchar nip FK
    integer id_jenis_dokumen
    varchar file_path
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__d_gaji_berkala_terakhir {
    varchar nip PK, FK
    varchar id_pejabat_penetap
    varchar no_srt_pemberitahuan
    date tgl_srt_pemberitahuan
    date tmt_kenaikan_gaji
    float8 gaji_pokok_terakhir
    bigint masa_kerja_tahun
    bigint masa_kerja_bulan
    bigint id_kantor_bayar
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__d_identitas {
    varchar nip PK
    varchar nama
    varchar gelar_depan
    varchar gelar_belakang
    varchar tempat_lahir
    date tgl_lahir
    bigint id_jenis_kelamin
    bigint id_agama PK
    bigint id_status_pegawai
    varchar id_jenis_pegawai
    varchar id_kedudukan_pegawai
    bigint id_status_perkawinan
    bigint id_suku FK
    bigint id_golongan_darah
    varchar alamat_jalan
    varchar alamat_rt
    varchar alamat_rw
    varchar alamat_telp
    varchar no_hp
    char id_provinsi FK
    char id_kabupaten
    char id_kecamatan
    char id_desa
    varchar kode_pos
    varchar no_kartu_pegawai
    varchar no_askes
    varchar no_taspen
    varchar no_karis_su
    varchar npwp
    varchar no_penduduk
    varchar file_foto
    varchar niplama
    bigint jml_anak
    varchar no_asuransi
    varchar no_tabungan
    varchar no_tabungan_lain
    varchar handphone
    varchar email
    integer status_rumah
    integer flag
    integer stat_non_aktif PK
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    text keterangan
  }
  datainduk__d_jabatan_akhir {
    varchar nip PK, FK
    bigint id_pejabat_penetap_jabatan
    varchar no_sk_jabatan
    date tgl_sk_jabatan
    char id_jenis_jabatan
    varchar id_jabatan FK
    bigint id_eselon PK
    date tmt_jabatan
    bigint status_sumpah_jabatan
    varchar nama_jabatan
    varchar id_instansi
    date tmt_eselon
    varchar id_jenis_guru
    varchar id_instansi_induk
    varchar id_unit_kerja FK
    varchar unk
    varchar sat
    integer flag
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    bigint id_mst_jabatan
    text keterangan
    text upload_sk
    varchar nama
  }
  datainduk__d_jabatan_fungsional {
    bigint id_jafun PK
    varchar nip FK
    integer id_mst_jabatan
    varchar id_unit_kerja FK
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    integer deleted
  }
  datainduk__d_mutasi {
    bigint id PK
    varchar nip FK
    varchar id_unit_kerja FK
    varchar no_srt
    date tgl_srt
    varchar alasan_mutasi
    char status
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
  }
  datainduk__d_pangkat_terakhir {
    varchar nip PK, FK
    bigint id_stlud
    varchar no_stlud
    date tgl_stlud
    varchar nota_bakn
    date tgl_nota_bakn
    float8 angka_kredit
    bigint id_pejabat_penetap_pangkat
    varchar no_sk_pangkat
    date tgl_sk_pangkat
    date tmt_pangkat
    bigint id_golongan_ruang PK, FK
    bigint id_jenis_naik_pangkat
    bigint masa_kerja_tahun
    numeric gaji_pokok
    bigint masa_kerja_bulan
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    varchar id_kantor_bayar
  }
  datainduk__d_pns {
    varchar nip PK, FK
    bigint id_pejabat_penetap
    varchar no_sk_pns
    date tgl_sk_pns
    date tmt_pns
    bigint id_golongan_ruang FK
    bigint kjpns
    integer tahun_masa_kerja
    integer bulan_masa_kerja
    float8 gaji_pokok
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    date tgl_mulai_kontrak
    date tgl_selesai_kontrak
    varchar id_unit_kerja FK
    bigint id_jabatan FK
    text keterangan
    varchar id_penandatangan FK
    varchar id_wakil_penandatangan FK
  }
  datainduk__d_potongan_tunjangan {
    bigint id PK
    varchar nip FK
    bigint value
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    integer komponen_gaji_id FK
  }
  datainduk__d_tugas_tambahan {
    integer id PK
    integer createdby
    timestamp_without_time_zone createddate
    integer updatedby
    timestamp_without_time_zone updateddate
    integer status "0 : Active; 1 : inactive"
    varchar nip FK
    integer r_jabatan_id
    varchar id_unit_kerja FK
    varchar jabatan "1 : Sub-Koordinator; 2 : Staff"
    date tmt_awal
    date tmt_akhir
    varchar id_unit_kerja_opd
    varchar no_sk
    date tgl_sk
  }
  datainduk__r_anak {
    integer id_anak PK
    varchar nip FK
    varchar nama_anak
    varchar tempat_lahir
    date tgl_lahir
    integer id_jenis_kelamin
    integer hubungan_keluarga
    integer status_tunjangan
    char id_tingkat_pendidikan
    bigint id_pekerjaan
    integer status
    varchar no_surat
    date tgl_surat
    varchar keterangan
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_ayah {
    integer id_ayah PK
    varchar nip FK
    varchar nama_ayah
    varchar tempat_lahir
    date tgl_lahir
    varchar id_pekerjaan
    varchar alamat_jalan
    char alamat_rt
    char alamat_rw
    varchar alamat_telp
    varchar kota
    float8 kode_pos
    integer status
    varchar handphone
    integer posisi
    varchar no_surat
    date tgl_surat
    varchar keterangan
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
  }
  datainduk__r_bahasa {
    integer id PK
    varchar nip FK
    varchar nama_bahasa
    char kemampuan_bahasa
    char jenis_bahasa
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_cuti {
    integer id PK
    varchar nip FK
    varchar id_jenis_cuti
    varchar no_sk_cuti
    date tgl_sk_cuti
    date tgl_mulai
    date tgl_akhir
    bigint id_pejabat_penetap
    text deskripsi_cuti
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_diklat {
    integer id PK
    varchar nip FK
    varchar id_jenis_diklat
    varchar id_diklat
    varchar nama_diklat
    varchar tempat
    varchar penyelenggara
    varchar angkatan
    date tgl_mulai
    date tgl_selesai
    varchar jam
    varchar no_sttpp
    date tgl_sttpp
    varchar negara
    varchar tahun
    varchar kedudukan
    varchar topik
    integer isakhir
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_diklat_fungsional {
    integer id PK
    varchar nip FK
    varchar id_jenis_diklat
    varchar id_diklat FK
    varchar penyelenggara
    varchar tempat
    char angkatan
    date tgl_mulai
    date tgl_selesai
    char jam
    varchar no_sttpp
    date tgl_sttpp
    bigint isakhir
  }
  datainduk__r_diklat_lain {
    bigint id PK
    varchar nip FK
    varchar id_diklat FK
    varchar tempat
    varchar penyelenggara
    char angkatan
    date tgl_mulai
    date tgl_selesai
    char jam "00:00:00"
    varchar no_sttpp
    date tgl_sttpp
    char tahun
    varchar kedudukan
    integer isakhir
  }
  datainduk__r_diklat_struktural {
    integer id PK
    varchar nip FK
    varchar id_jenis_diklat
    varchar id_diklat FK
    varchar penyelenggara
    varchar tempat
    char angkatan
    date tgl_mulai
    date tgl_selesai
    char jam "00:00:00"
    varchar no_sttpp
    date tgl_sttpp
    bigint isakhir
  }
  datainduk__r_diklat_teknik {
    integer id PK
    varchar nip FK
    varchar id_jenis_diklat
    varchar id_diklat FK
    varchar tempat
    varchar penyelenggara
    char angkatan
    date tgl_mulai
    date tgl_selesai
    char jam "00:00:00"
    varchar no_sttpp
    date tgl_sttpp
    char tahun
    integer isakhir
  }
  datainduk__r_dppp {
    integer id PK
    varchar nip FK
    varchar penilai
    varchar atasan
    float8 tahun_penilaian
    float8 nilai_kesetiaan
    float8 nilai_prestasi
    float8 nilai_tanggung_jawab
    float8 nilai_ketaatan
    float8 nilai_kejujuran
    float8 nilai_kerja_sama
    float8 nilai_prakarsa
    float8 nilai_kepemimpinan
    float8 nilai_total
    float8 nilai_rata_rata
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_gaji_berkala {
    integer id PK
    varchar nip FK
    varchar no_srt_pemberitahuan
    date tgl_srt_pemberitahuan
    date tmt_kenaikan_gaji
    float8 gaji_pokok_terakhir
    bigint id_kantor_bayar
    bigint masa_kerja_tahun
    bigint masa_kerja_bulan
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    bool is_status "1 : aktif ; 0: tidak aktif"
  }
  datainduk__r_hukuman {
    integer id PK
    varchar nip FK
    bigint tingkat_hukuman
    bigint id_jenis_hukuman
    bigint id_pejabat_penetap
    varchar no_sk
    date tgl_sk
    date tgl_mulai
    date tgl_akhir
    text sangsi
    text deskripsi_hukuman
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_ibu {
    integer id_ibu PK
    varchar nip FK
    varchar nama_ibu
    varchar tempat_lahir
    date tgl_lahir
    varchar id_pekerjaan
    varchar alamat_jalan
    char alamat_rt
    char alamat_rw
    varchar alamat_telp
    varchar kota
    float8 kode_pos
    integer status
    varchar handphone
    integer posisi
    varchar no_surat
    varchar tgl_surat
    varchar keterangan
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_istri {
    integer id_istri PK
    varchar nip FK
    varchar nama_istri
    varchar tempat_lahir
    date tgl_lahir
    char id_tingkat_pendidikan
    date tgl_nikah
    char status_tunjangan
    bigint id_pekerjaan
    integer status
    varchar no_telp
    varchar no_surat
    date tgl_surat
    varchar keterangan
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    integer istri_ke
  }
  datainduk__r_jabatan {
    integer id PK
    varchar nip FK
    integer id_jenis_jabatan
    varchar id_pejabat_penetap_jabatan
    varchar no_sk_jabatan
    date tgl_sk_jabatan
    bigint id_eselon
    date tmt_jabatan
    varchar nama_jabatan
    varchar nama_unit_kerja
    varchar nama_instansi
    varchar id_jenis_guru
    integer id_master_jabatan
    text keterangan "plt/kepsek/kepala puskesmas"
    bool is_status "1 : aktif ; 0: tidak aktif"
    varchar id_jabatan
    varchar id_unit_kerja FK
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    varchar upload_sk
  }
  datainduk__r_keluarga {
    integer id PK
    varchar nip FK
    integer id_hubungan_keluarga
    varchar nama_keluarga
    varchar tempat_lahir
    date tgl_lahir
    date tgl_kawin
    integer id_jenis_kelamin
    varchar tingkat_pendidikan
    integer status_tunjangan
    varchar id_pekerjaan
    varchar alamat_1
    varchar alamat_2
    varchar alamat_3
    varchar alamat_4
    varchar nipismi
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_kursus {
    integer id PK
    varchar nip FK
    varchar penyelenggara
    varchar tempat
    char angkatan
    date tgl_mulai
    date tgl_selesai
    char jam "00:00:00"
    varchar no_sttpp
    varchar nama_diklat
    char tahun
    date tgl_sttpp
  }
  datainduk__r_non_gaji_berkala {
    bigint id PK
    varchar nip FK
    varchar no_srt_pemberitahuan
    date tgl_srt_pemberitahuan
    date tmt_kenaikan_gaji
    float8 gaji_pokok_terakhir
    varchar id_kantor_bayar
    bigint masa_kerja_tahun
    bigint masa_kerja_bulan
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
  }
  datainduk__r_organisasi {
    integer id PK
    varchar nip FK
    integer id_jenis_organisasi
    varchar nama_organisasi
    varchar jabatan_organisasi
    date tgl_mulai
    date tgl_selesai
    varchar nama_pimpinan
    varchar tempat
  }
  datainduk__r_pangkat {
    integer id PK
    varchar nip FK
    bigint id_jenis
    varchar id_pejabat_penetap
    varchar no_sk_pangkat
    date tgl_sk_pangkat
    bigint id_golongan_ruang FK
    date tmt_pangkat
    varchar id_jenis_naik_pangkat
    varchar tahun_kerja
    varchar bulan_kerja
    float8 gaji
    varchar id_kantor_bayar
    float8 angka_kredit
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    bool is_status "1 : aktif ; 0: tidak aktif"
  }
  datainduk__r_pangkat_update {
    integer id PK
    varchar nip FK
    bigint id_jenis
    varchar id_pejabat_penetap
    varchar no_sk_pangkat
    date tgl_sk_pangkat
    bigint id_golongan_ruang FK
    date tmt_pangkat
    varchar id_jenis_naik_pangkat
    varchar tahun_kerja
    varchar bulan_kerja
    float8 gaji
    varchar id_kantor_bayar
    float8 angka_kredit
  }
  datainduk__r_pendidikan_umum {
    integer id PK
    varchar nip FK
    varchar id_tingkat_pendidikan
    varchar id_fakultas
    varchar id_jurusan_pendidikan FK
    varchar nama_jurusan
    varchar nama_sekolah
    varchar tempat_sekolah
    varchar nama_kepala_sekolah
    varchar no_sttb
    date tgl_sttb
    varchar nama_pendidikan_umum
    integer isakhir
    bigint flag
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
    varchar file_ijazah
  }
  datainduk__r_pengajuan_cuti {
    bigint id PK
    varchar nip FK
    varchar id_jenis_cuti
    integer id_sub_jenis_cuti4 FK
    integer id_cuti_sakit FK
    integer id_cuti_besar FK
    integer id_cuti_penting FK
    integer id_cuti_negara
    varchar periode
    timestamp tgl_pengajuan
    bool is_cuti_mundur
    bool is_luar_negeri
    date tmt_mulai
    date tmt_selesai
    integer lama_cuti
    text alamat
    text keterangan
    bigint id_mst_persetujuan_cuti
    bigint id_pejabat_penetap
    text no_sk_cuti
    date tgl_sk_cuti
    text catatan
    text is_path_surat_cuti
    text is_path_lampiran
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_sertifikat {
    integer id_sertifikat PK
    varchar nip FK
    varchar nama_sertifikat
    varchar no_sertifikat
    date tgl_sertifikat
    varchar tempat
    varchar panitia
    varchar file
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_tanda_jasa {
    integer id PK
    varchar nip FK
    varchar id_jenis_jasa
    varchar nama_jasa
    varchar asal_perolehan
    varchar nomor
    date tgl_sk
    varchar tingkat
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__r_training {
    integer id PK
    varchar nip FK
    varchar penyelenggara
    varchar tempat
    char angkatan
    date tgl_mulai
    date tgl_selesai
    char jam "00:00:00"
    varchar no_sttpp
    varchar nama_diklat
    char tahun
    date tgl_sttpp
    varchar negara
  }
  datainduk__r_tugas_luar {
    integer id PK
    varchar nip FK
    varchar id_pejabat_penetap FK
    varchar no_sk
    date tgl_sk
    date tgl_mulai
    date tgl_selesai
    varchar nama_negara
    text tujuan
  }
  datainduk__skumptk {
    integer id PK
    varchar nip FK
    date tanggal_persetujuan
    integer status_pengajuan
    varchar pejabat_approval
    integer deleted
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
  }
  datainduk__t_keahlian {
    integer id PK
    varchar nip FK
    varchar nama_keahlian
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  datainduk__tbl_non_aktif {
    integer id PK
    varchar no_sk
    date tgl_sk
    varchar nip FK
    date tmt
    bigint jenis
    bigint pejabat
    varchar alamat_jalan
    char alamat_rt
    char alamat_rw
    char alamat_telp
    char id_provinsi FK
    char id_kabupaten
    char id_kecamatan
    char id_desa
    char kode_pos
    text keterangan
    bigint flag
  }
  master__mst_unit_kerja_old {
    varchar id_unit_kerja
  }
  master__mst_jabatan {
    integer id PK
    varchar nip
  }
  master__mst_pejabat_penetap {
    varchar id_pejabat_penetap PK
    varchar nip
  }
  master__mst_subjenis_cuti {
    integer id PK
  }
  master__mst_detail_cuti_sakit {
    bigint id PK
  }
  master__mst_detail_cuti_besar {
    bigint id PK
  }
  master__mst_detail_cuti_penting {
    bigint id PK
  }
  sitibel__action_history_izin_seleksi_ibel {
    varchar nip
  }
  sitibel__action_history_izin_seleksi_tubel {
    varchar nip
  }
  sitibel__action_history_pemberhentian_jabatan {
    varchar nip
  }
  sitibel__action_history_pengangkatan_jabatan {
    varchar nip
  }
  sitibel__action_history_permohonan_ibel {
    varchar nip
  }
  sitibel__action_history_permohonan_skb {
    varchar nip
  }
  sitibel__action_history_permohonan_tubel {
    varchar nip
  }
  sitibel__action_history_perpanjangan_tubel {
    varchar nip
  }
  sitibel__action_history_pindah_jurusan_ibel {
    varchar nip
  }
  authorize__tbl_non_aktif {
    varchar nip
  }
  authorize__users {
    varchar nip
  }
  master__mst_golongan_ruang {
    integer id PK
  }
  master__mst_suku {
    integer id PK
  }
  master__mst_provinsi {
    char id PK
  }
  master__mst_unit_kerja {
    integer id PK
  }
  master__mst_komponen_gaji {
    bigint id PK
  }
  master__mst_jurusan_pendidikan {
    integer id PK
  }
  jabatanpangkat__uji_kompetensi {
    varchar nip
  }
  layanan__attendance {
    varchar nip
  }
  layanan__attendance_shift {
    varchar nip
  }
  layanan__leave {
    varchar nip
  }
  layanan__pegawai_mutasi_masuk {
    varchar nip
  }
  layanan__pelayanan_detail {
    varchar nip
  }
  layanan__pelayanan_r_keluarga {
    varchar nip
  }
  letters__leave {
    varchar nip
  }
  master__mst_jabatan_unitkerja {
    varchar nip
  }
  portal__users {
    varchar nip
  }
  sitibel__izin_seleksi_ibel {
    varchar nip
  }
  sitibel__izin_seleksi_tubel {
    varchar nip
  }
  sitibel__permohonan_skb {
    varchar nip
  }
  sitibel__penandatangan {
    varchar nip
  }
  master__mst_unit_kerja_old |o--o{ datainduk__d_mutasi : "id_unit_kerja"
  master__mst_jabatan |o--o{ datainduk__d_pns : "id_jabatan"
  master__mst_pejabat_penetap |o--o{ datainduk__d_pns : "id_penandatangan"
  master__mst_unit_kerja_old |o--o{ datainduk__d_pns : "id_unit_kerja"
  master__mst_pejabat_penetap |o--o{ datainduk__d_pns : "id_wakil_penandatangan"
  datainduk__d_identitas ||--o{ datainduk__d_cpns : "nip"
  datainduk__d_identitas |o--o{ datainduk__d_dokumen_pegawai : "nip"
  datainduk__d_identitas ||--o| datainduk__d_gaji_berkala_terakhir : "nip"
  datainduk__d_identitas ||--o{ datainduk__d_jabatan_akhir : "nip"
  datainduk__d_identitas ||--o{ datainduk__d_jabatan_fungsional : "nip"
  datainduk__d_identitas |o--o{ datainduk__d_mutasi : "nip"
  datainduk__d_identitas ||--o{ datainduk__d_pangkat_terakhir : "nip"
  datainduk__d_identitas ||--o| datainduk__d_pns : "nip"
  datainduk__d_identitas ||--o{ datainduk__d_potongan_tunjangan : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_anak : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_ayah : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_bahasa : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_cuti : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_diklat_fungsional : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_diklat : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_diklat_lain : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_diklat_struktural : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_diklat_teknik : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_dppp : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_gaji_berkala : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_hukuman : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_ibu : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_istri : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_jabatan : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_keluarga : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_kursus : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_non_gaji_berkala : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_organisasi : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_pangkat : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_pangkat_update : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_pendidikan_umum : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_sertifikat : "nip"
  datainduk__d_identitas |o--o{ datainduk__r_tanda_jasa : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_training : "nip"
  datainduk__d_identitas ||--o{ datainduk__r_tugas_luar : "nip"
  datainduk__d_identitas |o--o{ datainduk__t_keahlian : "nip"
  datainduk__d_identitas ||--o{ datainduk__tbl_non_aktif : "nip"
  master__mst_subjenis_cuti ||--o{ datainduk__r_pengajuan_cuti : "id_sub_jenis_cuti4"
  master__mst_detail_cuti_sakit |o--o{ datainduk__r_pengajuan_cuti : "id_cuti_sakit"
  master__mst_detail_cuti_besar |o--o{ datainduk__r_pengajuan_cuti : "id_cuti_besar"
  master__mst_detail_cuti_penting |o--o{ datainduk__r_pengajuan_cuti : "id_cuti_penting"
  datainduk__d_identitas ||--o{ datainduk__r_pengajuan_cuti : "nip"
  master__mst_pejabat_penetap ||--o{ datainduk__r_tugas_luar : "id_pejabat_penetap"
  datainduk__d_identitas ||--o{ sitibel__action_history_izin_seleksi_ibel : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_izin_seleksi_tubel : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_pemberhentian_jabatan : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_pengangkatan_jabatan : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_permohonan_ibel : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_permohonan_skb : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_permohonan_tubel : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_perpanjangan_tubel : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_pindah_jurusan_ibel : "nip"
  datainduk__d_identitas ||..o{ authorize__tbl_non_aktif : "nip (tebakan)"
  datainduk__d_identitas |o..o{ authorize__users : "nip (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__d_cpns : "id_golongan_ruang (tebakan)"
  master__mst_suku |o..o{ datainduk__d_identitas : "id_suku (tebakan)"
  master__mst_provinsi |o..o{ datainduk__d_identitas : "id_provinsi (tebakan)"
  master__mst_jabatan |o..o{ datainduk__d_jabatan_akhir : "id_jabatan (tebakan)"
  master__mst_unit_kerja |o..o{ datainduk__d_jabatan_akhir : "id_unit_kerja (tebakan)"
  master__mst_unit_kerja ||..o{ datainduk__d_jabatan_fungsional : "id_unit_kerja (tebakan)"
  master__mst_golongan_ruang ||..o{ datainduk__d_pangkat_terakhir : "id_golongan_ruang (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__d_pns : "id_golongan_ruang (tebakan)"
  master__mst_komponen_gaji ||..o{ datainduk__d_potongan_tunjangan : "komponen_gaji_id (tebakan)"
  datainduk__d_identitas |o..o{ datainduk__d_tugas_tambahan : "nip (tebakan)"
  master__mst_unit_kerja |o..o{ datainduk__d_tugas_tambahan : "id_unit_kerja (tebakan)"
  datainduk__r_diklat |o..o{ datainduk__r_diklat_fungsional : "id_diklat (tebakan)"
  datainduk__r_diklat ||..o{ datainduk__r_diklat_lain : "id_diklat (tebakan)"
  datainduk__r_diklat ||..o{ datainduk__r_diklat_struktural : "id_diklat (tebakan)"
  datainduk__r_diklat ||..o{ datainduk__r_diklat_teknik : "id_diklat (tebakan)"
  master__mst_unit_kerja |o..o{ datainduk__r_jabatan : "id_unit_kerja (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__r_pangkat : "id_golongan_ruang (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__r_pangkat_update : "id_golongan_ruang (tebakan)"
  master__mst_jurusan_pendidikan |o..o{ datainduk__r_pendidikan_umum : "id_jurusan_pendidikan (tebakan)"
  datainduk__d_identitas ||..o{ datainduk__skumptk : "nip (tebakan)"
  master__mst_provinsi |o..o{ datainduk__tbl_non_aktif : "id_provinsi (tebakan)"
  datainduk__d_identitas ||..o{ jabatanpangkat__uji_kompetensi : "nip (tebakan)"
  datainduk__d_identitas |o..o{ master__mst_jabatan : "nip (tebakan)"
  datainduk__d_identitas |o..o{ master__mst_pejabat_penetap : "nip (tebakan)"
  datainduk__d_identitas |o..o{ layanan__attendance : "nip (tebakan)"
  datainduk__d_identitas ||..o{ layanan__attendance_shift : "nip (tebakan)"
  datainduk__d_identitas |o..o{ layanan__leave : "nip (tebakan)"
  datainduk__d_identitas |o..o{ layanan__pegawai_mutasi_masuk : "nip (tebakan)"
  datainduk__d_identitas ||..o{ layanan__pelayanan_detail : "nip (tebakan)"
  datainduk__d_identitas |o..o{ layanan__pelayanan_r_keluarga : "nip (tebakan)"
  datainduk__d_identitas |o..o{ letters__leave : "nip (tebakan)"
  datainduk__d_identitas |o..o{ master__mst_jabatan_unitkerja : "nip (tebakan)"
  datainduk__d_identitas ||..o| portal__users : "nip (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__izin_seleksi_ibel : "nip (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__izin_seleksi_tubel : "nip (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__permohonan_skb : "nip (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__penandatangan : "nip (tebakan)"
```

## Skema jabatanpangkat

```mermaid
erDiagram
  jabatanpangkat__abk_fungsional {
    integer id
    integer id_instansi
    varchar id_unit_kerja FK
    varchar id_jabatan_fungsional
    integer kelas_jabatan
    integer abk
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    varchar id_jenis_guru
    integer id_mst_jabatan
  }
  jabatanpangkat__abk_umum {
    integer id
    integer id_instansi
    varchar id_unit_kerja FK
    integer id_jabatan_umum FK
    integer kelas_jabatan
    integer abk
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    varchar unk
    integer id_mst_jabatan
  }
  jabatanpangkat__kualifikasi_struktural {
    integer id PK
    varchar id_unit_kerja FK
    varchar id_eselon
    varchar id_tingkat_pendidikan
    varchar note
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
  }
  jabatanpangkat__uji_kompetensi {
    integer id
    varchar nip FK
    date tgl
    varchar tempat
    text keterangan
    text upload_dokumen
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer kelas_jabatan
    integer kompetensi_teknis
    integer kompetensi_manajerial
    integer kompetensi_sosial_kultural
  }
  master__mst_unit_kerja {
    integer id PK
  }
  master__mst_jabatan_umum {
    integer id PK
  }
  datainduk__d_identitas {
    varchar nip PK
  }
  master__mst_unit_kerja ||..o{ jabatanpangkat__abk_fungsional : "id_unit_kerja (tebakan)"
  master__mst_unit_kerja |o..o{ jabatanpangkat__abk_umum : "id_unit_kerja (tebakan)"
  master__mst_jabatan_umum |o..o{ jabatanpangkat__abk_umum : "id_jabatan_umum (tebakan)"
  master__mst_unit_kerja ||..o{ jabatanpangkat__kualifikasi_struktural : "id_unit_kerja (tebakan)"
  datainduk__d_identitas ||..o{ jabatanpangkat__uji_kompetensi : "nip (tebakan)"
```

## Skema layanan

```mermaid
erDiagram
  layanan__alasan_mutasi_masuk {
    integer id PK
    integer pelayanan_detail_id FK
    varchar alasan
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
  }
  layanan__attendance {
    integer id PK
    varchar nip FK
    timestamp_without_time_zone start_time
    timestamp_without_time_zone end_time
    integer createdby
    timestamp_without_time_zone createdtime
    timestamp_without_time_zone deleted_at
    timestamp_without_time_zone created_at
    timestamp updated_at
    integer updated_by
    varchar longitude
    varchar latitude
    integer updatedby
  }
  layanan__attendance_shift {
    integer id PK
    varchar nip FK
    timestamp_without_time_zone start_time
    timestamp_without_time_zone end_time
    integer office_time_id FK
    timestamp_without_time_zone created_at
    varchar created_by
    timestamp_without_time_zone updated_at
    varchar updated_by
    char is_deleted "1 : Deleted"
    timestamp_without_time_zone deleted_at
  }
  layanan__detail_ganti_sk_kp {
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer deleted "0 - No Delete, 1 - Deleted"
    integer id PK
    integer pelayanan_id FK
    varchar no_sk
    date tgl_sk
    varchar polsek_stlk
    date tgl_stlk
  }
  layanan__detail_ganti_sk_pengangkatan {
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer deleted "0 - No Delete, 1 - Deleted"
    integer id PK
    integer pelayanan_id FK
    varchar no_sk
    date tgl_sk
    varchar polsek_stlk
    date tgl_stlk
  }
  layanan__detail_mutasi_keluar {
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer deleted "0 - No Delete, 1 - Deleted"
    integer id PK
    integer pelayanan_id FK
    integer id_instansi_tujuan
    varchar unit_kerja_tujuan
    varchar lampiran
    varchar referensi_no_surat
  }
  layanan__detail_mutasi_masuk {
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer deleted "0 - No Delete, 1 - Deleted"
    integer id PK
    integer pelayanan_id FK
    integer id_instansi_tujuan
    varchar unit_kerja_tujuan
    varchar lampiran
  }
  layanan__leave {
    integer id PK
    date letter_date
    varchar nip FK
    integer position_id
    integer class_id
    integer unit_id
    integer leave_type
    date start_date
    date end_date
    varchar leave_reason
    varchar adress_leave
    varchar phone_leave
    varchar supervisor_nip
    integer supervisor_position_id
    varchar supervisor_response
    char supervisor_approval
    varchar functionary_nip
    integer functionary_position_id
    varchar functionary_response
    char functionary_approval
    char deleted
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    timestamp_without_time_zone deleted_at
    timestamp_without_time_zone created_at
    timestamp updated_at
  }
  layanan__pegawai_mutasi_keluar {
    integer id PK
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer deleted "0 - No Delete, 1 - Deleted"
    integer pelayanan_detail_id FK
    varchar jabatan
    varchar unit_kerja
  }
  layanan__pegawai_mutasi_masuk {
    integer id PK
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer deleted "0 - No Delete, 1 - Deleted"
    integer pelayanan_detail_id FK
    varchar nip FK
    varchar nama
    integer golongan_ruang_id FK
    varchar jabatan_lama
    varchar id_instansi_lama
    integer id_jenis_jabatan
    varchar id_jabatan FK
    varchar id_jenis_guru
    varchar id_unit_kerja FK
  }
  layanan__pelayanan {
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer id PK
    varchar id_unit_kerja FK
    varchar no_surat
    date tgl_surat
    varchar nip_pembuat
    integer id_instansi
    text keterangan
    varchar skumptk_no_sk
    date skumptk_tgl_sk
    varchar skumptk_pp_no_7
  }
  layanan__pelayanan_detail {
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer id PK
    integer pelayanan_id FK
    varchar nip FK
    integer ref_jenis_layanan_id
    integer ref_persyaratan_pelayanan_id
    text upload_file
    integer status_upload "0 - Belum, 1 - Berhasil"
    integer status_verifikasi "1 - Disetujui; 2 - Berkas Tidak Lengkap; 3 - Tidak Memenuhi Syarat"
    varchar keterangan
  }
  layanan__pelayanan_detail_upload {
    varchar upload_dokumen
    integer ref_persyaratan_pelayanan_id
    integer pelayanan_detail_id FK
    varchar nama_dokumen
    varchar format_file
    smallint id
  }
  layanan__pelayanan_r_keluarga {
    integer id
    varchar nip FK
    integer id_hubungan_keluarga
    varchar nama_keluarga
    varchar tempat_lahir
    date tgl_lahir
    date tgl_kawin
    integer id_jenis_kelamin
    varchar tingkat_pendidikan
    integer status_tunjangan
    varchar id_pekerjaan
    varchar alamat_1
    varchar alamat_2
    varchar alamat_3
    varchar alamat_4
    varchar nipismi
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer pelayanan_detail_id FK
  }
  layanan__ref_jenis_pelayanan {
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer id PK
    varchar nama_layanan
  }
  layanan__ref_persyaratan_pelayanan {
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer id PK
    integer ref_jenis_layanan_id
    varchar nama_dokumen "Tidak terpakai"
    varchar format_file "Tidak terpakai"
    integer id_jenis_dokumen
  }
  layanan__setting_layanan {
    integer id PK
    varchar atur_mpp
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
  }
  layanan__tembusan_pelayanan {
    integer id PK
    integer pelayanan_id FK
    varchar tembusan
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer deleted "0 - No Delete, 1 - Deleted"
  }
  layanan__tracking {
    integer id PK
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer pelayanan_id FK
    integer status "1 : Usulan; 2 : Disposisi; 3 : Verifikasi; 4 : Pengesahan"
    integer status_hasil "0 - Proses; 1 - Disetujui; 2 - Berkas Tidak Lengkap; 3 - Tidak Memenuhi Syarat"
    varchar keterangan
    timestamp_without_time_zone tanggal_status
    integer deleted
  }
  datainduk__d_identitas {
    varchar nip PK
  }
  master__mst_office_time {
    integer id PK
  }
  master__mst_golongan_ruang {
    integer id PK
  }
  master__mst_jabatan {
    integer id PK
  }
  master__mst_unit_kerja {
    integer id PK
  }
  layanan__pelayanan_detail ||..o{ layanan__alasan_mutasi_masuk : "pelayanan_detail_id (tebakan)"
  datainduk__d_identitas |o..o{ layanan__attendance : "nip (tebakan)"
  datainduk__d_identitas ||..o{ layanan__attendance_shift : "nip (tebakan)"
  master__mst_office_time ||..o{ layanan__attendance_shift : "office_time_id (tebakan)"
  layanan__pelayanan ||..o{ layanan__detail_ganti_sk_kp : "pelayanan_id (tebakan)"
  layanan__pelayanan ||..o{ layanan__detail_ganti_sk_pengangkatan : "pelayanan_id (tebakan)"
  layanan__pelayanan ||..o{ layanan__detail_mutasi_keluar : "pelayanan_id (tebakan)"
  layanan__pelayanan ||..o{ layanan__detail_mutasi_masuk : "pelayanan_id (tebakan)"
  datainduk__d_identitas |o..o{ layanan__leave : "nip (tebakan)"
  layanan__pelayanan_detail ||..o{ layanan__pegawai_mutasi_keluar : "pelayanan_detail_id (tebakan)"
  layanan__pelayanan_detail ||..o{ layanan__pegawai_mutasi_masuk : "pelayanan_detail_id (tebakan)"
  datainduk__d_identitas |o..o{ layanan__pegawai_mutasi_masuk : "nip (tebakan)"
  master__mst_golongan_ruang |o..o{ layanan__pegawai_mutasi_masuk : "golongan_ruang_id (tebakan)"
  master__mst_jabatan |o..o{ layanan__pegawai_mutasi_masuk : "id_jabatan (tebakan)"
  master__mst_unit_kerja |o..o{ layanan__pegawai_mutasi_masuk : "id_unit_kerja (tebakan)"
  master__mst_unit_kerja |o..o{ layanan__pelayanan : "id_unit_kerja (tebakan)"
  layanan__pelayanan ||..o{ layanan__pelayanan_detail : "pelayanan_id (tebakan)"
  datainduk__d_identitas ||..o{ layanan__pelayanan_detail : "nip (tebakan)"
  layanan__pelayanan_detail ||..o{ layanan__pelayanan_detail_upload : "pelayanan_detail_id (tebakan)"
  datainduk__d_identitas |o..o{ layanan__pelayanan_r_keluarga : "nip (tebakan)"
  layanan__pelayanan_detail ||..o{ layanan__pelayanan_r_keluarga : "pelayanan_detail_id (tebakan)"
  layanan__pelayanan ||..o{ layanan__tembusan_pelayanan : "pelayanan_id (tebakan)"
  layanan__pelayanan ||..o{ layanan__tracking : "pelayanan_id (tebakan)"
```

## Skema letters

```mermaid
erDiagram
  letters__agenda {
    integer id_agenda
    varchar kode_agenda
    varchar judul_kegiatan
    varchar tempat_kegiatan
    date tgl_awal
    date tgl_akhir
    time_without_time_zone waktu_mulai
    time_without_time_zone waktu_selesai
    varchar ringkasan_kegiatan
  }
  letters__agenda_detail {
    integer id_agenda_detail
    varchar kode_agenda_detail
    integer id_pegawai_detailaa
    varchar id_pegawai_detail
  }
  letters__almari_surat {
    integer id
    varchar nama_almari
    varchar nama_gedung
    varchar nama_ruang
    varchar nama_rak
    integer deleted
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer nama_unit
  }
  letters__bendahara_ppk {
    integer id_bendahara_ppk
    char tahun_anggaran_bendahara_ppk
    integer pegawai_bendahara_ppk
    varchar jabatan_bendahara_ppk
  }
  letters__ci_sessions {
    varchar id
    varchar ip_address
    bigint timestamp
    text data
  }
  letters__disposisi {
    integer id_disposisi
    varchar tindak_lanjut
    varchar arsipkan
    text catatan
    bigint surat_diteruskan
    float8 no_surat_d
    bigint pengirim
    integer status_disposisi
    date tgl_disposisi
    varchar disposisi_read
  }
  letters__groups {
    integer id
    varchar name
    varchar description
  }
  letters__jabatan {
    integer id_jabatan
    varchar nama_jabatan
    varchar kode_jabatan
    varchar level_jabatan
    varchar atasan_jabatan
  }
  letters__kabupaten {
    char id_kab
    char id_prov
    text nama
    integer id_jenis
  }
  letters__kategori_surat {
    integer id_kategori_surat
    varchar kode_kategori
    varchar nama_kategori_surat
    text uraian
  }
  letters__kegiatan {
    integer id_kegiatan
    char tahun_anggaran
    varchar nama_akun
    varchar kode_akun
    text nama_kegiatan
    integer pagu_utama
    integer rencana_pagu
    integer realisasi_pagu
    varchar tingkat_perjalanan
  }
  letters__leave {
    integer id
    integer reason_for_leave
    date letter_date
    varchar nip FK
    integer position_id
    integer class_id
    varchar unit_id
    integer leave_id
    date start_date
    date end_date
    varchar address_leave
    varchar phone_leave
    varchar supervisor_nip
    integer supervisor_position_id
    varchar supervisor_response
    char supervisor_approval
    varchar functionary_nip
    integer functionary_position_id
    varchar functionary_response
    char functionary_approval
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    text leave_reason
    integer remaining_days_off
    integer sum_leave
    date supervisor_approval_date
    date functionary_approval_date
    integer year_leave
    varchar unit
    timestamp_without_time_zone deleted_at
    timestamp_without_time_zone created_at
    timestamp updated_at
  }
  letters__login_attempts {
    integer id
    varchar ip_address
    varchar login
    integer time
  }
  letters__menu {
    integer id
    varchar name
    varchar link
    varchar icon
    integer is_active
    integer is_parent
    integer urut
  }
  letters__pangkat_golongan {
    integer id_pangkat_golongan
    varchar pangkat
    varchar golongan
  }
  letters__pegawai {
    integer id_pegawai
    varchar nama_pegawai
    varchar nip_pegawai
    varchar email_pegawai
    varchar telepon_pegawai
    varchar jenis_kelamin_pegawai
    varchar tempat_lahir_pegawai
    date tanggal_lahir_pegawai
    integer jabatan_pegawai
    integer golongan_pegawai
    text unit_kerja_pegawai
    date pegawai_pergi
    date pegawai_kembali
  }
  letters__pengirim_surat {
    integer id_pengirim_surat
    varchar nama_pengirim
    text uraian
  }
  letters__provinsi {
    integer id_prov
    text nama
  }
  letters__ref_leave {
    integer id
    varchar leave_type
    integer deleted "0 - No Delete, 1 - Deleted"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer deletedby
    timestamp_without_time_zone deletedtime
    integer quota
    varchar unit
  }
  letters__sampel {
    integer id
    varchar text
    date tanggal
    text text_area
    time_without_time_zone waktu
  }
  letters__sbm {
    integer id_sbm
    varchar daerah_sbm
    integer perjadin_uh_sbm
    integer perjadin_representasi_kapus_sbm
    integer rapat_fullboard_luar_kantor
    integer rapat_fullboard_dalam_kantor
    integer hotel_eselon_i
    integer hotel_eselon_ii
    integer hotel_eselon_iii_gol_iv
    integer hotel_eselon_iv_gol_iii
    integer hotel_gol_i_ii
    integer pesawat_bisnis
    integer pesawat_ekonomi
    integer transport_lokal
    integer sewa_kendaraan
    char ta_sbm
    integer uh_dlm_propinsi_pejabat_neg
    integer uh_dlm_propinsi_gol4
    integer uh_dlm_propinsi_gol3
    integer uh_dlm_propinsi_gol2
    integer uh_dlm_propinsi_gol1
    integer uh_luar_propinsi_pejabat_neg
    integer uh_luar_propinsi_gol4
    integer uh_luar_propinsi_gol3
    integer uh_luar_propinsi_gol2
    integer uh_luar_propinsi_gol1
    integer urep_dlm_daerah_bupati
    integer urep_dlm_daerah_es2
    integer urep_luar_daerah_bupati
    integer urep_luar_daerah_es2
    integer kode_provinsi
    bigint trans_pejabat_daerah
    bigint trans_gol_iv_luar
    bigint trans_gol_iii_luar
    bigint trans_gol_ii_luar
    bigint trans_gol_i_luar
    bigint trans_gol_iv_dalam
    bigint trans_gol_iii_dalam
    bigint trans_gol_ii_dalam
    bigint trans_gol_i_dalam
  }
  letters__sbm_detail {
    integer id_sbm_detail
    integer sbm_kode_provinsi
    bpchar sbm_kode_kecamatan
    integer roda_4
    integer roda_2
  }
  letters__spt {
    integer id_spt PK
    varchar kode_spt PK
    varchar no_spt
    date tanggal_spt
    integer nama_kegiatan_spt
    integer provinsi_tujuan_spt
    varchar kota_daerah_tujuan
    varchar rapat_fullboard
    date tanggal_berangkat
    date tanggal_kembali
    text dasar
    text isi_perintah
    varchar biaya_instansi_lain
    text nama_instansi_penerima
    varchar nama_pemohon
    integer status_spt
    varchar butuh_spd
    varchar kecamatan_daerah_tujuan
  }
  letters__spt_detail {
    integer id_spt_detail PK
    varchar kode_spt_detail
    varchar id_pegawai_detail
    varchar spd_status
    varchar kuitansi_status
    varchar laporan_status
    varchar tiket_status
    varchar tiket_upload
    varchar hotel_status
    varchar hotel_bill
    varchar surat_pernyataan
    integer biaya_pesawat
    integer biaya_kereta
    integer biaya_kapal
    integer biaya_sewa_kendaraan
    integer biaya_penginapan
    integer biaya_transport_lokal
    integer biaya_transport_tujuan
    integer biaya_harian
    integer total_rencana_biaya
    integer pembayaran_diterima
    integer sisa_pembayaran
    varchar spt_detail_status
  }
  letters__spt_log {
    integer id_spt_log PK
    varchar kode_spt_log
    date tanggal_log
    time_without_time_zone jam_log
    varchar status_log
    text catatan_log
    varchar user_log
  }
  letters__status_spt {
    integer id_status_spt PK
    varchar nama_status_spt
    varchar role_status
  }
  letters__surat_keluar {
    integer id_surat_keluar PK
    varchar kategori
    integer pengolah
    varchar no_surat
    date tanggal_surat
    text perihal
    text isi_ringkas
    varchar tujuan_surat
    varchar file_surat
    text keterangan
    integer status_arsip
    integer almari_surat_id
    varchar box_file
  }
  letters__surat_masuk {
    integer surat_masuk PK
    varchar kategori
    varchar no_surat
    date tanggal_surat
    varchar pengirim_surat
    text perihal
    text isi_ringkas
    varchar sifat_surat
    varchar file_surat
    text keterangan
    integer status_surat
    varchar nama_pengirim_surat
    varchar jabatan_pengirim_surat
    integer status_arsip
    integer almari_surat_id
    varchar box_file
    integer read_status
  }
  letters__tujuan_surat {
    integer id_tujuan_surat PK
    varchar alamat_tujuan
    text uraian
  }
  letters__users {
    integer id PK
    varchar ip_address
    varchar username
    varchar password
    varchar salt
    varchar email
    varchar activation_code
    varchar forgotten_password_code
    integer forgotten_password_time
    varchar remember_code
    integer created_on
    integer last_login
    smallint active
    varchar first_name
    varchar last_name
    varchar company
    varchar phone
    varchar golongan
    integer jabatan
  }
  letters__users_groups {
    integer id PK
    integer user_id FK
    integer group_id
  }
  letters__web_management {
    integer id PK
    varchar nama_web
    text deskripsi
    integer style_web
  }
  letters__web_style {
    integer id_web_style PK
    varchar name_style
    varchar meta_color
    varchar navbar_color
    varchar box_color
    varchar box_bottom
  }
  datainduk__d_identitas {
    varchar nip PK
  }
  datainduk__d_identitas |o..o{ letters__leave : "nip (tebakan)"
  letters__users ||..o{ letters__users_groups : "user_id (tebakan)"
```

## Skema master

_saving for reference of master_

```mermaid
erDiagram
  master__mst_agama {
    integer id_agama PK
    varchar nama_agama
  }
  master__mst_eselon {
    char id_eselon PK
    varchar nama_eselon
    varchar golongan_awal
    varchar golongan_akhir
    float8 tunjab
    float8 bup
    float8 insentif
    bool isaktif
  }
  master__mst_gelar {
    integer id
    varchar nama_gelar
    integer jenis_gelar
  }
  master__mst_golongan_darah {
    integer id_golongan_darah PK
    varchar nama_golongan_darah
  }
  master__mst_golongan_ruang {
    integer id PK
    varchar id_golongan_ruang UK
    varchar kode_golongan_ruang
    integer jenis_golongan_ruang
    varchar pangkat_golongan_ruang
    varchar pangkat
  }
  master__mst_instansi {
    varchar id_instansi PK
    varchar nama_instansi
  }
  master__mst_jenis_jabatan {
    integer id_jenis_jabatan PK
    varchar nama_jenis_jabatan
  }
  master__mst_jenis_pegawai {
    varchar id_jenis_pegawai PK
    varchar nama_jenis_pegawai
  }
  master__mst_kabupaten {
    char id PK
    char id_provinsi PK, FK
    varchar nama
  }
  master__mst_kecamatan {
    char id PK
    char id_kabupaten PK
    varchar nama
  }
  master__mst_kelurahan {
    char id PK
    char id_kecamatan PK
    varchar nama
  }
  master__mst_provinsi {
    char id PK
    varchar nama
  }
  master__mst_status_pegawai {
    integer id_status_pegawai PK
    varchar nama_status_pegawai
  }
  master__mst_tingkat_pendidikan {
    varchar id_tingkat_pendidikan PK
    varchar nama_tingkat_pendidikan
  }
  master__mst_unit_kerja_old {
    integer id PK
    varchar id_unit_kerja FK, UK
    varchar id_instansi FK
    varchar nama_unit_kerja
    varchar jabatan
    varchar tunit
    varchar id_eselon FK
    varchar ket
    varchar parentid
    integer id_mst_unit_organisasi
    integer status
    varchar id_unit_kerja_baru UK
    varchar keterangan
    integer deleted
    integer id_jenis_kantor FK
  }
  master__mst_jabatan {
    integer id PK
    varchar id_instansi_kerja
    varchar id_unit_kerja FK
    integer jenis_jabatan
    varchar id_eselon
    varchar id_jabatan FK
    varchar nama_jabatan
    varchar nip FK
    integer jml
    integer kelas_jabatan
    integer deleted
    varchar id_jabatan_fungsional
    varchar id_jabatan_umum FK
  }
  master__mst_jabatan_umum {
    integer id PK
    varchar kode
    varchar nama_jabatan
    float8 tunjangan_jabatan
    float8 angka_kredit
    float8 bup
    varchar ktpu
    varchar golongan_awal
    varchar golongan_akhir
    text ikhtisar_jabatan
    integer deleted
  }
  master__mst_kelompok_jabatan {
    varchar id_kelompok_jabatan PK
    text nama_kelompok_jabatan
    char kode_jabatan
  }
  master__mst_jabatan_fungsional {
    varchar id_jabatan_fungsional PK
    varchar nama_jabatan
    varchar golongan_awal
    varchar golongan_akhir
    float8 tunjangan_jabatan
    float8 bup
    float8 angka_kredit
    varchar ktpu
    smallint kriteria
    smallint keterangan
    smallint deleted
  }
  master__mst_pejabat_penetap {
    varchar id_pejabat_penetap PK
    varchar nama_pejabat_penetap
    smallint urutan
    varchar nip FK
  }
  master__mst_pekerjaan {
    varchar id_pekerjaan PK
    varchar nama_pekerjaan
  }
  master__mst_leave {
    integer id PK
    varchar leave_type
    smallint leave_order
    bigint createdby
    timestamp_without_time_zone created_at
    bigint updatedby
    timestamp updated_at
    bigint deletedby
    timestamp_without_time_zone deleted_at
  }
  master__mst_jenis_dokumen {
    integer id_jenis_dokumen PK
    varchar nama_jenis_dokumen
    varchar prefix_nama_file
  }
  master__general {
    integer id PK
    varchar tipe_master PK
    varchar nama_master
  }
  master__mst_berita {
    integer id PK
    varchar judul
    varchar caption
    varchar path_img
    text isi_berita
    integer createdby
    timestamp createdtime
    integer updatedby
    timestamp updatedtime
  }
  master__mst_detail_cuti_besar {
    bigint id PK
    text nama
    varchar id_jenis_cuti
  }
  master__mst_detail_cuti_negara {
    bigint id PK
    text nama
    varchar id_jenis_cuti
  }
  master__mst_detail_cuti_penting {
    bigint id PK
    text nama
    varchar id_jenis_cuti
  }
  master__mst_detail_cuti_sakit {
    bigint id PK
    text nama
    varchar id_jenis_cuti
  }
  master__mst_diklat_lainnya {
    varchar id_diklat_lainnya PK
    varchar nama_diklat_lainnya
  }
  master__mst_diklat_struktural {
    varchar id_diklat_struktural PK
    varchar nama_diklat_struktural
  }
  master__mst_divisi {
    varchar id PK
    varchar nama_divisi
    varchar created_by
    timestamp_without_time_zone created_time
    varchar updated_by
    timestamp_without_time_zone updated_time
    bool is_deleted
  }
  master__mst_dokumen {
    integer id PK
    varchar nama
    varchar path_doc
  }
  master__mst_gaji_pokok {
    integer id PK
    bigint id_golongan_ruang FK
    bigint masa_kerja_golongan
    bigint tahun
    float8 gaji_pokok
    float8 tppcpns
    float8 tpppns
  }
  master__mst_home_banner {
    integer id PK
    text isi_banner
    varchar text1
    varchar text2
    varchar background
    integer cover_width
    integer cover_height
  }
  master__mst_jurusan_pendidikan {
    integer id PK
    varchar id_jurusan_pendidikan UK
    varchar nama_jurusan_pendidikan
    varchar id_tingkat_pendidikan
    varchar nama_pendidikan
    varchar id_golongan_awal
    varchar id_golongan_akhir
    varchar rumpun
  }
  master__mst_instansi_induk {
    varchar id_instansi_induk PK
    varchar nama_instansi_induk
  }
  master__mst_unit_kerja {
    integer id PK
    varchar id_unit_kerja UK
    varchar id_instansi FK
    varchar nama_unit_kerja
    varchar jabatan
    varchar tunit
    varchar id_eselon FK
    varchar ket
    varchar parentid
    integer id_mst_unit_organisasi
    integer status
    varchar id_unit_kerja_baru UK
    varchar keterangan
    integer deleted
    integer id_jenis_kantor FK
  }
  master__mst_jabatan_korpri {
    char id_jabatan_korpri PK
    varchar nama_jabatan_korpri
  }
  master__mst_jabatan_negara {
    varchar id_jabatan_negara PK
    varchar nama_jabatan_negara
  }
  master__mst_jabatan_unitkerja {
    bigint id PK
    varchar id_instansi_kerja FK
    varchar id_unit_kerja FK
    integer jenis_jabatan FK
    char id_eselon FK
    varchar id_jabatan FK
    varchar nama_jabatan
    varchar nip FK
    integer jml
  }
  master__mst_jenis_bintang_jasa {
    varchar id_jenis_bintang_jasa PK
    text nama_jenis_bintang_jasa
  }
  master__mst_jenis_cuti {
    varchar id_jenis_cuti PK
    varchar nama_cuti
  }
  master__mst_jenis_guru {
    varchar id_jenis_guru PK
    text nama_jenis_guru
  }
  master__mst_jenis_hukuman {
    varchar id_jenis_hukuman PK
    bigint tingkat_hukuman "1. Ringan 2. Sedang 3. Berat"
    varchar nama_hukuman
  }
  master__mst_jenis_kantor {
    integer id PK
    varchar office_type
    varchar office_type_abbreviation
    varchar level_office_type
    timestamp created_time
    timestamp updated_time
  }
  master__mst_jenis_naik_pangkat {
    varchar id_jenis_naik_pangkat PK
    varchar nama_jenis_naik_pangkat
  }
  master__mst_jenis_organisasi {
    varchar id_jenis_organisasi PK
    varchar nama_jenis_organisasi
  }
  master__mst_kantor_bayar {
    varchar id_kantor_bayar PK
    varchar nama_kantor_bayar
  }
  master__mst_kedudukan_pegawai {
    varchar id_kedudukan_pegawai PK
    varchar nama_kedudukan_pegawai
  }
  master__mst_kelompok_jabatan3 {
    integer id PK
    integer id_kelompok_jabatan
    integer col3
    varchar col4
    varchar nama_kelompok_jabatan
    bigint col6
    numeric col7
    varchar col8
    integer col9
    varchar col10
  }
  master__mst_kelompok_usia {
    varchar id_kelompok_usia PK
    bigint usia
    bigint usia_2
    bigint grup
  }
  master__mst_komponen_gaji {
    bigint id PK
    varchar kode_komponen UK
    varchar kelompok_komponen
    varchar deskripsi_komponen
    varchar kode_akunting_komponen
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  master__mst_masa_kerja {
    varchar id_masa_kerja PK
    varchar masa_kerja
  }
  master__mst_office {
    integer id PK
    varchar office_name
    varchar office_address
    integer office_time_id FK
    timestamp_without_time_zone created_at
    varchar created_by
    timestamp_without_time_zone updated_at
    varchar updated_by
    char is_deleted "1 : Deleted"
    timestamp_without_time_zone deleted_at
  }
  master__mst_office_time {
    integer id PK
    varchar time_name
    time start_time
    time end_time
    smallint createdby
    timestamp createdtime
    smallint updatedby
    timestamp updatedtime
    varchar deleted
    smallint deletedby
    timestamp deletedtime
    timestamp deleted_at
    timestamp updated_at
    smallint updated_by
    timestamp created_at
  }
  master__mst_pendidikan_fungsional {
    varchar id_pendidikan_fungsional PK
    varchar nama_pendidikan_fungsional
  }
  master__mst_pendidikan_teknik {
    varchar id_pendidikan_teknik PK
    varchar nama_pendidikan_teknik
  }
  master__mst_peraturan {
    integer id PK
    varchar nama
  }
  master__mst_persetujuan_cuti {
    bigint id PK
    text nama
  }
  master__mst_status_perkawinan {
    integer id_status_perkawinan PK
    varchar nama_status_perkawinan
  }
  master__mst_stlud {
    integer id_stlud PK
    varchar nama_stlud
  }
  master__mst_sub_aturan {
    integer id PK
    bigint id_peraturan FK
    text nama
    text keterangan
    varchar tahun
    text path_doc
  }
  master__mst_subjenis_cuti {
    integer id PK
    varchar id_jenis_cuti FK
    text nama
    text keterangan
  }
  master__mst_suku {
    integer id PK
    varchar nama_suku
  }
  master__mst_tingkat_hukuman {
    integer id PK
    varchar nama
  }
  master__mst_unit_organisasi {
    integer id PK
    varchar kode
    varchar nama
    integer isdeleted
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
  }
  master__mst_wilayah {
    varchar id_wilayah PK
    varchar nama_wilayah
    varchar ibu_kota
    varchar id_instansi_induk
    integer tingkat_wilayah
  }
  datainduk__d_mutasi {
    varchar id_unit_kerja
  }
  datainduk__d_pns {
    bigint id_golongan_ruang
    varchar id_unit_kerja
    bigint id_jabatan
    varchar id_penandatangan
    varchar id_wakil_penandatangan
  }
  datainduk__r_pengajuan_cuti {
    integer id_sub_jenis_cuti4
    integer id_cuti_sakit
    integer id_cuti_besar
    integer id_cuti_penting
  }
  datainduk__r_tugas_luar {
    varchar id_pejabat_penetap
  }
  authorize__tbl_non_aktif {
    char id_provinsi
  }
  datainduk__d_cpns {
    bigint id_golongan_ruang
  }
  datainduk__d_identitas {
    varchar nip PK
    bigint id_suku
    char id_provinsi
  }
  datainduk__d_jabatan_akhir {
    varchar id_jabatan
    varchar id_unit_kerja
  }
  datainduk__d_jabatan_fungsional {
    varchar id_unit_kerja
  }
  datainduk__d_pangkat_terakhir {
    bigint id_golongan_ruang PK
  }
  datainduk__d_potongan_tunjangan {
    integer komponen_gaji_id
  }
  datainduk__d_tugas_tambahan {
    varchar id_unit_kerja
  }
  datainduk__r_jabatan {
    varchar id_unit_kerja
  }
  datainduk__r_pangkat {
    bigint id_golongan_ruang
  }
  datainduk__r_pangkat_update {
    bigint id_golongan_ruang
  }
  datainduk__r_pendidikan_umum {
    varchar id_jurusan_pendidikan
  }
  datainduk__tbl_non_aktif {
    char id_provinsi
  }
  jabatanpangkat__abk_fungsional {
    varchar id_unit_kerja
  }
  jabatanpangkat__abk_umum {
    varchar id_unit_kerja
    integer id_jabatan_umum
  }
  jabatanpangkat__kualifikasi_struktural {
    varchar id_unit_kerja
  }
  layanan__attendance_shift {
    integer office_time_id
  }
  layanan__pegawai_mutasi_masuk {
    integer golongan_ruang_id
    varchar id_jabatan
    varchar id_unit_kerja
  }
  layanan__pelayanan {
    varchar id_unit_kerja
  }
  sitibel__kualifikasi_pendidikan {
    varchar id_unit_kerja
  }
  master__mst_unit_kerja_old |o--o{ datainduk__d_mutasi : "id_unit_kerja"
  master__mst_jabatan |o--o{ datainduk__d_pns : "id_jabatan"
  master__mst_pejabat_penetap |o--o{ datainduk__d_pns : "id_penandatangan"
  master__mst_unit_kerja_old |o--o{ datainduk__d_pns : "id_unit_kerja"
  master__mst_pejabat_penetap |o--o{ datainduk__d_pns : "id_wakil_penandatangan"
  master__mst_subjenis_cuti ||--o{ datainduk__r_pengajuan_cuti : "id_sub_jenis_cuti4"
  master__mst_detail_cuti_sakit |o--o{ datainduk__r_pengajuan_cuti : "id_cuti_sakit"
  master__mst_detail_cuti_besar |o--o{ datainduk__r_pengajuan_cuti : "id_cuti_besar"
  master__mst_detail_cuti_penting |o--o{ datainduk__r_pengajuan_cuti : "id_cuti_penting"
  master__mst_pejabat_penetap ||--o{ datainduk__r_tugas_luar : "id_pejabat_penetap"
  master__mst_instansi ||--o{ master__mst_jabatan_unitkerja : "id_instansi_kerja"
  master__mst_kelompok_jabatan ||--o{ master__mst_jabatan : "id_jabatan"
  master__mst_jenis_cuti ||--o{ master__mst_subjenis_cuti : "id_jenis_cuti"
  master__mst_eselon ||--o{ master__mst_jabatan_unitkerja : "id_eselon"
  master__mst_jenis_jabatan ||--o{ master__mst_jabatan_unitkerja : "jenis_jabatan"
  master__mst_unit_kerja_old ||--o{ master__mst_jabatan_unitkerja : "id_unit_kerja"
  master__mst_instansi ||--o{ master__mst_unit_kerja : "id_instansi"
  master__mst_instansi ||--o{ master__mst_unit_kerja_old : "id_instansi"
  master__mst_eselon ||--o{ master__mst_unit_kerja : "id_eselon"
  master__mst_eselon ||--o{ master__mst_unit_kerja_old : "id_eselon"
  master__mst_provinsi |o..o{ authorize__tbl_non_aktif : "id_provinsi (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__d_cpns : "id_golongan_ruang (tebakan)"
  master__mst_suku |o..o{ datainduk__d_identitas : "id_suku (tebakan)"
  master__mst_provinsi |o..o{ datainduk__d_identitas : "id_provinsi (tebakan)"
  master__mst_jabatan |o..o{ datainduk__d_jabatan_akhir : "id_jabatan (tebakan)"
  master__mst_unit_kerja |o..o{ datainduk__d_jabatan_akhir : "id_unit_kerja (tebakan)"
  master__mst_unit_kerja ||..o{ datainduk__d_jabatan_fungsional : "id_unit_kerja (tebakan)"
  master__mst_golongan_ruang ||..o{ datainduk__d_pangkat_terakhir : "id_golongan_ruang (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__d_pns : "id_golongan_ruang (tebakan)"
  master__mst_komponen_gaji ||..o{ datainduk__d_potongan_tunjangan : "komponen_gaji_id (tebakan)"
  master__mst_unit_kerja |o..o{ datainduk__d_tugas_tambahan : "id_unit_kerja (tebakan)"
  master__mst_unit_kerja |o..o{ datainduk__r_jabatan : "id_unit_kerja (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__r_pangkat : "id_golongan_ruang (tebakan)"
  master__mst_golongan_ruang |o..o{ datainduk__r_pangkat_update : "id_golongan_ruang (tebakan)"
  master__mst_jurusan_pendidikan |o..o{ datainduk__r_pendidikan_umum : "id_jurusan_pendidikan (tebakan)"
  master__mst_provinsi |o..o{ datainduk__tbl_non_aktif : "id_provinsi (tebakan)"
  master__mst_unit_kerja ||..o{ jabatanpangkat__abk_fungsional : "id_unit_kerja (tebakan)"
  master__mst_unit_kerja |o..o{ jabatanpangkat__abk_umum : "id_unit_kerja (tebakan)"
  master__mst_jabatan_umum |o..o{ jabatanpangkat__abk_umum : "id_jabatan_umum (tebakan)"
  master__mst_unit_kerja ||..o{ jabatanpangkat__kualifikasi_struktural : "id_unit_kerja (tebakan)"
  master__mst_provinsi ||..o{ master__mst_kabupaten : "id_provinsi (tebakan)"
  master__mst_unit_kerja ||..o| master__mst_unit_kerja_old : "id_unit_kerja (tebakan)"
  master__mst_jenis_kantor |o..o{ master__mst_unit_kerja_old : "id_jenis_kantor (tebakan)"
  master__mst_unit_kerja ||..o{ master__mst_jabatan : "id_unit_kerja (tebakan)"
  datainduk__d_identitas |o..o{ master__mst_jabatan : "nip (tebakan)"
  master__mst_jabatan_umum |o..o{ master__mst_jabatan : "id_jabatan_umum (tebakan)"
  datainduk__d_identitas |o..o{ master__mst_pejabat_penetap : "nip (tebakan)"
  master__mst_office_time ||..o{ layanan__attendance_shift : "office_time_id (tebakan)"
  master__mst_golongan_ruang |o..o{ layanan__pegawai_mutasi_masuk : "golongan_ruang_id (tebakan)"
  master__mst_jabatan |o..o{ layanan__pegawai_mutasi_masuk : "id_jabatan (tebakan)"
  master__mst_unit_kerja |o..o{ layanan__pegawai_mutasi_masuk : "id_unit_kerja (tebakan)"
  master__mst_unit_kerja |o..o{ layanan__pelayanan : "id_unit_kerja (tebakan)"
  master__mst_golongan_ruang ||..o{ master__mst_gaji_pokok : "id_golongan_ruang (tebakan)"
  master__mst_jenis_kantor |o..o{ master__mst_unit_kerja : "id_jenis_kantor (tebakan)"
  master__mst_jabatan ||..o{ master__mst_jabatan_unitkerja : "id_jabatan (tebakan)"
  datainduk__d_identitas |o..o{ master__mst_jabatan_unitkerja : "nip (tebakan)"
  master__mst_office_time ||..o{ master__mst_office : "office_time_id (tebakan)"
  master__mst_peraturan ||..o{ master__mst_sub_aturan : "id_peraturan (tebakan)"
  master__mst_unit_kerja ||..o{ sitibel__kualifikasi_pendidikan : "id_unit_kerja (tebakan)"
```

## Skema pojok_aparatur

```mermaid
erDiagram
  pojok_aparatur__announcements {
    uuid id PK
    varchar title
    text contents
    varchar images
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
    integer created_by
    integer updated_by
    integer deleted_by
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
    timestamp_without_time_zone deleted_at
  }
  pojok_aparatur__auto_numbers {
    integer id PK
    varchar name
    integer number
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  pojok_aparatur__consultation_details {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    uuid consultation_id FK
    text comment
    uuid consultation_details_id
  }
  pojok_aparatur__consultations {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar consultation_no
    date consultation_date
    varchar title
    text question
    varchar slug
  }
  pojok_aparatur__events {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar title
    text contents
    varchar images
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
  }
  pojok_aparatur__failed_jobs {
    bigint id PK
    varchar uuid UK
    text connection
    text queue
    text payload
    text exception
    timestamp_without_time_zone failed_at
  }
  pojok_aparatur__galleries {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar title
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
  }
  pojok_aparatur__gallery_images {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    uuid galleries_id FK
    varchar image
    varchar image_title
    varchar slug
  }
  pojok_aparatur__home_images {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    text image1
    text image2
    text image3
  }
  pojok_aparatur__link {
    uuid id PK
    integer created_by
    timestamp_without_time_zone created_at
    integer updated_by
    timestamp_without_time_zone updated_at
    integer deleted_by
    timestamp_without_time_zone deleted_at
    varchar link_name
    varchar link
    integer link_order
    integer status "2 : Draft; 1 : Publish"
    varchar slug
  }
  pojok_aparatur__menus {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted "0 - No delete, 1- Deleted"
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar menu_name
    uuid parent_menu_id
    varchar link
    integer publish "2 : Draft; 1 : Publish"
    varchar type
    integer order
    varchar slug
    uuid from_table_id
    varchar from_table
  }
  pojok_aparatur__migrations {
    integer id PK
    varchar migration
    integer batch
  }
  pojok_aparatur__model_has_permissions {
    bigint permission_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  pojok_aparatur__model_has_roles {
    bigint role_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  pojok_aparatur__news {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    uuid news_categories_id FK
    varchar title
    varchar description
    text contents
    varchar images
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
    integer headline "0 : Tidak ; 1 : Iya"
  }
  pojok_aparatur__news_categories {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar category_name
    varchar slug
  }
  pojok_aparatur__page_categories {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar category_name
    varchar slug
  }
  pojok_aparatur__pages {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    uuid page_categories_id FK
    varchar title
    text contents
    varchar images
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
  }
  pojok_aparatur__password_resets {
    varchar email
    varchar token
    timestamp_without_time_zone created_at
  }
  pojok_aparatur__permissions {
    bigint id PK
    varchar name
    varchar guard_name
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
    varchar label
  }
  pojok_aparatur__personal_access_tokens {
    bigint id PK
    varchar tokenable_type
    bigint tokenable_id
    varchar name
    varchar token UK
    text abilities
    timestamp_without_time_zone last_used_at
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  pojok_aparatur__products {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar title
    text contents
    varchar images
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
  }
  pojok_aparatur__program {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar program_name
    integer fiscal_year
    text detail
    varchar images
    integer percentage
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
  }
  pojok_aparatur__publications {
    uuid id PK
    integer created_by FK
    timestamp_without_time_zone created_at
    integer updated_by FK
    timestamp_without_time_zone updated_at
    integer deleted_by FK
    timestamp_without_time_zone deleted_at
    varchar title
    text contents
    varchar images
    integer status "2 : Draft; 1 : Publish"
    integer viewed
    varchar slug
  }
  pojok_aparatur__role_has_permissions {
    bigint permission_id PK, FK
    bigint role_id PK, FK
  }
  pojok_aparatur__roles {
    bigint id PK
    varchar name
    varchar guard_name
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  pojok_aparatur__sessions {
    varchar id PK
    bigint user_id FK
    varchar ip_address
    text user_agent
    text payload
    integer last_activity
  }
  pojok_aparatur__users {
    bigint id PK
    varchar name
    varchar email UK
    timestamp_without_time_zone email_verified_at
    varchar password
    varchar remember_token
    bigint current_team_id
    varchar profile_photo_path
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
    text two_factor_secret
    text two_factor_recovery_codes
    bool is_admin
    timestamp_without_time_zone approved_at
    integer approved_by
    varchar phone_no
    varchar address
    varchar institution
    integer deleted_by
    timestamp_without_time_zone deleted_at
  }
  pojok_aparatur__users ||--o{ pojok_aparatur__events : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__events : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__events : "deleted_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__consultation_details : "created_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__consultation_details : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__consultation_details : "deleted_by"
  pojok_aparatur__consultations ||--o{ pojok_aparatur__consultation_details : "consultation_id"
  pojok_aparatur__users |o--o{ pojok_aparatur__consultations : "created_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__consultations : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__consultations : "deleted_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__galleries : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__galleries : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__galleries : "deleted_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__gallery_images : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__gallery_images : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__gallery_images : "deleted_by"
  pojok_aparatur__galleries ||--o{ pojok_aparatur__gallery_images : "galleries_id"
  pojok_aparatur__users ||--o{ pojok_aparatur__home_images : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__home_images : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__menus : "created_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__menus : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__menus : "deleted_by"
  pojok_aparatur__permissions ||--o{ pojok_aparatur__model_has_permissions : "permission_id"
  pojok_aparatur__roles ||--o{ pojok_aparatur__model_has_roles : "role_id"
  pojok_aparatur__users ||--o{ pojok_aparatur__news_categories : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__news_categories : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__news_categories : "deleted_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__news : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__news : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__news : "deleted_by"
  pojok_aparatur__news_categories ||--o{ pojok_aparatur__news : "news_categories_id"
  pojok_aparatur__users |o--o{ pojok_aparatur__page_categories : "created_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__page_categories : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__page_categories : "deleted_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__pages : "created_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__pages : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__pages : "deleted_by"
  pojok_aparatur__page_categories ||--o{ pojok_aparatur__pages : "page_categories_id"
  pojok_aparatur__users ||--o{ pojok_aparatur__products : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__products : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__products : "deleted_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__program : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__program : "updated_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__program : "deleted_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__publications : "created_by"
  pojok_aparatur__users ||--o{ pojok_aparatur__publications : "updated_by"
  pojok_aparatur__users |o--o{ pojok_aparatur__publications : "deleted_by"
  pojok_aparatur__permissions ||--o{ pojok_aparatur__role_has_permissions : "permission_id"
  pojok_aparatur__roles ||--o{ pojok_aparatur__role_has_permissions : "role_id"
  pojok_aparatur__users |o..o{ pojok_aparatur__sessions : "user_id (tebakan)"
```

## Skema portal

```mermaid
erDiagram
  portal__failed_jobs {
    bigint id PK
    text connection
    text queue
    text payload
    text exception
    timestamp failed_at
  }
  portal__model_has_permissions {
    bigint permission_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  portal__model_has_roles {
    bigint role_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  portal__password_resets {
    varchar email
    varchar token
    timestamp created_at
  }
  portal__permissions {
    bigint id PK
    varchar name
    varchar guard_name
    timestamp created_at
    timestamp updated_at
  }
  portal__role_has_permissions {
    bigint permission_id PK, FK
    bigint role_id PK, FK
  }
  portal__roles {
    bigint id PK
    varchar name
    varchar guard_name
    timestamp created_at
    timestamp updated_at
  }
  portal__sys_menu {
    integer id PK
    varchar name
    varchar url
    bigint parentid
    varchar keterangan
    varchar icon
    bigint sort
    bigint isactive
    bigint parent_single
  }
  portal__telescope_entries {
    bigint sequence PK
    uuid uuid UK
    uuid batch_id
    varchar family_hash
    bool should_display_on_index
    varchar type
    text content
    timestamp created_at
  }
  portal__telescope_entries_tags {
    uuid entry_uuid FK
    varchar tag
  }
  portal__telescope_monitoring {
    varchar tag
  }
  portal__users {
    integer id PK
    varchar nip FK, UK
    varchar name
    varchar email UK
    timestamp_without_time_zone email_verified_at
    varchar password
    varchar remember_token
    timestamp created_at
    timestamp updated_at
  }
  public__telescope_entries {
    uuid uuid
  }
  datainduk__d_identitas {
    varchar nip PK
  }
  portal__permissions ||--o{ portal__model_has_permissions : "permission_id"
  portal__roles ||--o{ portal__model_has_roles : "role_id"
  portal__permissions ||--o{ portal__role_has_permissions : "permission_id"
  portal__roles ||--o{ portal__role_has_permissions : "role_id"
  public__telescope_entries ||--o{ portal__telescope_entries_tags : "entry_uuid"
  datainduk__d_identitas ||..o| portal__users : "nip (tebakan)"
```

## Skema public

_standard public schema_

```mermaid
erDiagram
  public__failed_jobs {
    bigint id PK
    text connection
    text queue
    text payload
    text exception
    timestamp_without_time_zone failed_at
  }
  public__migrations {
    integer id PK
    varchar migration
    integer batch
  }
  public__oauth_access_tokens {
    varchar id PK
    bigint user_id
    bigint client_id
    varchar name
    text scopes
    bool revoked
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
    timestamp_without_time_zone expires_at
  }
  public__oauth_auth_codes {
    varchar id PK
    bigint user_id
    bigint client_id
    text scopes
    bool revoked
    timestamp_without_time_zone expires_at
  }
  public__oauth_clients {
    bigint id
    bigint user_id
    varchar name
    varchar secret
    varchar provider
    text redirect
    bool personal_access_client
    bool password_client
    bool revoked
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  public__oauth_personal_access_clients {
    bigint id
    bigint client_id
    timestamp_without_time_zone created_at
    timestamp_without_time_zone updated_at
  }
  public__oauth_refresh_tokens {
    varchar id PK
    varchar access_token_id
    bool revoked
    timestamp_without_time_zone expires_at
  }
  public__telescope_entries {
    bigint sequence PK
    uuid uuid UK
    uuid batch_id
    varchar family_hash
    bool should_display_on_index
    varchar type
    text content
    timestamp_without_time_zone created_at
  }
  public__telescope_entries_tags {
    uuid entry_uuid FK
    varchar tag
  }
  public__telescope_monitoring {
    varchar tag
  }
  portal__telescope_entries_tags {
    uuid entry_uuid
  }
  public__telescope_entries ||--o{ portal__telescope_entries_tags : "entry_uuid"
  public__telescope_entries ||--o{ public__telescope_entries_tags : "entry_uuid"
```

## Skema sitibel

```mermaid
erDiagram
  sitibel__action_history_izin_seleksi_ibel {
    integer id PK
    integer id_izin_seleksi_ibel FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_izin_seleksi_tubel {
    integer id PK
    integer_CONSTRAINT_action_history_izin_seleksi_tube_id_izin_seleksi_tubel_not_null id_izin_seleksi_tubel FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_pemberhentian_jabatan {
    integer id PK
    integer_CONSTRAINT_action_history_pemberhentian__id_pemberhentian_jabatan_not_null id_pemberhentian_jabatan FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_pengangkatan_jabatan {
    integer id PK
    integer_CONSTRAINT_action_history_pengangkatan_ja_id_pengangkatan_jabatan_not_null id_pengangkatan_jabatan FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_permohonan_ibel {
    integer id PK
    integer id_permohonan_ibel FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_permohonan_skb {
    integer id PK
    integer id_permohonan_skb FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_permohonan_tubel {
    integer id PK
    integer id_permohonan_tubel FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_perpanjangan_tubel {
    integer id PK
    integer_CONSTRAINT_action_history_perpanjangan_tube_id_perpanjangan_tubel_not_null id_perpanjangan_tubel FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__action_history_pindah_jurusan_ibel {
    integer id PK
    integer_CONSTRAINT_action_history_pindah_jurusan_i_id_pindah_jurusan_ibel_not_null id_pindah_jurusan_ibel FK
    varchar nip FK
    smallint action
    text comment
    timestamp created_at
    timestamp updated_at
    text hasil_penelaahan
  }
  sitibel__aduan {
    integer id PK
    varchar subjek
    integer created_by FK
    integer updated_by FK
    timestamp created_at
    timestamp updated_at
  }
  sitibel__aduan_balasan {
    bigint id PK
    integer id_aduan FK
    text isi
    integer created_by FK
    integer updated_by FK
    timestamp created_at
    timestamp updated_at
  }
  sitibel__izin_seleksi_ibel {
    integer id PK
    integer id_jenjang_pendidikan FK
    integer id_perguruan_tinggi FK
    varchar nama_perguruan_tinggi
    integer id_negara_perguruan_tinggi FK
    varchar bidang_pendidikan
    varchar id_jurusan_pendidikan FK
    varchar akreditasi
    varchar nip FK
    varchar no_urut_persetujuan
    date tanggal_persetujuan
    text keterangan_persetujuan
    varchar keterangan_surat_rekomendasi
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar nama_penandatangan
    varchar nip_penandatangan
    varchar signed_doc_path
  }
  sitibel__izin_seleksi_tubel {
    integer id PK
    integer id_jenjang_pendidikan FK
    integer id_perguruan_tinggi FK
    varchar nama_perguruan_tinggi
    integer id_negara_perguruan_tinggi FK
    varchar bidang_pendidikan
    varchar id_jurusan_pendidikan FK
    smallint id_sumber_pembiayaan FK
    varchar jaminan_pembiayaan
    integer tahun_pembiayaan
    varchar nip FK
    varchar no_urut_persetujuan
    date tanggal_persetujuan
    text keterangan_persetujuan
    varchar keterangan_surat_rekomendasi
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar signed_doc_path
    varchar nama_penandatangan
    varchar nip_penandatangan
    integer status_jabatan
    date tanggal_seleksi
    integer status_lolos_seleksi
    varchar pangkat_penandatangan
    integer status_plt_penandatangan
  }
  sitibel__permohonan_ibel {
    integer id PK
    integer id_izin_seleksi_ibel FK
    varchar no_urut_persetujuan
    date tanggal_persetujuan
    text keterangan_persetujuan
    varchar keterangan_surat_rekomendasi
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    date tanggal_mulai
    date tanggal_selesai
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar signed_doc_path
    varchar nama_penandatangan
    varchar nip_penandatangan
  }
  sitibel__permohonan_skb {
    integer id PK
    integer id_jenjang_pendidikan FK
    integer id_perguruan_tinggi FK
    varchar nama_perguruan_tinggi
    integer id_negara_perguruan_tinggi FK
    varchar bidang_pendidikan
    varchar id_jurusan_pendidikan FK
    varchar akreditasi
    varchar nip FK
    varchar no_urut_persetujuan
    date tanggal_persetujuan
    text keterangan_persetujuan
    varchar keterangan_surat_rekomendasi
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar nomor_ijazah
    integer tahun_kelulusan
    varchar nilai_ipk
    varchar signed_doc_path
    varchar nama_penandatangan
    varchar nip_penandatangan
    date tanggal_mulai
    varchar pangkat_penandatangan
    integer status_plt_penandatangan
  }
  sitibel__permohonan_tubel {
    integer id PK
    integer id_izin_seleksi_tubel FK
    varchar no_urut_persetujuan
    date tanggal_persetujuan
    text keterangan_persetujuan
    varchar keterangan_surat_rekomendasi
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    date tanggal_mulai
    date tanggal_selesai
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar signed_doc_path
    varchar nama_penandatangan
    varchar nip_penandatangan
    integer status_konfirmasi_selesai
    date tanggal_konfirmasi_selesai
    varchar pangkat_penandatangan
    integer status_plt_penandatangan
  }
  sitibel__dokumen_izin_seleksi_ibel {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_izin_seleksi_ibel FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_izin_seleksi_tubel {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_izin_seleksi_tubel FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_pemberhentian_jabatan {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_pemberhentian_jabatan FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_pengangkatan_jabatan {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_pengangkatan_jabatan FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_permohonan_ibel {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_permohonan_ibel FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_permohonan_skb {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_permohonan_skb FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_permohonan_tubel {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_permohonan_tubel FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_perpanjangan_tubel {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_perpanjangan_tubel FK
    varchar file
    varchar keterangan
  }
  sitibel__dokumen_pindah_jurusan_ibel {
    bigint id PK
    integer id_dokumen_persyaratan FK
    integer id_pindah_jurusan_ibel FK
    varchar file
    varchar keterangan
  }
  sitibel__kualifikasi_pendidikan {
    integer id PK
    varchar id_jurusan_pendidikan FK
    varchar id_unit_kerja FK
    integer id_jenjang_pendidikan FK
  }
  sitibel__ref_jenjang_pendidikan {
    integer id PK
    varchar kode
    varchar nama
    integer batas_umur
  }
  sitibel__ref_jurusan_pendidikan {
    varchar id PK
    varchar nama_jurusan
    integer id_jenjang_pendidikan FK
    varchar nama_pendidikan
  }
  sitibel__ref_sumber_pembiayaan {
    integer id PK
    varchar nama UK
  }
  sitibel__migrations {
    integer id PK
    varchar migration
    integer batch
  }
  sitibel__model_has_permissions {
    integer permission_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  sitibel__model_has_roles {
    integer role_id PK, FK
    varchar model_type PK
    bigint model_id PK
  }
  sitibel__nomor_max {
    integer tahun PK
    integer izin_seleksi_ibel
    integer izin_seleksi_tubel
    integer permohonan_ibel
    integer permohonan_tubel
    integer permohonan_skb
    integer perpanjangan_tubel
    integer pemberhentian_jabatan
    integer pengangkatan_jabatan
  }
  sitibel__notif_wa {
    integer id PK
    varchar label
    text content
    timestamp created_at
    timestamp updated_at
  }
  sitibel__notifications {
    char id PK
    varchar type
    varchar notifiable_type
    bigint notifiable_id
    text data
    timestamp read_at
    timestamp created_at
    timestamp updated_at
  }
  sitibel__pemberhentian_jabatan {
    integer id PK
    integer id_permohonan_tubel FK
    date tanggal_persetujuan
    varchar no_surat_persetujuan
    varchar keterangan_surat_rekomendasi
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    date tmt_pemberhentian
    float8 angka_kredit
    varchar id_pejabat_penetap
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar nama_penandatangan
    varchar nip_penandatangan
    varchar signed_doc_path
    varchar pangkat_penandatangan
    integer status_plt_penandatangan
  }
  sitibel__penandatangan {
    integer id PK
    varchar nama
    varchar nip FK
    varchar pangkat
    integer status_plt
  }
  sitibel__pengangkatan_jabatan {
    integer id PK
    integer id_permohonan_tubel FK
    date tanggal_persetujuan
    varchar no_surat_persetujuan
    varchar keterangan_surat_rekomendasi
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    date tmt_pengangkatan
    varchar angka_kredit
    varchar acuan_tunjangan
    float8 nilai_tunjangan
    varchar nama_surat_pengembalian
    varchar perihal_surat_pengembalian
    varchar nomor_surat_pengembalian
    varchar nama_tunjangan
    varchar id_pejabat_penetap
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar nama_penandatangan
    varchar nip_penandatangan
    varchar signed_doc_path
    varchar pangkat_penandatangan
    integer status_plt_penandatangan
  }
  sitibel__permissions {
    integer id PK
    varchar name
    varchar guard_name
    timestamp created_at
    timestamp updated_at
  }
  sitibel__perpanjangan_tubel {
    integer id PK
    integer id_permohonan_tubel FK
    date tanggal_selesai_lama
    date tanggal_selesai_baru
    date tanggal_persetujuan
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar nama_penandatangan
    varchar nip_penandatangan
    varchar signed_doc_path
    date tmt_perpanjangan
    varchar tahun_akademik
    date tanggal_mulai_baru
    varchar no_surat_persetujuan
    varchar nomor_surat_rekomendasi
    varchar tanggal_surat_rekomendasi
    varchar perihal_surat_rekomendasi
    varchar keterangan_surat_rekomendasi
    varchar id_pejabat_penetap
    varchar keterangan_surat_kampus
    varchar nomor_surat_kampus
    varchar perihal_surat_kampus
    varchar pangkat_penandatangan
    integer status_plt_penandatangan
  }
  sitibel__pindah_jurusan_ibel {
    integer id PK
    integer id_permohonan_ibel FK
    integer id_jenjang_pendidikan_lama
    integer id_jenjang_pendidikan_baru FK
    char id_perguruan_tinggi_lama
    char id_perguruan_tinggi_baru
    varchar nama_perguruan_tinggi_lama
    varchar nama_perguruan_tinggi_baru
    integer id_negara_perguruan_tinggi_lama
    integer id_negara_perguruan_tinggi_baru FK
    varchar bidang_pendidikan_lama
    varchar bidang_pendidikan_baru
    varchar id_jurusan_pendidikan_lama
    varchar id_jurusan_pendidikan_baru
    date tanggal_persetujuan
    smallint status
    timestamp created_at
    timestamp updated_at
    varchar nama_penandatangan
    varchar nip_penandatangan
  }
  sitibel__ref_dokumen_persyaratan {
    integer id PK
    varchar nama
    varchar template
    smallint seleksi_tubel
    smallint permohonan_tubel
    smallint perpanjangan_tubel
    smallint pindah_jurusan_ibel
    smallint seleksi_ibel
    smallint permohonan_ibel
    smallint permohonan_skb
    smallint pemberhentian_jabatan
    smallint pengangkatan_jabatan
  }
  sitibel__ref_negara {
    integer id PK
    varchar nama
    char kode
  }
  sitibel__ref_penyelenggara {
    integer id PK
    varchar nama UK
  }
  sitibel__role_has_permissions {
    integer permission_id PK, FK
    integer role_id PK, FK
  }
  sitibel__roles {
    integer id PK
    varchar name
    varchar guard_name
    timestamp created_at
    timestamp updated_at
  }
  sitibel__telescope_entries {
    bigint sequence PK
    char uuid UK
    char batch_id
    varchar family_hash
    bool should_display_on_index
    varchar type
    text content
    timestamp created_at
  }
  sitibel__telescope_entries_tags {
    char entry_uuid FK
    varchar tag
  }
  sitibel__telescope_monitoring {
    varchar tag
  }
  sitibel__users {
    integer id PK
    varchar username UK
    varchar password
    varchar remember_token
    timestamp last_login
    smallint active
    timestamp created_at
    timestamp updated_at
    varchar email
    varchar no_telp
    bool is_admin
  }
  datainduk__d_identitas {
    varchar nip PK
  }
  master__mst_unit_kerja {
    integer id PK
  }
  sitibel__izin_seleksi_ibel ||--o{ sitibel__action_history_izin_seleksi_ibel : "id_izin_seleksi_ibel"
  datainduk__d_identitas ||--o{ sitibel__action_history_izin_seleksi_ibel : "nip"
  sitibel__izin_seleksi_tubel ||--o{ sitibel__action_history_izin_seleksi_tubel : "id_izin_seleksi_tubel"
  datainduk__d_identitas ||--o{ sitibel__action_history_izin_seleksi_tubel : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_pemberhentian_jabatan : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_pengangkatan_jabatan : "nip"
  sitibel__permohonan_ibel ||--o{ sitibel__action_history_permohonan_ibel : "id_permohonan_ibel"
  datainduk__d_identitas ||--o{ sitibel__action_history_permohonan_ibel : "nip"
  sitibel__permohonan_skb ||--o{ sitibel__action_history_permohonan_skb : "id_permohonan_skb"
  datainduk__d_identitas ||--o{ sitibel__action_history_permohonan_skb : "nip"
  sitibel__permohonan_tubel ||--o{ sitibel__action_history_permohonan_tubel : "id_permohonan_tubel"
  datainduk__d_identitas ||--o{ sitibel__action_history_permohonan_tubel : "nip"
  sitibel__perpanjangan_tubel ||--o{ sitibel__action_history_perpanjangan_tubel : "id_perpanjangan_tubel"
  datainduk__d_identitas ||--o{ sitibel__action_history_perpanjangan_tubel : "nip"
  datainduk__d_identitas ||--o{ sitibel__action_history_pindah_jurusan_ibel : "nip"
  sitibel__aduan ||--o{ sitibel__aduan_balasan : "id_aduan"
  sitibel__users |o--o{ sitibel__aduan : "created_by"
  sitibel__users |o--o{ sitibel__aduan_balasan : "created_by"
  sitibel__users |o--o{ sitibel__aduan : "updated_by"
  sitibel__users |o--o{ sitibel__aduan_balasan : "updated_by"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_izin_seleksi_ibel : "id_dokumen_persyaratan"
  sitibel__izin_seleksi_ibel ||--o{ sitibel__dokumen_izin_seleksi_ibel : "id_izin_seleksi_ibel"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_izin_seleksi_tubel : "id_dokumen_persyaratan"
  sitibel__izin_seleksi_tubel ||--o{ sitibel__dokumen_izin_seleksi_tubel : "id_izin_seleksi_tubel"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_pemberhentian_jabatan : "id_dokumen_persyaratan"
  sitibel__pemberhentian_jabatan ||--o{ sitibel__dokumen_pemberhentian_jabatan : "id_pemberhentian_jabatan"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_pengangkatan_jabatan : "id_dokumen_persyaratan"
  sitibel__pengangkatan_jabatan ||--o{ sitibel__dokumen_pengangkatan_jabatan : "id_pengangkatan_jabatan"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_permohonan_ibel : "id_dokumen_persyaratan"
  sitibel__permohonan_ibel ||--o{ sitibel__dokumen_permohonan_ibel : "id_permohonan_ibel"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_permohonan_skb : "id_dokumen_persyaratan"
  sitibel__permohonan_skb ||--o{ sitibel__dokumen_permohonan_skb : "id_permohonan_skb"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_permohonan_tubel : "id_dokumen_persyaratan"
  sitibel__permohonan_tubel ||--o{ sitibel__dokumen_permohonan_tubel : "id_permohonan_tubel"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_perpanjangan_tubel : "id_dokumen_persyaratan"
  sitibel__perpanjangan_tubel ||--o{ sitibel__dokumen_perpanjangan_tubel : "id_perpanjangan_tubel"
  sitibel__ref_dokumen_persyaratan ||--o{ sitibel__dokumen_pindah_jurusan_ibel : "id_dokumen_persyaratan"
  sitibel__pindah_jurusan_ibel ||--o{ sitibel__dokumen_pindah_jurusan_ibel : "id_pindah_jurusan_ibel"
  sitibel__pemberhentian_jabatan ||--o{ sitibel__action_history_pemberhentian_jabatan : "id_pemberhentian_jabatan"
  sitibel__pengangkatan_jabatan ||--o{ sitibel__action_history_pengangkatan_jabatan : "id_pengangkatan_jabatan"
  sitibel__pindah_jurusan_ibel ||--o{ sitibel__action_history_pindah_jurusan_ibel : "id_pindah_jurusan_ibel"
  sitibel__ref_jenjang_pendidikan |o--o{ sitibel__izin_seleksi_ibel : "id_jenjang_pendidikan"
  sitibel__ref_negara ||--o{ sitibel__izin_seleksi_ibel : "id_negara_perguruan_tinggi"
  sitibel__ref_penyelenggara |o--o{ sitibel__izin_seleksi_ibel : "id_perguruan_tinggi"
  sitibel__ref_jenjang_pendidikan |o--o{ sitibel__izin_seleksi_tubel : "id_jenjang_pendidikan"
  sitibel__ref_negara ||--o{ sitibel__izin_seleksi_tubel : "id_negara_perguruan_tinggi"
  sitibel__ref_penyelenggara |o--o{ sitibel__izin_seleksi_tubel : "id_perguruan_tinggi"
  sitibel__ref_sumber_pembiayaan |o--o{ sitibel__izin_seleksi_tubel : "id_sumber_pembiayaan"
  sitibel__permissions ||--o{ sitibel__model_has_permissions : "permission_id"
  sitibel__roles ||--o{ sitibel__model_has_roles : "role_id"
  sitibel__permohonan_tubel |o--o{ sitibel__pemberhentian_jabatan : "id_permohonan_tubel"
  sitibel__permohonan_tubel |o--o{ sitibel__pengangkatan_jabatan : "id_permohonan_tubel"
  sitibel__izin_seleksi_ibel ||--o{ sitibel__permohonan_ibel : "id_izin_seleksi_ibel"
  sitibel__ref_jenjang_pendidikan |o--o{ sitibel__permohonan_skb : "id_jenjang_pendidikan"
  sitibel__ref_negara ||--o{ sitibel__permohonan_skb : "id_negara_perguruan_tinggi"
  sitibel__ref_penyelenggara |o--o{ sitibel__permohonan_skb : "id_perguruan_tinggi"
  sitibel__izin_seleksi_tubel ||--o{ sitibel__permohonan_tubel : "id_izin_seleksi_tubel"
  sitibel__permohonan_tubel |o--o{ sitibel__perpanjangan_tubel : "id_permohonan_tubel"
  sitibel__ref_jenjang_pendidikan |o--o{ sitibel__pindah_jurusan_ibel : "id_jenjang_pendidikan_baru"
  sitibel__ref_negara ||--o{ sitibel__pindah_jurusan_ibel : "id_negara_perguruan_tinggi_baru"
  sitibel__ref_jenjang_pendidikan ||--o{ sitibel__ref_jurusan_pendidikan : "id_jenjang_pendidikan"
  sitibel__permissions ||--o{ sitibel__role_has_permissions : "permission_id"
  sitibel__roles ||--o{ sitibel__role_has_permissions : "role_id"
  sitibel__telescope_entries ||--o{ sitibel__telescope_entries_tags : "entry_uuid"
  sitibel__ref_jurusan_pendidikan |o..o{ sitibel__izin_seleksi_ibel : "id_jurusan_pendidikan (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__izin_seleksi_ibel : "nip (tebakan)"
  sitibel__ref_jurusan_pendidikan |o..o{ sitibel__izin_seleksi_tubel : "id_jurusan_pendidikan (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__izin_seleksi_tubel : "nip (tebakan)"
  sitibel__ref_jurusan_pendidikan |o..o{ sitibel__permohonan_skb : "id_jurusan_pendidikan (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__permohonan_skb : "nip (tebakan)"
  sitibel__ref_jurusan_pendidikan ||..o{ sitibel__kualifikasi_pendidikan : "id_jurusan_pendidikan (tebakan)"
  master__mst_unit_kerja ||..o{ sitibel__kualifikasi_pendidikan : "id_unit_kerja (tebakan)"
  sitibel__ref_jenjang_pendidikan ||..o{ sitibel__kualifikasi_pendidikan : "id_jenjang_pendidikan (tebakan)"
  datainduk__d_identitas ||..o{ sitibel__penandatangan : "nip (tebakan)"
  sitibel__permohonan_ibel |o..o{ sitibel__pindah_jurusan_ibel : "id_permohonan_ibel (tebakan)"
```
