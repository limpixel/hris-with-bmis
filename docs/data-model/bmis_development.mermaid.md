# ERD `bmis_development`

Dibangkitkan dari dump PostgreSQL 18 tanggal 24 Agustus 2026 (struktur saja, tanpa data). 126 tabel, 71 foreign key yang dideklarasikan, 130 relasi tebakan.

- Garis `--` (solid) = foreign key yang dideklarasikan di database.
- Garis `..` (putus-putus) = relasi **tebakan** dari nama kolom (`id_x`, `x_id`, `nip`). Tidak ada constraint-nya; verifikasi dulu.
- Tabel dari skema lain yang dirujuk ditampilkan ringkas (hanya kolom yang dirujuk).
- Diagram dipecah per skema karena satu diagram berisi seluruh tabel tidak terbaca.

## Daftar isi

- [authorize](#skema-authorize) — 12 tabel
- [monitoring](#skema-monitoring) — 86 tabel
- [olap](#skema-olap) — 8 tabel · OLAP schema for dashboard analytics and reporting - separates analytical queries from transactional workload
- [olap_old](#skema-olap-old) — 15 tabel · OLAP schema for dashboard analytics and reporting - separates analytical queries from transactional workload
- [public](#skema-public) — 5 tabel · standard public schema

## Skema authorize

```mermaid
erDiagram
  authorize__auth_assignment {
    varchar item_name PK
    integer user_id PK, FK
    integer created_at
  }
  authorize__employee {
    integer id PK
    varchar employee_id
    varchar employee_name
    varchar birth_place
    date birth_date
    char education_degree
    varchar education_subject
    char sex "1 - Laki-Laki 2 - Wanita"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    integer id_provinces FK
    integer id_regencies
    integer id_districts
    integer id_villages
    text address
    varchar hp
    varchar office_phone
    varchar extention
    text image_path
    varchar email
    integer regional_office_id
    integer branch_outlet_id
    integer posisi_id
    integer status
    integer supplier_id FK
    varchar division_id FK
    char is_deleted
    smallint division_office_id FK
  }
  authorize__employee_position {
    integer id PK
    integer id_employee FK
    integer id_division FK
    integer id_position FK
    integer id_office
    date start_date
    date end_date
    char unit "1 - Jaringan 2 - Layanan 3 - Bisnis 4 - Non-Bisnis"
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
  }
  authorize__permissions {
    integer id PK
    varchar name
    varchar guard_name
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    varchar label
    varchar module
    varchar sub_module
    varchar type
    smallint is_deleted
    timestamptz deleted_at
    timestamptz created_at
    timestamptz updated_at
    integer created_by
    integer updated_by
  }
  authorize__ref_position {
    integer id PK
    varchar position_name
    varchar position_abbreviation
    integer id_parent
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    varchar position_code
    integer jaringan_layanan "1-Jaringan; 2-Layanan"
    char is_deleted
    char multi_division "0 false, 1 true"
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
    char is_deleted
    integer level_office "1 Kanwil, 2 KU/AU, 3 Pelaksana"
    integer is_pengawas
    integer is_pic "1 Aktif 0 Tidak Aktif"
    integer is_adminunit "1 Aktif 0 Tidak Aktif"
    integer report_approval_stage "1: kepala unit -> 2: kepala kanwil -> 3: direktur"
    jsonb approval_level_mapping "maps office levels to allowed approval stages ->  '{       '1': [3],       '2': "
    smallint is_pelaksana "0: Tidak aktif, 1: Aktif"
    smallint is_btn
    smallint is_bound_by_division
  }
  authorize__role_data_access {
    uuid id PK "UUID primary key for unique identification"
    integer role_id FK "Foreign key to authorize.role table"
    varchar module "Module name (e.g., official_report, work_request, maintenance)"
    varchar sub_module "Sub-module name (e.g., investigation, approval for official_report)"
    varchar access_type "Type of access (view, edit, delete, approve, export, print)"
    varchar scope "Data scope (own, own_office, child_offices, all_offices)"
    bool is_active "Whether this permission is currently active"
    timestamp created_time "Timestamp when record was created"
    integer created_by FK "User ID who created this record"
    timestamp updated_time "Timestamp when record was last updated"
    integer updated_by FK "User ID who last updated this record"
    char is_deleted "Soft delete flag (0=active, 1=deleted)"
  }
  authorize__role_has_permissions {
    integer permission_id FK
    integer role_id FK
    smallint can_view
    smallint can_edit
    varchar condition_field
    varchar condition_op
    varchar condition_value
    varchar view_condition_field
    varchar view_condition_op
    varchar view_condition_value
    integer id PK
    smallint is_deleted
    timestamptz deleted_at
    timestamptz created_at
    timestamptz updated_at
    integer created_by
    integer updated_by
  }
  authorize__role_item {
    integer id PK
    bigint role_id PK, FK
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
  authorize__role_permission_conditions {
    integer id PK
    integer rhp_id FK
    varchar mode
    varchar field
    varchar op
    varchar value
    smallint sort_order
    smallint is_deleted
    timestamptz deleted_at
    timestamptz created_at
    timestamptz updated_at
    integer created_by
    integer updated_by
  }
  authorize__user {
    integer id PK
    varchar username
    varchar auth_key
    varchar password_hash
    varchar confirmation_token
    integer status
    smallint superadmin
    integer created_at
    integer updated_at
    varchar registration_ip
    varchar bind_to_ip
    varchar email
    smallint email_confirmed
    integer flag_user "1 => Pegawai, 2 => WP, 3 => PPAT / Notaris"
    varchar id_user
    integer id_employee FK
    bigint role_id FK
    char is_deleted
    char man_pengguna "1 Yes 0 No"
    integer level_superadmin
  }
  authorize__user_visit_log {
    integer id PK
    varchar token
    varchar ip
    char language
    varchar user_agent
    integer user_id FK
    integer visit_time
    varchar browser
    varchar os
  }
  monitoring__ref_cities {
    integer created_by
    integer updated_by
  }
  monitoring__file_backup {
    integer backed_up_by
  }
  monitoring__work_request_items {
    integer negotiated_by_employee_id
  }
  monitoring__ref_provinces {
    uuid id PK
    integer created_by
    integer updated_by
  }
  monitoring__work_requests {
    integer technician_approval_id
    integer unit_head_employee_id
    integer unit_head_approval_id
    integer estimator_employee_id
    integer checker_employee_id
    integer worker_employee_id
    integer tenant_approval_id
  }
  monitoring__work_request_employees {
    integer employee_id
  }
  monitoring__official_report_employee {
    integer employee_id PK
  }
  monitoring__ref_supplier {
    integer id PK
  }
  monitoring__ref_division {
    integer id PK
  }
  monitoring__ref_division_office {
    integer id PK
  }
  monitoring__ref_office_btn {
    integer employee_id
  }
  monitoring__activity_log {
    integer user_id
  }
  monitoring__building_maintenance_maintainer {
    integer employee_id
  }
  monitoring__equipment {
    integer employee_id
  }
  monitoring__fixed_asset {
    integer employee_id
  }
  monitoring__work_request_schedule_members {
    integer position_id
    bigint employee_id
  }
  authorize__user |o--o{ authorize__role_data_access : "created_by"
  authorize__role ||--o{ authorize__role_data_access : "role_id"
  authorize__user |o--o{ authorize__role_data_access : "updated_by"
  authorize__role_has_permissions ||--o{ authorize__role_permission_conditions : "rhp_id"
  authorize__user |o--o{ monitoring__ref_cities : "created_by"
  authorize__user |o--o{ monitoring__ref_cities : "updated_by"
  authorize__user |o--o{ monitoring__file_backup : "backed_up_by"
  authorize__employee |o--o{ monitoring__work_request_items : "negotiated_by_employee_id"
  authorize__user |o--o{ monitoring__ref_provinces : "created_by"
  authorize__user |o--o{ monitoring__ref_provinces : "updated_by"
  authorize__employee |o--o{ monitoring__work_requests : "checker_employee_id"
  authorize__employee ||--o{ monitoring__work_request_employees : "employee_id"
  authorize__employee |o--o{ monitoring__work_requests : "estimator_employee_id"
  authorize__employee |o--o{ monitoring__work_requests : "technician_approval_id"
  authorize__employee |o--o{ monitoring__work_requests : "tenant_approval_id"
  authorize__employee |o--o{ monitoring__work_requests : "unit_head_employee_id"
  authorize__employee |o--o{ monitoring__work_requests : "unit_head_approval_id"
  authorize__employee |o--o{ monitoring__work_requests : "worker_employee_id"
  authorize__employee ||--o{ monitoring__official_report_employee : "employee_id"
  authorize__user ||..o{ authorize__auth_assignment : "user_id (tebakan)"
  monitoring__ref_provinces |o..o{ authorize__employee : "id_provinces (tebakan)"
  monitoring__ref_supplier |o..o{ authorize__employee : "supplier_id (tebakan)"
  monitoring__ref_division |o..o{ authorize__employee : "division_id (tebakan)"
  monitoring__ref_division_office |o..o{ authorize__employee : "division_office_id (tebakan)"
  authorize__employee ||..o{ authorize__employee_position : "id_employee (tebakan)"
  monitoring__ref_division |o..o{ authorize__employee_position : "id_division (tebakan)"
  authorize__ref_position ||..o{ authorize__employee_position : "id_position (tebakan)"
  authorize__permissions ||..o{ authorize__role_has_permissions : "permission_id (tebakan)"
  authorize__role ||..o{ authorize__role_has_permissions : "role_id (tebakan)"
  authorize__role ||..o{ authorize__role_item : "role_id (tebakan)"
  authorize__employee |o..o{ authorize__user : "id_employee (tebakan)"
  authorize__role |o..o{ authorize__user : "role_id (tebakan)"
  authorize__user |o..o{ authorize__user_visit_log : "user_id (tebakan)"
  authorize__employee |o..o{ monitoring__ref_office_btn : "employee_id (tebakan)"
  authorize__user ||..o{ monitoring__activity_log : "user_id (tebakan)"
  authorize__employee ||..o{ monitoring__building_maintenance_maintainer : "employee_id (tebakan)"
  authorize__employee |o..o{ monitoring__equipment : "employee_id (tebakan)"
  authorize__employee |o..o{ monitoring__fixed_asset : "employee_id (tebakan)"
  authorize__ref_position |o..o{ monitoring__work_request_schedule_members : "position_id (tebakan)"
  authorize__employee |o..o{ monitoring__work_request_schedule_members : "employee_id (tebakan)"
```

## Skema monitoring

```mermaid
erDiagram
  monitoring__ref_office_btn {
    integer id PK
    varchar office_code
    varchar office_name
    integer id_office_type FK
    integer id_office_class FK
    integer id_office_type_2 FK
    varchar parent_office_code
    varchar region_office_code
    char status "1 - Milik 2 - Sewa 3 - HG Pakai Bangunan"
    integer employee_id FK
    varchar contact_employee
    integer employee_building_id
    varchar contact_employee_building
    varchar area
    varchar coordinat_longitute
    varchar photo
    text description
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "0 - False 1 - True"
    varchar coordinat_latitude
    char add_on_divisi "1 Aktif 0 Non-Aktif"
    integer jumlah_lantai
    integer ref_building_classification_id
    bool use_shift_system
    text address
    uuid ref_province_id FK
    uuid ref_city_id FK
  }
  monitoring__activity_log {
    bigint id PK
    integer user_id FK
    varchar username
    varchar action_type
    varchar resource
    varchar resource_id
    text description
    jsonb old_value
    jsonb new_value
    inet ip_address
    text user_agent
    uuid request_id FK
    timestamptz created_at
  }
  monitoring__building_maintenance {
    integer id PK
    integer ref_office_id FK
    varchar pic
    varchar supervisor
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    varchar ref_maintenance_categories_id
    integer outlet_no
    integer ref_divisi_id
    varchar leader
    varchar maintainer
    integer is_automate
  }
  monitoring__building_maintenance_cek {
    integer id PK
    integer_CONSTRAINT_building_maintenance_cek_building_maintenance_location_not_null building_maintenance_location_id FK
    integer division_id FK
    integer location_id FK
    integer equipment_id FK
    integer form_cek_id FK
    integer condition_id FK
    date date
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    integer building_maintenance_location_plan_id FK
    text notes
    text image_before
    text image_after
  }
  monitoring__building_maintenance_import_item {
    bigint id PK
    integer job_id FK
    integer source_row
    varchar action
    integer bm_id
    integer bml_id
    integer plan_id
    timestamp_without_time_zone created_time
  }
  monitoring__building_maintenance_import_job {
    integer id PK
    varchar file_name
    varchar file_path
    varchar file_type
    varchar status
    smallint progress_percent
    integer total_rows
    integer success_rows
    integer failed_rows
    integer bm_created
    integer bml_created
    integer plan_created
    integer plan_updated
    jsonb error_payload
    text error_message
    integer created_by
    timestamp_without_time_zone created_time
    timestamp_without_time_zone updated_time
    char is_deleted
  }
  monitoring__building_maintenance_location {
    bigint id PK
    integer building_maintenance_id FK
    integer location_id FK
    integer equipment_categories_id FK
    integer equipment_types_id
    integer equipment_id FK
    date start_date
    date end_date
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    integer floor_id FK "relation to ref_floor"
    integer frequency "1.Daily, 2.Week, 3.Month, 4.Quarter, 5.Semester, 6.Anually, 7.Reactive"
    integer lembur "1 Iya 0 Tidak"
    text lembur_date
    smallint skip_weekend "0: Generate plans for all days, 1: Skip weekends (Saturday/Sunday)"
  }
  monitoring__building_maintenance_location_plan {
    integer id PK
    integer_CONSTRAINT_building_maintenance_locati_building_maintenance_locat_not_null building_maintenance_location_id FK
    date plan_date
    timestamp_without_time_zone action_date
    varchar status "1=Waiting Approval, 2=On Progress, 3=finish"
    varchar approval "1=Approve, 2=Disapprove"
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    text note
    text image_before
    text image_after
    timestamp_without_time_zone finish_date
  }
  monitoring__building_maintenance_location_plan_images {
    integer id PK
    varchar name
    varchar size
    varchar type
    text base64
    integer_CONSTRAINT_building_maintenance_locat_building_maintenance_locat_not_null1 building_maintenance_location_plan_id FK
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
  }
  monitoring__building_maintenance_maintainer {
    integer id PK
    integer_CONSTRAINT_building_maintenance_maintaine_building_maintenance_id_not_null building_maintenance_id FK
    integer employee_id FK
    smallint checked
  }
  monitoring__complaint_cek {
    integer id PK
    integer complaint_id
    integer division_id FK
    integer location_id FK
    varchar equipment_id FK
    integer form_cek_id FK
    integer condition_id FK
    date date
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    integer complaint_maintain_plan_id
    text notes
  }
  monitoring__complaint_feedback {
    bigint id PK
    integer complaint_id FK
    integer plan_id FK
    integer satisfaction
    text notes
    integer feedback_by
    timestamptz feedback_time
    integer created_by
    timestamptz created_time
    char is_deleted
  }
  monitoring__complaint_handling {
    integer id PK
    integer complainted_by
    integer office_id FK
    integer location_id FK
    varchar equipment_category_id FK
    varchar equipment_type_id
    varchar equipment_id FK
    integer problem_category_id FK
    integer problem_id FK
    text notes
    timestamp_with_time_zone complainted_time
    varchar supervisor
    integer maintenance_category_id FK
    timestamp_with_time_zone handled_time
    varchar maintainer
    integer status "1.New, 2.Maintain Planned, 3.Waiting Approval, 4.Finish"
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    integer floor_id FK
    varchar leader
    integer ref_divisi_id
    varchar file
    varchar complain_division
  }
  monitoring__complaint_maintenance_plan {
    integer id PK
    integer complaint_id
    timestamp_without_time_zone plan_date
    timestamp_with_time_zone progress_date
    text notes
    integer status "1.Finish, 2.On Progress"
    integer approval "1.Setuju, 2.Tidak Setuju"
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    varchar image_after
    varchar image_before
    timestamp_with_time_zone finish_date
  }
  monitoring__complaint_maintenance_plan_image {
    integer id PK
    integer_CONSTRAINT_complaint_maintenance_plan__complaint_maintenance_plan_not_null complaint_maintenance_plan_id FK
    varchar name
    varchar size
    varchar type
    text base64
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    text path
  }
  monitoring__content_settings {
    uuid id PK
    text content
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    varchar type
    varchar type_content
  }
  monitoring__equipment {
    integer id PK
    integer equipment_sub_type_id
    integer equipment_brand_id
    varchar equipment_name
    integer equipment_number
    integer supplier_id FK
    date purchased_date
    varchar capacity
    numeric price
    integer room_id
    date installation_date
    date warranty_start_date
    date warranty_end_date
    text description
    text file
    integer status_id
    timestamp_with_time_zone createdtime
    integer createdby
    timestamp_with_time_zone updatedtime
    integer updatedby
    char is_deleted "1 : Deleted"
    varchar catatan
    integer id_division_office FK
    integer is_operational
    integer category_asset_id
    varchar asset_code
    integer employee_id FK
    integer last_office_id
    integer last_floor_id
    integer last_room_id
    text last_photo
    integer book_value
    integer pic_id
    integer asset_status
    date rent_start_date
    date rent_end_date
  }
  monitoring__equipment_incoming {
    integer id PK
    integer building_maintenance_from_id
    integer building_maintenance_to_id
    integer pic_id
    timestamp_with_time_zone order_time
    varchar order_number
    text notes
    varchar bast_number
    timestamp_with_time_zone bast_date
    varchar bast_file
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    integer supplier_id FK
  }
  monitoring__equipment_incoming_sub {
    integer id PK
    integer equipment_incoming_id FK
    integer total_equipment_in
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    varchar nama_barang
    integer inventaris_satuan_id FK
    varchar kode_barang
  }
  monitoring__equipment_location_history {
    integer id PK
    integer equipment_id FK
    integer office_id
    integer floor_id FK
    integer room_id
    text photo
    integer created_by
    timestamptz created_at
  }
  monitoring__equipment_status_audit {
    bigint id PK
    integer equipment_id FK
    smallint old_status
    smallint new_status
    timestamptz changed_at
    integer changed_by
    char is_deleted
  }
  monitoring__file_backup {
    integer id PK
    varchar local_path UK
    varchar gcs_object
    varchar gcs_bucket
    varchar mime_type
    bigint size_bytes
    char sha256
    timestamp_without_time_zone original_mtime
    timestamp_without_time_zone backed_up_at
    integer backed_up_by FK
    varchar source
  }
  monitoring__fixed_asset {
    integer id PK
    integer equipment_sub_type_id
    integer equipment_brand_id
    varchar equipment_name
    integer equipment_number
    integer supplier_id FK
    date purchased_date
    varchar capacity
    numeric price
    integer room_id
    date installation_date
    date warranty_start_date
    date warranty_end_date
    text description
    text file
    integer status_id
    timestamptz createdtime
    integer createdby
    timestamptz updatedtime
    integer updatedby
    char is_deleted
    varchar catatan
    integer id_division_office FK
    integer category_asset_id
    varchar asset_code UK
    integer employee_id FK
    integer last_office_id
    integer last_floor_id
    integer last_room_id
    text last_photo
    integer is_operational
    integer book_value
    integer pic_id
    integer asset_status
    date rent_start_date
    date rent_end_date
  }
  monitoring__ref_location {
    integer id PK
    varchar location_name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    integer id_office
    varchar code_location
    integer id_floor FK
    integer id_division_office FK
  }
  monitoring__inventory {
    integer id PK
    integer stock
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    varchar kode_barang UK
  }
  monitoring__job_request {
    uuid id PK
    integer requested_by
    integer office_id
    integer location_id FK
    varchar equipment_category_id FK
    varchar equipment_type_id
    varchar equipment_id FK
    integer problem_category_id FK
    integer problem_id FK
    text notes
    timestamp_with_time_zone requested_time
    varchar supervisor
    integer maintenance_category_id FK
    timestamp_with_time_zone handled_time
    varchar maintainer
    integer status "1.New, 2.Maintain Planned, 3.Waiting Approval, 4.Finish"
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    integer floor_id FK
    varchar leader
    integer ref_divisi_id
    varchar file
    varchar request_division
  }
  monitoring__letter_of_assignment {
    uuid id PK
    integer plan_id
    public_plan_type_data plan_type
    integer building_maintenance_location_id FK
    integer letter_number
    varchar office_code
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
  }
  monitoring__letter_of_assignment_job_description {
    uuid id PK
    varchar job_description
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    varchar letter_of_assignment_id FK
  }
  monitoring__licenses_and_certificates_management {
    uuid id PK
    integer ref_office_id
    integer_CONSTRAINT_licenses_and_certificates_m_ref_types_licenses_and_cer_not_null ref_types_licenses_and_certificates
    integer status
    text number_licenses
    text issuing_organization
    date issue_date
    date end_date
    date reminder_date
    text note
    text file
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    date renewal_plan_date
    date renewal_finish_date
  }
  monitoring__meter_reading {
    uuid id PK
    integer ref_office_id
    integer location_id FK
    integer tipe_meter_id FK
    integer equipment_id FK
    integer month
    integer year
    timestamp_without_time_zone reading_date
    real reading_before
    real reading_after
    text note
    text file
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    text serial_number
  }
  monitoring__official_report {
    uuid id PK
    text title
    integer number_report
    varchar number_report2
    date date_report
    integer ref_office_id_1
    integer ref_office_id_1_unit
    integer ref_office_id_2_unit
    timestamptz request_date
    integer id_employee_1_approval
    integer id_employee_2_approval
    integer kepala_unit_id_approval
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    varchar approval_1
    varchar approval_2
    varchar approval_3
    char is_completion_report "Flag to indicate if this is a work completion report: 0 = Regular report, 1 = Co"
    varchar report_category
    jsonb genset_data
  }
  monitoring__official_report_employee {
    uuid official_report_id PK, FK
    integer employee_id PK, FK
    char role PK
    timestamp created_time
    integer created_by
    timestamp updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__official_report_investigation {
    uuid id PK
    uuid official_report_id FK
    text title
    text note
    integer condition_equipment
    text condition_other
    text file
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    text description
  }
  monitoring__official_report_investigation_file {
    uuid id PK
    uuid investigation_id FK
    text file_path
    varchar file_name
    varchar file_type
    integer file_size
    text description "Keterangan/description for each individual file"
    integer display_order "Order of files for display purposes"
    timestamp created_time
    integer created_by
    timestamp updated_time
    integer updated_by
    char is_deleted
    text follow_up_action
  }
  monitoring__ref_apd_type {
    integer id PK
    varchar name
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__ref_brand {
    integer id PK
    varchar merk
    timestamp_without_time_zone createdtime
    integer createdby
    timestamp_without_time_zone updatedtime
    integer updatedby
    char is_deleted "1 : Deleted"
  }
  monitoring__ref_building_classification {
    integer id PK
    varchar name
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "1 : Deleted"
    integer floor_start
    integer floor_end
  }
  monitoring__ref_cities {
    uuid id PK
    uuid province_id FK
    varchar code
    varchar name
    varchar type
    timestamp created_time
    timestamp updated_time
    integer created_by FK
    integer updated_by FK
    char is_deleted
  }
  monitoring__ref_condition {
    integer id PK
    integer divisi_id
    integer maintenance_categories_id FK
    integer sub_categories_equipment_id FK
    integer status
    varchar name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    varchar type_equipment_id FK
    bool is_normal
  }
  monitoring__ref_division {
    integer id PK
    varchar division_name
    timestamp_without_time_zone createdtime
    integer createdby
    timestamp_without_time_zone updatedtime
    integer updatedby
    char is_deleted "1 : Deleted"
    char maintenance_group "1 Yes 0 No"
  }
  monitoring__ref_division_office {
    integer id PK
    integer id_office
    integer id_floor FK
    varchar name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    integer status
  }
  monitoring__ref_equipment_categories {
    integer id PK
    varchar name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
  }
  monitoring__ref_floor {
    integer id PK
    varchar name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    integer id_office
  }
  monitoring__ref_form_cek {
    integer id PK
    integer maintenance_category_id FK
    integer division_id FK
    integer sub_categories_equipment_id FK
    varchar description
    integer status
    char is_deleted
    varchar type_equipment_id FK
  }
  monitoring__ref_frequency {
    integer id PK
    varchar name
    timestamp_without_time_zone createdtime
    integer createdby
    timestamp_without_time_zone updatedtime
    integer updatedby
    char is_deleted "1 : Deleted"
  }
  monitoring__ref_inventaris_satuan {
    integer id PK
    varchar name
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "1 : Deleted"
  }
  monitoring__ref_maintenance_categories {
    integer id PK
    varchar name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
    integer id_division FK
    char maintenance_categories_for "1 Komplain 0 PM Plan"
    integer is_asset_checklist
  }
  monitoring__ref_office_class {
    integer id PK
    varchar office_class
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "1 : Deleted"
  }
  monitoring__ref_office_time {
    integer id PK
    varchar time_name
    time_without_time_zone start_time
    time_without_time_zone end_time
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted "1 : Deleted"
  }
  monitoring__ref_office_type {
    integer id PK
    varchar office_type
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    varchar office_type_abbreviation
    char is_deleted
    char level_office_type "0 KCP 1 Cabang 2 Wilayah 3 Pusat"
  }
  monitoring__ref_office_type_2 {
    integer id PK
    varchar office_type_2
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted
  }
  monitoring__ref_problem {
    integer id PK
    integer problem_category_id FK
    varchar name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__ref_problem_categories {
    integer id PK
    varchar name
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    integer id_division FK
  }
  monitoring__ref_provinces {
    uuid id PK
    varchar code UK
    varchar name
    varchar capital
    timestamp created_time
    timestamp updated_time
    integer created_by FK
    integer updated_by FK
    char is_deleted
  }
  monitoring__ref_sla_parameters {
    uuid id PK
    smallint module_type
    integer maintenance_category_id FK
    integer license_certificate_type_id
    varchar label
    integer duration
    varchar time_unit
    smallint priority
    text description
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__ref_sub_categories_equipment {
    integer id PK
    integer equipment_category_id FK
    varchar name
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "0 - False 1 - True"
  }
  monitoring__ref_supplier {
    integer id PK
    varchar name
    text address
    varchar pic
    varchar phone
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__ref_tipe_meter {
    integer id PK
    varchar name
    uuid type_calculation_meter
    real skala
    integer type_equipment_id FK
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "1. Liter, 2. M3, 3. Meter"
    varchar serial_number
    numeric price_idr
  }
  monitoring__ref_type_equipment {
    integer id PK
    integer equipment_sub_category_id
    varchar name
    varchar type_equipment_code
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "0 - False 1 - True"
    integer frequency
    text maintenance_categories_id FK
  }
  monitoring__ref_types_licenses_and_certificates {
    integer id PK
    varchar name
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "1 : Deleted"
  }
  monitoring__ref_types_meter_calculation {
    uuid id PK
    varchar name
    integer createdby
    timestamp_without_time_zone createdtime
    integer updatedby
    timestamp_without_time_zone updatedtime
    char is_deleted "1 : Deleted"
  }
  monitoring__st_category {
    integer id PK
    varchar name
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__st_inspection {
    integer id PK
    integer office_id
    integer division_office_id FK
    smallint period_month
    smallint period_year
    varchar status
    integer submitted_by
    timestamptz submitted_at
    integer approved_by
    timestamptz approved_at
    text rejected_reason
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__st_inspection_line {
    integer id PK
    integer inspection_id FK
    varchar line_type
    integer ref_id
    varchar prev_condition
    varchar current_condition
    text note
    integer actual_stock
    integer system_stock
    varchar stock_status
    bool is_filled
    uuid ref_work_request_id
    integer ref_restock_id
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
  }
  monitoring__st_k3_item {
    integer id PK
    varchar k3_code
    varchar apd_type
    varchar size
    integer quantity
    integer unit_of_measure_id
    integer office_id
    integer division_office_id FK
    date purchased_date
    date expiry_date
    bool is_lost
    text photo
    text notes
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
    integer apd_type_id FK
    integer floor_id FK
    integer location_id FK
  }
  monitoring__st_mandatory_tool {
    integer id PK
    varchar name
    integer category_id FK
    integer unit_of_measure_id
    integer min_quantity
    integer sort_order
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__st_receiving {
    integer id PK
    date receiving_date
    varchar item_type
    integer item_id
    integer quantity
    integer office_id
    integer floor_id FK
    integer location_id FK
    text photo
    text notes
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__st_request {
    integer id PK
    varchar request_number
    varchar request_kind
    integer office_id
    integer division_office_id FK
    integer requested_by
    date request_date
    varchar status
    integer approved_by
    timestamptz approved_at
    text rejected_reason
    text notes
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
    integer floor_id FK
    integer location_id FK
  }
  monitoring__st_request_item {
    integer id PK
    integer request_id FK
    varchar item_ref_type
    integer ref_id
    varchar item_name
    integer quantity
    integer unit_of_measure_id
    varchar reason
    text note
    timestamptz created_time
    integer created_by
  }
  monitoring__st_supply_item {
    integer id PK
    varchar item_code
    varchar name
    integer unit_of_measure_id
    integer min_stock
    integer critical_stock
    integer current_stock
    numeric avg_cost
    integer office_id
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
    integer division_office_id FK
  }
  monitoring__st_supply_item_equipment_type {
    integer id PK
    integer supply_item_id FK
    integer type_equipment_id FK
    timestamptz created_time
    integer created_by
  }
  monitoring__st_supply_stock_movement {
    integer id PK
    integer supply_item_id FK
    date movement_date
    varchar movement_type
    integer quantity
    numeric unit_cost
    varchar supplier
    integer ref_request_id
    text note
    integer resulting_stock
    numeric resulting_avg_cost
    timestamptz created_time
    integer created_by
    integer supplier_id FK
    numeric total_cost
    text attachment
    varchar recipient
  }
  monitoring__st_tool {
    integer id PK
    varchar tool_code
    varchar name
    integer category_id FK
    varchar brand
    varchar type
    integer unit_of_measure_id
    varchar tracking_mode
    integer quantity
    integer division_office_id FK
    integer office_id
    numeric price
    date purchased_date
    date delivery_date
    date received_date
    date warranty_end_date
    integer economic_life_months
    text notes
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
    integer brand_id FK
    text photos
    integer mandatory_tool_id FK
  }
  monitoring__st_tool_unit {
    integer id PK
    integer tool_id FK
    varchar serial_number
    varchar qr_code
    varchar condition
    integer office_id
    text final_photo
    timestamptz created_time
    integer created_by
    timestamptz updated_time
    integer updated_by
    char is_deleted
    integer floor_id FK
    integer location_id FK
  }
  monitoring__submission_equipment {
    integer id PK
    integer building_maintenance_to_id
    integer pic_requestor_id
    timestamp_with_time_zone exit_time
    varchar filling_number
    integer status
    text notes_requestor
    varchar street_letter_number
    varchar street_letter_file
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    timestamp_with_time_zone pickup_time
    integer approval_by
    integer pic_pickup_id
    integer location_id FK
  }
  monitoring__submission_equipment_sub {
    integer id PK
    integer submission_equipment_id FK
    integer total_equipment_out
    text notes
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    integer inventaris_satuan_id FK
    varchar nama_barang
    varchar kode_barang
    integer stock_history
    text equipment_incoming_notes
  }
  monitoring__submission_report {
    uuid id PK
    integer ref_office_id
    integer type_office
    integer month
    integer year
    integer divisi_id
    text ref_maintenance_categories
    integer lembur
    timestamp_without_time_zone request_date
    text file_request_excel
    text file_request_pdf
    integer status
    integer kepala_unit_id
    timestamp_without_time_zone kepala_unit_date
    integer kepala_kanwil_id
    timestamp_without_time_zone kepala_kanwil_date
    integer direktur_id
    timestamp_without_time_zone direktur_date
    integer type_report
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
  }
  monitoring__tmp_pegawai {
    varchar NIP
    varchar Nama Pegawai *
    varchar Nomor Telepon *
    varchar Alamat Email *
    varchar Kantor Wilayah
    varchar office_name
    varchar Perusahaan *
    varchar Posisi / Jabatan *
    varchar Nama Divisi *
    varchar Role *
    varchar Status *
    varchar Nama Pengguna *
    varchar Kata Sandi *
    varchar Konfirmasi Kata Sandi *
  }
  monitoring__uploaded_file {
    bigint id PK
    varchar local_path UK
    bigint file_size
    timestamp_without_time_zone file_mtime
    timestamp_without_time_zone registered_at
  }
  monitoring__user_guide {
    uuid id PK
    varchar name
    text content
    timestamp_without_time_zone created_time
    integer created_by
    timestamp_without_time_zone updated_time
    integer updated_by
    char is_deleted
    varchar type
  }
  monitoring__work_request_documents {
    uuid id PK
    uuid work_request_id FK
    varchar document_type
    varchar file_path
    varchar letter_number
    varchar office_code
    text perihal
    timestamp_without_time_zone created_time
    timestamp_without_time_zone updated_time
    integer created_by
  }
  monitoring__work_request_employees {
    uuid id PK
    uuid work_request_id FK "Reference to work request"
    integer employee_id FK "Reference to employee"
    varchar role "Employee role in work request: requester or technician"
    timestamp created_time
    timestamp updated_time
    integer created_by
    integer updated_by
    char is_deleted
  }
  monitoring__work_request_items {
    uuid id PK
    uuid work_request_id FK "Foreign key reference to work_requests table"
    integer item_sequence_number "Sequential number for ordering items within a work request"
    text item_description "Detailed description of the work item"
    numeric quantity "Kuantitas dalam unit pengukuran (volume, berat, dll)"
    integer total_items "Jumlah barang/item yang diminta"
    integer unit_of_measurement_id FK "Foreign key reference to ref_inventaris_satuan table"
    numeric unit_price "Price per unit (supports decimal values for currency)"
    timestamp created_time
    timestamp updated_time
    integer created_by
    integer updated_by
    char is_deleted "Soft delete flag: 0=Active, 1=Deleted"
    numeric negotiated_unit_price "Harga satuan hasil negosiasi (tidak boleh lebih dari unit_price)"
    integer negotiated_by_employee_id FK "Employee yang melakukan negosiasi harga"
    timestamp negotiated_at "Waktu negosiasi harga dilakukan"
    text negotiation_notes "Catatan negosiasi harga per item"
    numeric total_price
    varchar negotiated_type
  }
  monitoring__work_request_schedule_members {
    uuid id PK
    uuid schedule_id
    integer member_sequence
    varchar member_name
    varchar member_role
    text member_task
    timestamp_without_time_zone created_time
    timestamp_without_time_zone updated_time
    integer created_by
    integer updated_by
    char is_deleted
    integer position_id FK
    bigint employee_id FK
  }
  monitoring__work_request_schedules {
    uuid id PK
    uuid work_request_id FK
    date start_date
    date end_date
    text notes
    varchar assignment_letter_number
    date assignment_letter_date
    timestamp_without_time_zone created_time
    timestamp_without_time_zone updated_time
    integer created_by
    integer updated_by
    char is_deleted
    integer location_id FK
  }
  monitoring__work_requests {
    uuid id PK
    uuid official_report_id FK
    varchar work_request_number UK "Unique work request identifier number"
    date request_date "Date when the work request was submitted"
    text requester_description "Detailed description provided by the requester"
    char technician_approval_status "Technician approval status: A=APPROVED, R=REJECTED, P=PENDING"
    integer technician_approval_id FK
    integer unit_head_employee_id FK "Foreign key reference to employee table - unit head who received/approved"
    char unit_head_approval_status "Unit head approval status: A=APPROVED, R=REJECTED, P=PENDING"
    integer unit_head_approval_id FK
    varchar urgency_level "Work request priority: HIGH, MEDIUM, LOW"
    integer estimator_employee_id FK "Foreign key reference to employee table - cost estimator"
    varchar cost_charged_to "Department or entity responsible for costs"
    varchar estimated_work_duration "Estimated time required to complete the work"
    integer checker_employee_id FK "Foreign key reference to employee table - quality checker"
    date check_date "Date when work was inspected"
    time check_time "Time when work was inspected"
    integer worker_employee_id FK "Foreign key reference to employee table - person who performed the work"
    date work_completion_date "Date when work was completed"
    time work_completion_time "Time when work was completed"
    text work_request_notes "Additional notes or comments about the work request"
    char tenant_approval_status "Tenant approval status: A=APPROVED, R=REJECTED, P=PENDING"
    integer tenant_approval_id FK
    timestamp created_time
    timestamp updated_time
    integer created_by
    integer updated_by
    char is_deleted "Soft delete flag: 0=Active, 1=Deleted"
    char estimator_approval_status "Status persetujuan estimator: A=Approved, R=Rejected, P=Pending"
    text estimator_approval_notes "Catatan persetujuan dari estimator"
    uuid work_completion_report_id FK "Reference to official_report for work completion (berita acara)"
    numeric management_fee
    numeric management_fee_rate
    numeric ppn
    numeric ppn_rate
    numeric pph
    numeric pph_rate
    text nego_notes
    varchar nego_approver_name
    date nego_finalization_date
    varchar nego_result
    varchar rekening_number
    varchar rekening_name
    varchar rekening_bank
    integer nego_approver_position
  }
  authorize__user {
    integer id PK
  }
  authorize__employee {
    integer id PK
    integer id_provinces
    integer supplier_id
    varchar division_id
    smallint division_office_id
  }
  authorize__employee_position {
    integer id_division
  }
  authorize__ref_position {
    integer id PK
  }
  olap__dim_office {
    integer office_type_id
    integer office_class_id
    integer province_id
    integer city_id
  }
  olap_old__dim_location {
    integer floor_id
    integer division_office_id
  }
  olap_old__dim_office {
    integer office_type_id
    integer office_class_id
    integer province_id
    integer city_id
  }
  olap_old__fact_complaint {
    integer problem_category_id
    integer problem_id
  }
  monitoring__ref_office_btn ||--o{ monitoring__building_maintenance : "ref_office_id"
  monitoring__ref_provinces ||--o{ monitoring__ref_cities : "province_id"
  monitoring__complaint_handling ||--o{ monitoring__complaint_feedback : "complaint_id"
  monitoring__complaint_maintenance_plan |o--o{ monitoring__complaint_feedback : "plan_id"
  monitoring__ref_floor |o--o{ monitoring__complaint_handling : "floor_id"
  monitoring__ref_location |o--o{ monitoring__complaint_handling : "location_id"
  monitoring__ref_office_btn ||--o{ monitoring__complaint_handling : "office_id"
  monitoring__building_maintenance_import_job ||--o{ monitoring__building_maintenance_import_item : "job_id"
  authorize__user |o--o{ monitoring__ref_cities : "created_by"
  authorize__user |o--o{ monitoring__ref_cities : "updated_by"
  authorize__user |o--o{ monitoring__file_backup : "backed_up_by"
  monitoring__official_report_investigation ||--o{ monitoring__official_report_investigation_file : "investigation_id"
  authorize__employee |o--o{ monitoring__work_request_items : "negotiated_by_employee_id"
  authorize__user |o--o{ monitoring__ref_provinces : "created_by"
  authorize__user |o--o{ monitoring__ref_provinces : "updated_by"
  monitoring__official_report |o--o{ monitoring__work_requests : "work_completion_report_id"
  authorize__employee |o--o{ monitoring__work_requests : "checker_employee_id"
  authorize__employee ||--o{ monitoring__work_request_employees : "employee_id"
  monitoring__work_requests ||--o{ monitoring__work_request_employees : "work_request_id"
  authorize__employee |o--o{ monitoring__work_requests : "estimator_employee_id"
  monitoring__ref_inventaris_satuan |o--o{ monitoring__work_request_items : "unit_of_measurement_id"
  monitoring__work_requests ||--o{ monitoring__work_request_items : "work_request_id"
  monitoring__official_report ||--o{ monitoring__work_requests : "official_report_id"
  authorize__employee |o--o{ monitoring__work_requests : "technician_approval_id"
  authorize__employee |o--o{ monitoring__work_requests : "tenant_approval_id"
  authorize__employee |o--o{ monitoring__work_requests : "unit_head_employee_id"
  authorize__employee |o--o{ monitoring__work_requests : "unit_head_approval_id"
  authorize__employee |o--o{ monitoring__work_requests : "worker_employee_id"
  authorize__employee ||--o{ monitoring__official_report_employee : "employee_id"
  monitoring__official_report ||--o{ monitoring__official_report_employee : "official_report_id"
  monitoring__ref_cities |o--o{ monitoring__ref_office_btn : "ref_city_id"
  monitoring__ref_provinces |o--o{ monitoring__ref_office_btn : "ref_province_id"
  monitoring__st_inspection ||--o{ monitoring__st_inspection_line : "inspection_id"
  monitoring__st_request ||--o{ monitoring__st_request_item : "request_id"
  monitoring__st_supply_item ||--o{ monitoring__st_supply_item_equipment_type : "supply_item_id"
  monitoring__st_supply_item ||--o{ monitoring__st_supply_stock_movement : "supply_item_id"
  monitoring__st_tool ||--o{ monitoring__st_tool_unit : "tool_id"
  monitoring__ref_provinces |o..o{ authorize__employee : "id_provinces (tebakan)"
  monitoring__ref_supplier |o..o{ authorize__employee : "supplier_id (tebakan)"
  monitoring__ref_division |o..o{ authorize__employee : "division_id (tebakan)"
  monitoring__ref_division_office |o..o{ authorize__employee : "division_office_id (tebakan)"
  monitoring__ref_division |o..o{ authorize__employee_position : "id_division (tebakan)"
  monitoring__ref_office_type ||..o{ monitoring__ref_office_btn : "id_office_type (tebakan)"
  monitoring__ref_office_class |o..o{ monitoring__ref_office_btn : "id_office_class (tebakan)"
  monitoring__ref_office_type_2 |o..o{ monitoring__ref_office_btn : "id_office_type_2 (tebakan)"
  authorize__employee |o..o{ monitoring__ref_office_btn : "employee_id (tebakan)"
  authorize__user ||..o{ monitoring__activity_log : "user_id (tebakan)"
  monitoring__st_request |o..o{ monitoring__activity_log : "request_id (tebakan)"
  monitoring__building_maintenance_location ||..o{ monitoring__building_maintenance_cek : "building_maintenance_location_id (tebakan)"
  monitoring__ref_division ||..o{ monitoring__building_maintenance_cek : "division_id (tebakan)"
  monitoring__ref_location ||..o{ monitoring__building_maintenance_cek : "location_id (tebakan)"
  monitoring__equipment |o..o{ monitoring__building_maintenance_cek : "equipment_id (tebakan)"
  monitoring__ref_form_cek |o..o{ monitoring__building_maintenance_cek : "form_cek_id (tebakan)"
  monitoring__ref_condition |o..o{ monitoring__building_maintenance_cek : "condition_id (tebakan)"
  monitoring__building_maintenance_location_plan |o..o{ monitoring__building_maintenance_cek : "building_maintenance_location_plan_id (tebakan)"
  monitoring__building_maintenance ||..o{ monitoring__building_maintenance_location : "building_maintenance_id (tebakan)"
  monitoring__ref_location |o..o{ monitoring__building_maintenance_location : "location_id (tebakan)"
  monitoring__ref_equipment_categories |o..o{ monitoring__building_maintenance_location : "equipment_categories_id (tebakan)"
  monitoring__equipment |o..o{ monitoring__building_maintenance_location : "equipment_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__building_maintenance_location : "floor_id (tebakan)"
  monitoring__building_maintenance_location ||..o{ monitoring__building_maintenance_location_plan : "building_maintenance_location_id (tebakan)"
  monitoring__building_maintenance_location_plan ||..o{ monitoring__building_maintenance_location_plan_images : "building_maintenance_location_plan_id (tebakan)"
  monitoring__building_maintenance ||..o{ monitoring__building_maintenance_maintainer : "building_maintenance_id (tebakan)"
  authorize__employee ||..o{ monitoring__building_maintenance_maintainer : "employee_id (tebakan)"
  monitoring__ref_division ||..o{ monitoring__complaint_cek : "division_id (tebakan)"
  monitoring__ref_location ||..o{ monitoring__complaint_cek : "location_id (tebakan)"
  monitoring__equipment |o..o{ monitoring__complaint_cek : "equipment_id (tebakan)"
  monitoring__ref_form_cek ||..o{ monitoring__complaint_cek : "form_cek_id (tebakan)"
  monitoring__ref_condition |o..o{ monitoring__complaint_cek : "condition_id (tebakan)"
  monitoring__ref_equipment_categories |o..o{ monitoring__complaint_handling : "equipment_category_id (tebakan)"
  monitoring__equipment |o..o{ monitoring__complaint_handling : "equipment_id (tebakan)"
  monitoring__ref_problem_categories |o..o{ monitoring__complaint_handling : "problem_category_id (tebakan)"
  monitoring__ref_problem |o..o{ monitoring__complaint_handling : "problem_id (tebakan)"
  monitoring__ref_maintenance_categories |o..o{ monitoring__complaint_handling : "maintenance_category_id (tebakan)"
  monitoring__complaint_maintenance_plan ||..o{ monitoring__complaint_maintenance_plan_image : "complaint_maintenance_plan_id (tebakan)"
  monitoring__ref_supplier |o..o{ monitoring__equipment : "supplier_id (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__equipment : "id_division_office (tebakan)"
  authorize__employee |o..o{ monitoring__equipment : "employee_id (tebakan)"
  monitoring__ref_supplier ||..o{ monitoring__equipment_incoming : "supplier_id (tebakan)"
  monitoring__equipment_incoming ||..o{ monitoring__equipment_incoming_sub : "equipment_incoming_id (tebakan)"
  monitoring__ref_inventaris_satuan ||..o{ monitoring__equipment_incoming_sub : "inventaris_satuan_id (tebakan)"
  monitoring__equipment ||..o{ monitoring__equipment_location_history : "equipment_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__equipment_location_history : "floor_id (tebakan)"
  monitoring__equipment ||..o{ monitoring__equipment_status_audit : "equipment_id (tebakan)"
  monitoring__ref_supplier |o..o{ monitoring__fixed_asset : "supplier_id (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__fixed_asset : "id_division_office (tebakan)"
  authorize__employee |o..o{ monitoring__fixed_asset : "employee_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__ref_location : "id_floor (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__ref_location : "id_division_office (tebakan)"
  monitoring__ref_location |o..o{ monitoring__job_request : "location_id (tebakan)"
  monitoring__ref_equipment_categories |o..o{ monitoring__job_request : "equipment_category_id (tebakan)"
  monitoring__equipment |o..o{ monitoring__job_request : "equipment_id (tebakan)"
  monitoring__ref_problem_categories |o..o{ monitoring__job_request : "problem_category_id (tebakan)"
  monitoring__ref_problem |o..o{ monitoring__job_request : "problem_id (tebakan)"
  monitoring__ref_maintenance_categories |o..o{ monitoring__job_request : "maintenance_category_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__job_request : "floor_id (tebakan)"
  monitoring__building_maintenance_location |o..o{ monitoring__letter_of_assignment : "building_maintenance_location_id (tebakan)"
  monitoring__letter_of_assignment ||..o{ monitoring__letter_of_assignment_job_description : "letter_of_assignment_id (tebakan)"
  monitoring__ref_location ||..o{ monitoring__meter_reading : "location_id (tebakan)"
  monitoring__ref_tipe_meter ||..o{ monitoring__meter_reading : "tipe_meter_id (tebakan)"
  monitoring__equipment ||..o{ monitoring__meter_reading : "equipment_id (tebakan)"
  monitoring__official_report ||..o{ monitoring__official_report_investigation : "official_report_id (tebakan)"
  monitoring__ref_maintenance_categories |o..o{ monitoring__ref_condition : "maintenance_categories_id (tebakan)"
  monitoring__ref_sub_categories_equipment |o..o{ monitoring__ref_condition : "sub_categories_equipment_id (tebakan)"
  monitoring__ref_type_equipment |o..o{ monitoring__ref_condition : "type_equipment_id (tebakan)"
  monitoring__ref_floor ||..o{ monitoring__ref_division_office : "id_floor (tebakan)"
  monitoring__ref_maintenance_categories ||..o{ monitoring__ref_form_cek : "maintenance_category_id (tebakan)"
  monitoring__ref_division ||..o{ monitoring__ref_form_cek : "division_id (tebakan)"
  monitoring__ref_sub_categories_equipment |o..o{ monitoring__ref_form_cek : "sub_categories_equipment_id (tebakan)"
  monitoring__ref_type_equipment |o..o{ monitoring__ref_form_cek : "type_equipment_id (tebakan)"
  monitoring__ref_division |o..o{ monitoring__ref_maintenance_categories : "id_division (tebakan)"
  monitoring__ref_problem_categories |o..o{ monitoring__ref_problem : "problem_category_id (tebakan)"
  monitoring__ref_division |o..o{ monitoring__ref_problem_categories : "id_division (tebakan)"
  monitoring__ref_maintenance_categories |o..o{ monitoring__ref_sla_parameters : "maintenance_category_id (tebakan)"
  monitoring__ref_equipment_categories |o..o{ monitoring__ref_sub_categories_equipment : "equipment_category_id (tebakan)"
  monitoring__ref_type_equipment ||..o{ monitoring__ref_tipe_meter : "type_equipment_id (tebakan)"
  monitoring__ref_maintenance_categories |o..o{ monitoring__ref_type_equipment : "maintenance_categories_id (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__st_inspection : "division_office_id (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__st_k3_item : "division_office_id (tebakan)"
  monitoring__ref_apd_type |o..o{ monitoring__st_k3_item : "apd_type_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__st_k3_item : "floor_id (tebakan)"
  monitoring__ref_location |o..o{ monitoring__st_k3_item : "location_id (tebakan)"
  monitoring__st_category |o..o{ monitoring__st_mandatory_tool : "category_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__st_receiving : "floor_id (tebakan)"
  monitoring__ref_location |o..o{ monitoring__st_receiving : "location_id (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__st_request : "division_office_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__st_request : "floor_id (tebakan)"
  monitoring__ref_location |o..o{ monitoring__st_request : "location_id (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__st_supply_item : "division_office_id (tebakan)"
  monitoring__ref_type_equipment ||..o{ monitoring__st_supply_item_equipment_type : "type_equipment_id (tebakan)"
  monitoring__ref_supplier |o..o{ monitoring__st_supply_stock_movement : "supplier_id (tebakan)"
  monitoring__st_category |o..o{ monitoring__st_tool : "category_id (tebakan)"
  monitoring__ref_division_office |o..o{ monitoring__st_tool : "division_office_id (tebakan)"
  monitoring__ref_brand |o..o{ monitoring__st_tool : "brand_id (tebakan)"
  monitoring__st_mandatory_tool |o..o{ monitoring__st_tool : "mandatory_tool_id (tebakan)"
  monitoring__ref_floor |o..o{ monitoring__st_tool_unit : "floor_id (tebakan)"
  monitoring__ref_location |o..o{ monitoring__st_tool_unit : "location_id (tebakan)"
  monitoring__ref_location ||..o{ monitoring__submission_equipment : "location_id (tebakan)"
  monitoring__submission_equipment ||..o{ monitoring__submission_equipment_sub : "submission_equipment_id (tebakan)"
  monitoring__ref_inventaris_satuan ||..o{ monitoring__submission_equipment_sub : "inventaris_satuan_id (tebakan)"
  monitoring__work_requests ||..o{ monitoring__work_request_documents : "work_request_id (tebakan)"
  authorize__ref_position |o..o{ monitoring__work_request_schedule_members : "position_id (tebakan)"
  authorize__employee |o..o{ monitoring__work_request_schedule_members : "employee_id (tebakan)"
  monitoring__work_requests ||..o{ monitoring__work_request_schedules : "work_request_id (tebakan)"
  monitoring__ref_location |o..o{ monitoring__work_request_schedules : "location_id (tebakan)"
  monitoring__ref_office_type ||..o{ olap__dim_office : "office_type_id (tebakan)"
  monitoring__ref_office_class |o..o{ olap__dim_office : "office_class_id (tebakan)"
  monitoring__ref_provinces |o..o{ olap__dim_office : "province_id (tebakan)"
  monitoring__ref_cities |o..o{ olap__dim_office : "city_id (tebakan)"
  monitoring__ref_floor |o..o{ olap_old__dim_location : "floor_id (tebakan)"
  monitoring__ref_division_office |o..o{ olap_old__dim_location : "division_office_id (tebakan)"
  monitoring__ref_office_type ||..o{ olap_old__dim_office : "office_type_id (tebakan)"
  monitoring__ref_office_class |o..o{ olap_old__dim_office : "office_class_id (tebakan)"
  monitoring__ref_provinces |o..o{ olap_old__dim_office : "province_id (tebakan)"
  monitoring__ref_cities |o..o{ olap_old__dim_office : "city_id (tebakan)"
  monitoring__ref_problem_categories |o..o{ olap_old__fact_complaint : "problem_category_id (tebakan)"
  monitoring__ref_problem |o..o{ olap_old__fact_complaint : "problem_id (tebakan)"
```

## Skema olap

_OLAP schema for dashboard analytics and reporting - separates analytical queries from transactional workload_

```mermaid
erDiagram
  olap__dim_office {
    integer office_key PK
    integer office_id UK
    varchar office_code UK
    varchar office_name
    integer office_type_id FK
    varchar office_type_name
    varchar level_office_type "3=Kantor Pusat, 2=Kantor Wilayah, 1=Kantor Cabang, 0=Kantor Outlet"
    varchar parent_office_code "Direct parent: Level 0 → KC, Level 1 → self"
    varchar region_office_code "Regional: Level 2 → self, others → Wilayah mereka"
    varchar outlet_office_code
    varchar outlet_office_name
    varchar outlet_office_type
    varchar cabang_office_code
    varchar cabang_office_name
    varchar cabang_office_type
    varchar wilayah_office_code
    varchar wilayah_office_name
    varchar pusat_office_code
    varchar pusat_office_name
    varchar status
    integer office_class_id FK
    varchar office_class_name
    varchar area
    varchar address
    integer province_id FK
    varchar province_name
    integer city_id FK
    varchar city_name
    numeric latitude
    numeric longitude
    bool is_active "FALSE jika kantor soft-deleted di ref_office_btn"
    timestamp created_at
    timestamp updated_at
  }
  olap__fact_asset_availability_monthly {
    integer office_key PK, FK
    integer year_month PK
    integer total_count
    integer available_count
    integer damaged_count
    timestamp last_recalculated_at
  }
  olap__fact_complaint_monthly {
    integer office_key PK, FK
    integer year_month PK
    integer new_count
    integer planned_count
    integer on_progress_count
    integer pending_count
    integer finished_count
    integer engineering_count
    integer housekeeping_count
    integer security_count
    integer division_1_from "Komplain yang hanya berasal dari divisi 1 (single-source)"
    integer division_2_from
    integer division_3_from
    integer division_4_from
    integer division_5_from
    integer division_6_from
    integer division_7_from
    integer division_multi_from "Komplain yang berasal dari lebih dari 1 divisi"
    integer miss_engineering "Komplain divisi Engineering yang belum selesai (status != 5)"
    integer miss_housekeeping
    integer miss_security
    timestamp last_recalculated_at
  }
  olap__fact_maintenance_monthly {
    integer office_key PK, FK
    integer year_month PK "Format YYYYMM, e.g. 202604 = April 2026"
    integer unprocessed_count
    integer process_count
    integer pending_count
    integer finished_count
    integer engineering_count
    integer housekeeping_count
    integer security_count
    integer harian_count
    integer mingguan_count
    integer bulanan_count
    integer triwulan_count
    integer semester_count
    integer tahunan_count
    integer reaktif_count
    integer miss_engineering "Plan divisi Engineering dengan status pending (status=2)"
    integer miss_housekeeping
    integer miss_security
    timestamp last_recalculated_at
  }
  olap__fact_sla_complaint_monthly {
    integer office_key PK, FK
    integer year_month PK
    integer total_count
    integer sla_met_count
    integer sla_breached_count
    integer in_progress_count
    integer overtime_count
    numeric avg_duration_hours
    timestamp last_recalculated_at
    integer pending_approval_count
  }
  olap__fact_sla_license_monthly {
    integer office_key PK, FK
    integer year_month PK
    integer total_count
    integer on_time_count
    integer late_count
    integer active_count
    integer expiring_soon_count
    timestamp last_recalculated_at
    integer in_progress_count
    integer overtime_count
  }
  olap__fact_sla_maintenance_monthly {
    integer office_key PK, FK
    integer year_month PK
    integer total_count
    integer sla_met_count
    integer sla_breached_count
    integer in_progress_count
    integer overtime_count
    numeric avg_duration_hours
    timestamp last_recalculated_at
    integer planned_count
    integer finished_count
    integer verified_count
  }
  olap__pending_refresh {
    varchar source_table PK "maintenance = fact_maintenance_monthly, complaint = fact_complaint_monthly"
    integer year_month PK "Bulan yang perlu direcalculate, format YYYYMM"
    timestamp queued_at
  }
  monitoring__ref_office_type {
    integer id PK
  }
  monitoring__ref_office_class {
    integer id PK
  }
  monitoring__ref_provinces {
    uuid id PK
  }
  monitoring__ref_cities {
    uuid id PK
  }
  olap__dim_office ||--o{ olap__fact_asset_availability_monthly : "office_key"
  olap__dim_office ||--o{ olap__fact_complaint_monthly : "office_key"
  olap__dim_office ||--o{ olap__fact_maintenance_monthly : "office_key"
  olap__dim_office ||--o{ olap__fact_sla_complaint_monthly : "office_key"
  olap__dim_office ||--o{ olap__fact_sla_license_monthly : "office_key"
  olap__dim_office ||--o{ olap__fact_sla_maintenance_monthly : "office_key"
  monitoring__ref_office_type ||..o{ olap__dim_office : "office_type_id (tebakan)"
  monitoring__ref_office_class |o..o{ olap__dim_office : "office_class_id (tebakan)"
  monitoring__ref_provinces |o..o{ olap__dim_office : "province_id (tebakan)"
  monitoring__ref_cities |o..o{ olap__dim_office : "city_id (tebakan)"
```

## Skema olap_old

_OLAP schema for dashboard analytics and reporting - separates analytical queries from transactional workload_

```mermaid
erDiagram
  olap_old__agg_dashboard_monthly {
    bigint agg_key PK
    integer year_actual
    integer month_actual
    integer office_key FK
    integer division_key FK
    integer maint_plan_harian_sum
    integer maint_plan_mingguan_sum
    integer maint_plan_bulanan_sum
    integer maint_plan_triwulan_sum
    integer maint_plan_semester_sum
    integer maint_plan_tahunan_sum
    integer maint_plan_reaktif_sum
    integer maint_plan_total_sum
    integer maint_completed_sum
    integer maint_pending_sum
    integer maint_overdue_sum
    integer complaint_total_sum
    integer complaint_resolved_sum
    integer complaint_pending_sum
    integer complaint_overdue_sum
    numeric completion_rate_avg
    numeric on_time_rate_avg
    numeric avg_resolution_time_hours_avg
    timestamp etl_created_at
    timestamp etl_updated_at
    bigint etl_batch_id
  }
  olap_old__dim_complaint_status {
    integer status_key PK
    integer status_id UK "INTEGER values: 1=New, 2=Planned, 3=On Progress, 4=Pending, 5=Finish"
    varchar status_code
    varchar status_name
    text status_description
    bool is_resolved "TRUE ONLY if status = 5 (Finish/Closed)"
    bool is_pending "TRUE if status IN (1, 2, 3, 4) - not finished"
    integer sort_order
    timestamp created_at
    timestamp updated_at
  }
  olap_old__dim_division {
    integer division_key PK
    integer division_id UK
    varchar division_code
    varchar division_name
    varchar division_name_short
    integer sort_order
    bool is_active
    timestamp created_at
    timestamp updated_at
  }
  olap_old__dim_frequency {
    integer frequency_key PK
    integer frequency_id UK
    varchar frequency_code
    varchar frequency_name
    varchar frequency_name_en
    integer interval_value
    varchar interval_unit "Unit of interval: day, week, month, year"
    integer sort_order
    bool is_active
    timestamp created_at
    timestamp updated_at
  }
  olap_old__dim_location {
    integer location_key PK
    integer location_id UK
    varchar location_code
    varchar location_name
    integer office_key FK
    integer floor_id FK
    varchar floor_name
    integer division_office_id FK
    varchar division_office_name
    bool is_active
    timestamp created_at
    timestamp updated_at
  }
  olap_old__dim_maintenance_status {
    integer status_key PK
    varchar status_id UK "STRING values: 0=New, 1=On Progress, 2=Pending, 3=Finish"
    varchar status_code
    varchar status_name
    text status_description
    bool is_completed "TRUE if status = 3 (Finish)"
    bool is_pending "TRUE if status IN (0, 1, 2)"
    integer sort_order
    timestamp created_at
    timestamp updated_at
  }
  olap_old__dim_office {
    integer office_key PK
    integer office_id UK
    varchar office_code UK
    varchar office_name
    integer office_type_id FK
    varchar office_type_name
    varchar level_office_type "3=Kantor Pusat, 2=Kantor Wilayah, 1=Kantor Cabang, 0=Kantor Outlet"
    varchar parent_office_code "Direct parent reference - for Level 0 points to KC, for Level 1 points to self"
    varchar region_office_code "Regional office reference - for Level 2 points to self, others point to their Wi"
    varchar outlet_office_code "Populated only for Level 0 offices (KCP, etc.)"
    varchar outlet_office_name
    varchar outlet_office_type
    varchar cabang_office_code "Populated for Level 0 (parent KC) and Level 1 (self)"
    varchar cabang_office_name
    varchar cabang_office_type
    varchar wilayah_office_code "Populated for all levels - regional office code"
    varchar wilayah_office_name
    varchar pusat_office_code "Populated for all levels - head office code (if exists)"
    varchar pusat_office_name
    varchar status
    integer office_class_id FK
    varchar office_class_name
    varchar area
    varchar address
    integer province_id FK
    varchar province_name
    integer city_id FK
    varchar city_name
    numeric latitude
    numeric longitude
    bool is_active
    timestamp created_at
    timestamp updated_at
  }
  olap_old__dim_time {
    integer time_key PK "Surrogate key in format YYYYMMDD (e.g., 20260104)"
    date date_actual UK
    integer day_of_week "ISO day of week: 1=Monday, 2=Tuesday, ..., 7=Sunday"
    integer day_of_month
    integer day_of_year
    varchar day_name
    integer week_of_year
    integer week_of_month
    integer month_actual
    varchar month_name
    varchar month_name_abbr
    integer quarter_actual
    varchar quarter_name
    integer year_actual
    varchar year_month
    varchar year_quarter
    bool is_weekend "TRUE if Saturday (6) or Sunday (7)"
    bool is_holiday
    varchar holiday_name
    integer fiscal_year
    integer fiscal_quarter
    integer fiscal_month
    timestamp created_at
    timestamp updated_at
  }
  olap_old__etl_batch_log {
    bigint batch_id PK
    varchar batch_name
    varchar etl_process "Type of ETL process (queue-processor, daily-snapshot, etc.)"
    timestamp start_time
    timestamp end_time
    varchar status
    integer rows_extracted
    integer rows_loaded "Number of rows successfully loaded to fact tables"
    integer rows_updated
    integer rows_rejected
    text error_message
    varchar created_by
  }
  olap_old__etl_data_quality_log {
    bigint quality_id PK
    bigint batch_id FK
    timestamp check_time
    varchar table_name
    varchar check_type "DQ dimension: Completeness, Accuracy, Consistency, Timeliness, Uniqueness"
    varchar check_name
    varchar check_result
    numeric expected_value "Expected metric value (e.g., row count from source)"
    numeric actual_value "Actual metric value (e.g., row count in OLAP)"
    numeric threshold_value
    text check_details
  }
  olap_old__etl_error_log {
    bigint error_id PK
    bigint batch_id FK
    timestamp error_time
    varchar source_table
    integer source_id
    varchar error_type "Categorized error type for filtering and analysis"
    text error_message
    text error_detail
    varchar sql_state
    jsonb context "JSON context for debugging (e.g., record IDs, values)"
  }
  olap_old__etl_queue {
    bigint queue_id PK, FK
    varchar source_schema
    varchar source_table "Source table name (e.g., building_maintenance_location_plan)"
    integer record_id "Primary key of changed record"
    varchar operation "Type of change: INSERT, UPDATE, or DELETE"
    jsonb payload "Optional JSON payload with changed column values"
    timestamp queued_at
    bool processed
    timestamp processed_at
    integer retry_count "Number of processing attempts (max 5)"
    text error_message
  }
  olap_old__fact_complaint {
    bigint fact_key PK
    integer complaint_date_key PK, FK "Date key when complaint created (partition key)"
    integer handled_date_key FK
    integer office_key FK
    integer division_key FK
    integer status_key FK
    integer location_key FK
    integer complaint_id "Degenerate dimension - FK to source table for drill-to-detail"
    integer problem_category_id FK
    integer problem_id FK
    integer complaint_count
    integer resolved_count "Calculated: 1 if status_id = 5, else 0"
    integer pending_count "Calculated: 1 if status_id IN (1,2,3,4), else 0"
    numeric resolution_time_hours
    numeric response_duration_hours
    bool is_resolved
    bool is_overdue
    bool is_deleted
    integer resolved_date_key FK
    timestamp source_created_at
    timestamp source_updated_at
    timestamp etl_created_at
    timestamp etl_updated_at
    bigint etl_batch_id
  }
  olap_old__fact_dashboard_daily {
    bigint fact_key PK
    integer snapshot_date_key PK, FK "Date of snapshot (partition key)"
    integer office_key FK
    integer division_key FK
    integer maint_plan_harian
    integer maint_plan_mingguan
    integer maint_plan_bulanan
    integer maint_plan_triwulan
    integer maint_plan_semester
    integer maint_plan_tahunan
    integer maint_plan_reaktif
    integer maint_plan_total "Sum of all frequency counts"
    integer maint_completed
    integer maint_pending
    integer maint_overdue
    integer complaint_total
    integer complaint_resolved
    integer complaint_pending
    integer complaint_overdue
    numeric completion_rate "Percentage: (maint_completed / maint_plan_total) * 100"
    numeric on_time_rate
    numeric avg_resolution_time_hours
    timestamp etl_created_at
    timestamp etl_updated_at
    bigint etl_batch_id
  }
  olap_old__fact_maintenance_plan {
    bigint fact_key PK
    integer plan_date_key PK, FK "Date key when plan is scheduled (partition key)"
    integer action_date_key FK
    integer finish_date_key FK
    integer office_key FK
    integer division_key FK
    integer frequency_key FK
    integer status_key FK
    integer location_key FK
    integer plan_id "Degenerate dimension - FK to source table for drill-to-detail"
    integer maintenance_id
    integer maintenance_location_id
    integer plan_count
    integer completed_count "Calculated: 1 if status_id = 3, else 0"
    integer pending_count "Calculated: 1 if status_id IN (0,1,2), else 0"
    integer overdue_count
    numeric planned_duration_days
    numeric actual_duration_days
    numeric delay_duration_days
    bool is_deleted
    timestamp source_created_at
    timestamp source_updated_at
    timestamp etl_created_at
    timestamp etl_updated_at
    bigint etl_batch_id
  }
  monitoring__ref_floor {
    integer id PK
  }
  monitoring__ref_division_office {
    integer id PK
  }
  monitoring__ref_office_type {
    integer id PK
  }
  monitoring__ref_office_class {
    integer id PK
  }
  monitoring__ref_provinces {
    uuid id PK
  }
  monitoring__ref_cities {
    uuid id PK
  }
  public__queue {
    integer id PK
  }
  monitoring__ref_problem_categories {
    integer id PK
  }
  monitoring__ref_problem {
    integer id PK
  }
  olap_old__dim_division ||--o{ olap_old__agg_dashboard_monthly : "division_key"
  olap_old__dim_office ||--o{ olap_old__agg_dashboard_monthly : "office_key"
  olap_old__dim_office |o--o{ olap_old__dim_location : "office_key"
  olap_old__etl_batch_log |o--o{ olap_old__etl_data_quality_log : "batch_id"
  olap_old__etl_batch_log |o--o{ olap_old__etl_error_log : "batch_id"
  olap_old__dim_time ||--o{ olap_old__fact_complaint : "complaint_date_key"
  olap_old__dim_division ||--o{ olap_old__fact_complaint : "division_key"
  olap_old__dim_time |o--o{ olap_old__fact_complaint : "handled_date_key"
  olap_old__dim_location |o--o{ olap_old__fact_complaint : "location_key"
  olap_old__dim_office ||--o{ olap_old__fact_complaint : "office_key"
  olap_old__dim_time |o--o{ olap_old__fact_complaint : "resolved_date_key"
  olap_old__dim_complaint_status ||--o{ olap_old__fact_complaint : "status_key"
  olap_old__dim_time ||--o{ olap_old__fact_dashboard_daily : "snapshot_date_key"
  olap_old__dim_division ||--o{ olap_old__fact_dashboard_daily : "division_key"
  olap_old__dim_office ||--o{ olap_old__fact_dashboard_daily : "office_key"
  olap_old__dim_time |o--o{ olap_old__fact_maintenance_plan : "action_date_key"
  olap_old__dim_division ||--o{ olap_old__fact_maintenance_plan : "division_key"
  olap_old__dim_time |o--o{ olap_old__fact_maintenance_plan : "finish_date_key"
  olap_old__dim_frequency ||--o{ olap_old__fact_maintenance_plan : "frequency_key"
  olap_old__dim_location |o--o{ olap_old__fact_maintenance_plan : "location_key"
  olap_old__dim_office ||--o{ olap_old__fact_maintenance_plan : "office_key"
  olap_old__dim_time ||--o{ olap_old__fact_maintenance_plan : "plan_date_key"
  olap_old__dim_maintenance_status ||--o{ olap_old__fact_maintenance_plan : "status_key"
  monitoring__ref_floor |o..o{ olap_old__dim_location : "floor_id (tebakan)"
  monitoring__ref_division_office |o..o{ olap_old__dim_location : "division_office_id (tebakan)"
  monitoring__ref_office_type ||..o{ olap_old__dim_office : "office_type_id (tebakan)"
  monitoring__ref_office_class |o..o{ olap_old__dim_office : "office_class_id (tebakan)"
  monitoring__ref_provinces |o..o{ olap_old__dim_office : "province_id (tebakan)"
  monitoring__ref_cities |o..o{ olap_old__dim_office : "city_id (tebakan)"
  public__queue ||..o| olap_old__etl_queue : "queue_id (tebakan)"
  monitoring__ref_problem_categories |o..o{ olap_old__fact_complaint : "problem_category_id (tebakan)"
  monitoring__ref_problem |o..o{ olap_old__fact_complaint : "problem_id (tebakan)"
```

## Skema public

_standard public schema_

```mermaid
erDiagram
  public__migration {
    varchar version PK
    integer apply_time
  }
  public__queue {
    integer id PK
    varchar channel "Queue channel name (e.g., bmis-olap)"
    bytea job "Serialized job object"
    integer pushed_at
    integer ttr "Time to reserve (seconds)"
    integer delay
    integer priority "Job priority (lower = higher priority)"
    integer reserved_at
    integer attempt
    integer done_at
  }
  public__scheduler_log {
    integer id PK
    integer scheduler_task_id FK
    timestamp_without_time_zone started_at
    timestamp_without_time_zone ended_at
    text output
    bool error
  }
  public__scheduler_task {
    integer id PK
    varchar name UK
    varchar schedule
    text description
    integer status_id
    timestamp_without_time_zone started_at
    timestamp_without_time_zone last_run
    timestamp_without_time_zone next_run
    bool active
  }
  public__schema_migrations {
    varchar version PK
    timestamptz applied_at
  }
  olap_old__etl_queue {
    bigint queue_id PK
  }
  public__scheduler_task ||--o{ public__scheduler_log : "scheduler_task_id"
  public__queue ||..o| olap_old__etl_queue : "queue_id (tebakan)"
```
