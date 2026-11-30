<div align="center">
    <img width="380" src="https://i.pinimg.com/originals/9f/d8/b7/9fd8b7008917ca7a9822e54c4704889f.gif" />
</div>
<br/>

<div align="center">
    <h1 > Documentation HRIS API </h1>
    <p >Created By : Intern HRIS Team</p>
</div>


# Table Of Content : 
- [Table Of Content :](#table-of-content-)
- [Authorization](#authorization)
- [Roles Management](#roles-management)
- [Permissions Management](#permissions-management)
- [Menus Management](#menus-management)
- [User-Role Mapping](#user-role-mapping)
- [Role-Permission Mapping](#role-permission-mapping)
- [Salary Components Management](#salary-components-management)
- [Salary Component Categories Management](#salary-component-categories-management)
- [Salary Component Rules Management](#salary-component-rules-management)
- [Ref Master Data (Generic CRUD)](#ref-master-data-generic-crud)

---

# Authorization

## Login - GET

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Basic YWRtaW46YWRtaW4xMjM= |

*Catatan: `YWRtaW46YWRtaW4xMjM=` adalah base64 dari `admin:admin123`*

**Output** : 
```JSON
{
    "token": "d08ff0b02559fb3c7759cf1c0a99e55a6c2b0692b42eae5726b9c45e242ba86d"
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Login menggunakan Basic Auth header. Username: `admin`, Password: `admin123`. Server memverifikasi password dengan hash MD5 di tabel `authorize.tbl_user`. Jika berhasil, token disimpan di Redis dengan TTL 24 jam dan dikembalikan ke client.

ENG 🇬🇧
> Login using Basic Auth header. Username: `admin`, Password: `admin123`. Server verifies password with MD5 hash in `authorize.tbl_user` table. If successful, token is stored in Redis with 24h TTL and returned to client.

---

### **Unauthorized [401]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Basic YWRtaW46d3JvbmdwYXNz |

**Output** : 
```JSON
{
    "error": {
        "code": "UNAUTHORIZED",
        "message": "Invalid credentials",
        "request_id": "ABC123"
    }
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Terjadi ketika password tidak cocok dengan hash MD5 di database, atau username tidak ditemukan. Periksa kembali username dan password.

ENG 🇬🇧
> Occurs when password doesn't match MD5 hash in database, or username not found. Check username and password again.

---

## Logout - DELETE

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_dari_login> |

**Output** : 
```JSON
{
    "message": "Logout successful"
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Menghapus session token dari Redis. Token tidak bisa digunakan lagi setelah logout.

ENG 🇬🇧
> Deletes session token from Redis. Token cannot be used anymore after logout.

---

### **Unauthorized [401]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_salah> |

**Output** : 
```JSON
{
    "error": {
        "code": "UNAUTHORIZED",
        "message": "Invalid or expired token"
    }
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Token tidak valid, sudah expired, atau tidak ada di Redis.

ENG 🇬🇧
> Token is invalid, expired, or not found in Redis.

---

---

# Roles Management

## List Roles - GET

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "data": [
        {
            "id": 1,
            "name": "admin",
            "guard_name": "api",
            "created_at": "2026-01-01T00:00:00Z",
            "updated_at": "2026-01-01T00:00:00Z"
        }
    ]
}
```

---

## Get Role By ID - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = 1

**Output** : 
```JSON
{
    "id": 1,
    "name": "admin",
    "guard_name": "api",
    "created_at": "2026-01-01T00:00:00Z",
    "updated_at": "2026-01-01T00:00:00Z"
}
```

---

## Create Role - POST

### **Success [201]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "name": "manager",
    "guard_name": "api"
}
```

**Output** : 
```JSON
{
    "id": 2,
    "name": "manager",
    "guard_name": "api",
    "created_at": "2026-11-27T12:00:00Z",
    "updated_at": "2026-11-27T12:00:00Z"
}
```

---

## Update Role - PUT

### **Success [200]** <br/>
**Path Parameter** : `id` = 2

**Body** : 
```JSON
{
    "name": "supervisor"
}
```

**Output** : 
```JSON
{
    "id": 2,
    "name": "supervisor",
    "guard_name": "api",
    "created_at": "2026-11-27T12:00:00Z",
    "updated_at": "2026-11-27T12:05:00Z"
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Update parsial: hanya field yang dikirim yang berubah. Field yang tidak dikirim atau string kosong tetap memakai nilai lama.

ENG 🇬🇧
> Partial update: only fields sent are changed. Fields omitted or empty string keep their previous values.

---

## Delete Role - DELETE

### **Success [204]** <br/>
**Path Parameter** : `id` = 2

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```text
No Content
```

---

---

# Permissions Management

## List Permissions - GET

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "data": [
        {
            "id": 1,
            "name": "read_users",
            "guard_name": "api",
            "created_at": "2026-01-01T00:00:00Z",
            "updated_at": "2026-01-01T00:00:00Z"
        },
        {
            "id": 2,
            "name": "write_users",
            "guard_name": "api",
            "created_at": "2026-01-01T00:00:00Z",
            "updated_at": "2026-01-01T00:00:00Z"
        }
    ]
}
```

---

## Get Permission By ID - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = 1

**Output** : 
```JSON
{
    "id": 1,
    "name": "read_users",
    "guard_name": "api",
    "created_at": "2026-01-01T00:00:00Z",
    "updated_at": "2026-01-01T00:00:00Z"
}
```

---

## Create Permission - POST

### **Success [201]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "name": "delete_users",
    "guard_name": "api"
}
```

**Output** : 
```JSON
{
    "id": 3,
    "name": "delete_users",
    "guard_name": "api",
    "created_at": "2026-11-27T12:00:00Z",
    "updated_at": "2026-11-27T12:00:00Z"
}
```

---

## Update Permission - PUT

### **Success [200]** <br/>
**Path Parameter** : `id` = 3

**Body** : 
```JSON
{
    "name": "manage_users"
}
```

**Output** : 
```JSON
{
    "id": 3,
    "name": "manage_users",
    "guard_name": "api",
    "created_at": "2026-11-27T12:00:00Z",
    "updated_at": "2026-11-27T12:05:00Z"
}
```

---

## Delete Permission - DELETE

### **Success [204]** <br/>
**Path Parameter** : `id` = 3

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```text
No Content
```

---

---

# Menus Management

## List Menus - GET

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "data": [
        {
            "id": 1,
            "name": "Dashboard",
            "order": 1,
            "uri": "/dashboard",
            "parent_id": 0,
            "application_id": 1,
            "active": true,
            "permission": "read_dashboard",
            "icon": "dashboard"
        }
    ]
}
```

---

## Get Menu By ID - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = 1

**Output** : 
```JSON
{
    "id": 1,
    "name": "Dashboard",
    "order": 1,
    "uri": "/dashboard",
    "parent_id": 0,
    "application_id": 1,
    "active": true,
    "permission": "read_dashboard",
    "icon": "dashboard"
}
```

---

## Create Menu - POST

### **Success [201]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "name": "User Management",
    "order": 2,
    "uri": "/users",
    "parent_id": 1,
    "application_id": 1,
    "active": true,
    "permission": "read_users",
    "icon": "users"
}
```

**Output** : 
```JSON
{
    "id": 2,
    "name": "User Management",
    "order": 2,
    "uri": "/users",
    "parent_id": 1,
    "application_id": 1,
    "active": true,
    "permission": "read_users",
    "icon": "users"
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Field wajib: `name`, `order`, `uri`. Default: `parent_id`=0, `application_id`=1, `active`=true.

ENG 🇬🇧
> Required fields: `name`, `order`, `uri`. Defaults: `parent_id`=0, `application_id`=1, `active`=true.

---

## Update Menu - PUT

### **Success [200]** <br/>
**Path Parameter** : `id` = 2

**Body** : 
```JSON
{
    "name": "User Manager",
    "active": false
}
```

**Output** : 
```JSON
{
    "id": 2,
    "name": "User Manager",
    "order": 2,
    "uri": "/users",
    "parent_id": 1,
    "application_id": 1,
    "active": false,
    "permission": "read_users",
    "icon": "users"
}
```

---

## Delete Menu - DELETE

### **Success [204]** <br/>
**Path Parameter** : `id` = 2

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```text
No Content
```

---

---

# User-Role Mapping

## Get User Roles - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = 1

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "data": [
        {
            "role_id": 1,
            "role_name": "admin",
            "model_type": "tbl_user",
            "model_id": 1
        }
    ]
}
```

---

## Assign Role To User - POST

### **Success [201]** <br/>
**Path Parameter** : `id` = 2

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "role_id": 1
}
```

**Output** : 
```JSON
{
    "message": "Role assigned to user successfully",
    "data": {
        "role_id": 1,
        "model_id": 2,
        "model_type": "tbl_user"
    }
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Assign role ke user dengan memasukkan ke tabel `authorize.model_has_roles` (`model_id`=`id_user`, `model_type`=`"tbl_user"`, `role_id`). Validasi: user dan role harus ada.

ENG 🇬🇧
> Assign role to user by inserting into `authorize.model_has_roles` (`model_id`=`id_user`, `model_type`=`"tbl_user"`, `role_id`). Validates: user and role must exist.

---

## Remove Role From User - DELETE

### **Success [200]** <br/>
**Path Parameter** : `id` = 2, `roleId` = 1

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "message": "Role removed from user successfully"
}
```

---

---

# Role-Permission Mapping

## Get Role Permissions - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = 1

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "data": [
        {
            "permission_id": 1,
            "permission_name": "read_users",
            "role_id": 1,
            "role_name": "admin"
        },
        {
            "permission_id": 2,
            "permission_name": "write_users",
            "role_id": 1,
            "role_name": "admin"
        }
    ]
}
```

---

## Assign Permission To Role - POST

### **Success [201]** <br/>
**Path Parameter** : `id` = 1

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "permission_id": 3
}
```

**Output** : 
```JSON
{
    "message": "Permission assigned to role successfully",
    "data": {
        "role_id": 1,
        "permission_id": 3
    }
}
```

---

## Remove Permission From Role - DELETE

### **Success [200]** <br/>
**Path Parameter** : `id` = 1, `permissionId` = 3

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "message": "Permission removed from role successfully"
}
```

---

---

# Salary Components Management

> Semua endpoint di section ini membutuhkan header `Authorization: Bearer <token_admin>` dan hanya bisa diakses role **admin**.
> Error `401` (`Authorization header required`) muncul jika token tidak dikirim/expired. Error `403` (`Forbidden - admin only`) muncul jika user login tapi bukan admin.

## List Salary Components - GET

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Query Parameters** :
| key | Value | Required |
|-----|-------|----------|
| is_active | true | No |
| category_id | 38fc2fdf-91d7-44dc-aa61-e824ed999d04 | No |

**Output** : 
```JSON
{
    "data": [
        {
            "id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
            "component_code": "BASIC_SALARY",
            "component_name": "Gaji Pokok",
            "category_id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
            "component_type": "EARNING",
            "calculation_method": "FIXED_AMOUNT",
            "payment_nature": "FIXED",
            "default_percentage": null,
            "percentage_basis": null,
            "formula_expression": null,
            "calculation_config": {},
            "scope_description": null,
            "is_taxable": true,
            "is_health_bpjs_base": true,
            "is_labor_bpjs_base": true,
            "is_prorata": false,
            "is_system": false,
            "is_active": true,
            "slip_order": 100,
            "notes": null,
            "effective_from": "2026-01-01T00:00:00Z",
            "effective_to": null,
            "created_at": "2026-11-27T11:46:00Z",
            "updated_at": "2026-11-27T11:46:00Z"
        }
    ]
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Mengambil daftar komponen gaji dari tabel `ref.salary_components` yang belum dihapus (`deleted_at IS NULL`). Filter `is_active` dan `category_id` bersifat opsional.

ENG 🇬🇧
> Gets salary components from `ref.salary_components` that are not deleted (`deleted_at IS NULL`). The `is_active` and `category_id` filters are optional.

---

## Get Salary Component By ID - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = ee95d72e-2eda-40c5-9c49-c55a381062cc

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "component_code": "BASIC_SALARY",
    "component_name": "Gaji Pokok",
    "category_id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
    "component_type": "EARNING",
    "calculation_method": "FIXED_AMOUNT",
    "payment_nature": "FIXED",
    "default_percentage": null,
    "percentage_basis": null,
    "formula_expression": null,
    "calculation_config": {},
    "scope_description": null,
    "is_taxable": true,
    "is_health_bpjs_base": true,
    "is_labor_bpjs_base": true,
    "is_prorata": false,
    "is_system": false,
    "is_active": true,
    "slip_order": 100,
    "notes": null,
    "effective_from": "2026-01-01T00:00:00Z",
    "effective_to": null,
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T11:46:00Z"
}
```

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

## Create Salary Component - POST

### **Success [201]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "component_code": "BASIC_SALARY",
    "component_name": "Gaji Pokok",
    "category_id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
    "component_type": "EARNING",
    "calculation_method": "FIXED_AMOUNT",
    "payment_nature": "FIXED",
    "calculation_config": {},
    "is_taxable": true,
    "is_health_bpjs_base": true,
    "is_labor_bpjs_base": true,
    "is_active": true,
    "slip_order": 100,
    "effective_from": "2026-01-01"
}
```

**Output** : 
```JSON
{
    "id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "component_code": "BASIC_SALARY",
    "component_name": "Gaji Pokok",
    "category_id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
    "component_type": "EARNING",
    "calculation_method": "FIXED_AMOUNT",
    "payment_nature": "FIXED",
    "default_percentage": null,
    "percentage_basis": null,
    "formula_expression": null,
    "calculation_config": {},
    "scope_description": null,
    "is_taxable": true,
    "is_health_bpjs_base": true,
    "is_labor_bpjs_base": true,
    "is_prorata": false,
    "is_system": false,
    "is_active": true,
    "slip_order": 100,
    "notes": null,
    "effective_from": "2026-01-01T00:00:00Z",
    "effective_to": null,
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T11:46:00Z"
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Membuat komponen gaji baru di `ref.salary_components`. Field wajib: `component_code`, `component_name`, `component_type`, dan `effective_from`. Jika tidak dikirim, `calculation_method` default `FIXED_AMOUNT`, `payment_nature` default `FIXED`, `is_taxable`/`is_active` default `true`, `slip_order` default `100`, dan `calculation_config` default `{}`. Format tanggal request `YYYY-MM-DD`.

ENG 🇬🇧
> Creates a new salary component in `ref.salary_components`. Required fields: `component_code`, `component_name`, `component_type`, and `effective_from`. When omitted, `calculation_method` defaults to `FIXED_AMOUNT`, `payment_nature` to `FIXED`, `is_taxable`/`is_active` to `true`, `slip_order` to `100`, and `calculation_config` to `{}`. Request date format is `YYYY-MM-DD`.

---

### **Bad Request [400]** <br/>
**Body** : 
```JSON
{
    "component_code": "",
    "component_name": "Gaji Pokok",
    "component_type": "EARNING"
}
```

**Output** : 
```text
component_code, component_name, component_type, effective_from are required
```

---

### **Conflict [409]** <br/>
**Body** : 
```JSON
{
    "component_code": "BASIC_SALARY",
    "component_name": "Gaji Pokok",
    "component_type": "EARNING",
    "effective_from": "2026-01-01"
}
```

**Output** : 
```text
duplicate: ux_salary_component_code
```

---

## Update Salary Component - PUT

### **Success [200]** <br/>
**Path Parameter** : `id` = ee95d72e-2eda-40c5-9c49-c55a381062cc

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "component_name": "Gaji Pokok (Revisi)",
    "slip_order": 10
}
```

**Output** : 
```JSON
{
    "id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "component_code": "BASIC_SALARY",
    "component_name": "Gaji Pokok (Revisi)",
    "category_id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
    "component_type": "EARNING",
    "calculation_method": "FIXED_AMOUNT",
    "payment_nature": "FIXED",
    "default_percentage": null,
    "percentage_basis": null,
    "formula_expression": null,
    "calculation_config": {},
    "scope_description": null,
    "is_taxable": true,
    "is_health_bpjs_base": true,
    "is_labor_bpjs_base": true,
    "is_prorata": false,
    "is_system": false,
    "is_active": true,
    "slip_order": 10,
    "notes": null,
    "effective_from": "2026-01-01T00:00:00Z",
    "effective_to": null,
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T12:30:00Z"
}
```
**Penjelasan** : <br/>
IND 🇮🇩
> Update parsial: hanya field yang dikirim yang berubah. Field yang tidak dikirim atau bernilai `null`/string kosong tetap memakai nilai lama. Response berisi data terbaru setelah update.

ENG 🇬🇧
> Partial update: only fields sent are changed. Fields omitted or sent as `null`/empty string keep their previous values. The response contains the latest data after update.

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

### **Bad Request [400]** <br/>
**Output** : 
```text
invalid input syntax for type uuid: "abc"
```

---

## Delete Salary Component - DELETE

### **Success [204]** <br/>
**Path Parameter** : `id` = ee95d72e-2eda-40c5-9c49-c55a381062cc

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```text
No Content
```
**Penjelasan** : <br/>
IND 🇮🇩
> Soft delete: mengisi `deleted_at` dan `deleted_by`, bukan menghapus baris permanen. Data langsung hilang dari List/Get.

ENG 🇬🇧
> Soft delete: sets `deleted_at` and `deleted_by` instead of permanently deleting the row. The data immediately disappears from List/Get.

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

---

# Salary Component Categories Management

> Semua endpoint di section ini membutuhkan header `Authorization: Bearer <token_admin>` dan hanya bisa diakses role **admin**.

## List Salary Component Categories - GET

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "data": [
        {
            "id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
            "category_code": "ALLOWANCE",
            "category_name": "Tunjangan",
            "notes": null,
            "created_at": "2026-11-27T11:46:00Z",
            "updated_at": "2026-11-27T11:46:00Z"
        }
    ]
}
```

---

## Get Salary Component Category By ID - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = 38fc2fdf-91d7-44dc-aa61-e824ed999d04

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
    "category_code": "ALLOWANCE",
    "category_name": "Tunjangan",
    "notes": null,
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T11:46:00Z"
}
```

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

## Create Salary Component Category - POST

### **Success [201]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "category_code": "ALLOWANCE",
    "category_name": "Tunjangan",
    "notes": "Kategori tunjangan tetap"
}
```

**Output** : 
```JSON
{
    "id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
    "category_code": "ALLOWANCE",
    "category_name": "Tunjangan",
    "notes": "Kategori tunjangan tetap",
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T11:46:00Z"
}
```

---

### **Bad Request [400]** <br/>
**Body** : 
```JSON
{
    "category_code": "",
    "category_name": ""
}
```

**Output** : 
```text
category_code and category_name are required
```

---

### **Conflict [409]** <br/>
**Body** : 
```JSON
{
    "category_code": "ALLOWANCE",
    "category_name": "Tunjangan"
}
```

**Output** : 
```text
duplicate: ux_component_category_code
```

---

## Update Salary Component Category - PUT

### **Success [200]** <br/>
**Path Parameter** : `id` = 38fc2fdf-91d7-44dc-aa61-e824ed999d04

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "category_name": "Tunjangan Karyawan"
}
```

**Output** : 
```JSON
{
    "id": "38fc2fdf-91d7-44dc-aa61-e824ed999d04",
    "category_code": "ALLOWANCE",
    "category_name": "Tunjangan Karyawan",
    "notes": "Kategori tunjangan tetap",
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T12:30:00Z"
}
```

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

## Delete Salary Component Category - DELETE

### **Success [204]** <br/>
**Path Parameter** : `id` = 38fc2fdf-91d7-44dc-aa61-e824ed999d04

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```text
No Content
```

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

---

# Salary Component Rules Management

> Semua endpoint di section ini membutuhkan header `Authorization: Bearer <token_admin>` dan hanya bisa diakses role **admin**.

## List Salary Component Rules - GET

### **Success [200]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Query Parameters** :
| key | Value | Required |
|-----|-------|----------|
| salary_component_id | ee95d72e-2eda-40c5-9c49-c55a381062cc | No |

**Output** : 
```JSON
{
    "data": [
        {
            "id": "6f1c0a5e-2b7d-4c9a-8e3f-1d2c3b4a5e6f",
            "salary_component_id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
            "rule_key": "max_amount",
            "rule_value": "5000000",
            "notes": null,
            "effective_from": "2026-01-01T00:00:00Z",
            "effective_to": null,
            "created_at": "2026-11-27T11:46:00Z",
            "updated_at": "2026-11-27T11:46:00Z"
        }
    ]
}
```

---

## Get Salary Component Rule By ID - GET

### **Success [200]** <br/>
**Path Parameter** : `id` = 6f1c0a5e-2b7d-4c9a-8e3f-1d2c3b4a5e6f

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```JSON
{
    "id": "6f1c0a5e-2b7d-4c9a-8e3f-1d2c3b4a5e6f",
    "salary_component_id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "rule_key": "max_amount",
    "rule_value": "5000000",
    "notes": null,
    "effective_from": "2026-01-01T00:00:00Z",
    "effective_to": null,
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T11:46:00Z"
}
```

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

## Create Salary Component Rule - POST

### **Success [201]** <br/>
**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "salary_component_id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "rule_key": "max_amount",
    "rule_value": "5000000",
    "notes": "Batas maksimal tunjangan",
    "effective_from": "2026-01-01"
}
```

**Output** : 
```JSON
{
    "id": "6f1c0a5e-2b7d-4c9a-8e3f-1d2c3b4a5e6f",
    "salary_component_id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "rule_key": "max_amount",
    "rule_value": "5000000",
    "notes": "Batas maksimal tunjangan",
    "effective_from": "2026-01-01T00:00:00Z",
    "effective_to": null,
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T11:46:00Z"
}
```

---

### **Bad Request [400]** <br/>
**Body** : 
```JSON
{
    "salary_component_id": "invalid-uuid",
    "rule_key": "max_amount",
    "rule_value": "5000000"
}
```

**Output** : 
```text
invalid input syntax for type uuid: "invalid-uuid"
```

---

### **Conflict [409]** <br/>
**Body** : 
```JSON
{
    "salary_component_id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "rule_key": "max_amount",
    "rule_value": "5000000",
    "effective_from": "2026-01-01"
}
```

**Output** : 
```text
duplicate: ux_component_rule
```

---

## Update Salary Component Rule - PUT

### **Success [200]** <br/>
**Path Parameter** : `id` = 6f1c0a5e-2b7d-4c9a-8e3f-1d2c3b4a5e6f

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |
| Content-Type | application/json |

**Body** : 
```JSON
{
    "rule_value": "6000000",
    "notes": "Batas maksimal tunjangan (revisi)"
}
```

**Output** : 
```JSON
{
    "id": "6f1c0a5e-2b7d-4c9a-8e3f-1d2c3b4a5e6f",
    "salary_component_id": "ee95d72e-2eda-40c5-9c49-c55a381062cc",
    "rule_key": "max_amount",
    "rule_value": "6000000",
    "notes": "Batas maksimal tunjangan (revisi)",
    "effective_from": "2026-01-01T00:00:00Z",
    "effective_to": null,
    "created_at": "2026-11-27T11:46:00Z",
    "updated_at": "2026-11-27T12:30:00Z"
}
```

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

## Delete Salary Component Rule - DELETE

### **Success [204]** <br/>
**Path Parameter** : `id` = 6f1c0a5e-2b7d-4c9a-8e3f-1d2c3b4a5e6f

**Header** : <br/>
| key | Value |
| -------------- | -------------- |
| Authorization | Bearer <token_admin> |

**Output** : 
```text
No Content
```

---

### **Not Found [404]** <br/>
**Path Parameter** : `id` = 00000000-0000-0000-0000-000000000000

**Output** : 
```text
not found
```

---

---

# BMIS Management

> **BMIS (Business Management Information System)** module handles leave management, attendance, rosters, and overtime assignments.
> Semua endpoint membutuhkan header `Authorization: Bearer <token_admin>` dan hanya bisa diakses role **admin**.
> Format tanggal request: `YYYY-MM-DD`. Output UUID sebagai string, tanggal sebagai `YYYY-MM-DD`.

---

## Leave Types (`ref_leave_types`)

### **List - GET** `GET /api/bmis/leave-types`

### **Success [200]**
```JSON
{
    "data": [
        {
            "id": "a529a0ae-a5c5-4533-a72d-a22f47e49903",
            "name": "Annual Leave",
            "default_quota_per_year": 12
        }
    ]
}
```

### **Get By ID - GET** `GET /api/bmis/leave-types/{id}`

### **Success [200]**
```JSON
{
    "id": "a529a0ae-a5c5-4533-a72d-a22f47e49903",
    "name": "Annual Leave",
    "default_quota_per_year": 12
}
```

### **Create - POST** `POST /api/bmis/leave-types`

**Body**:
```JSON
{
    "name": "Sick Leave",
    "default_quota_per_year": 10
}
```

**Success [201]**:
```JSON
{
    "id": "new-uuid",
    "name": "Sick Leave",
    "default_quota_per_year": 10
}
```

### **Update - PUT** `PUT /api/bmis/leave-types/{id}`

**Body** (partial):
```JSON
{
    "name": "Sick Leave Updated"
}
```

### **Delete - DELETE** `DELETE /api/bmis/leave-types/{id}`

**Success [204]**

---

## Employee Rosters (`trx_employee_rosters`)

### **List - GET** `GET /api/bmis/rosters?employee_id={uuid}&office_id={uuid}&roster_date_from=2026-12-01&roster_date_to=2026-12-31`

### **Success [200]**
```JSON
{
    "data": [
        {
            "id": "uuid",
            "employee_id": "uuid",
            "office_id": "uuid",
            "roster_date": "2026-12-01",
            "shift_id": null
        }
    ]
}
```

### **Get By ID - GET** `GET /api/bmis/rosters/{id}`

### **Create - POST** `POST /api/bmis/rosters`

**Body**:
```JSON
{
    "employee_id": "uuid",
    "office_id": "uuid",
    "roster_date": "2026-12-01",
    "shift_id": "uuid"
}
```

**Required**: `employee_id`, `office_id`, `roster_date`

### **Update - PUT** `PUT /api/bmis/rosters/{id}`

### **Delete - DELETE** `DELETE /api/bmis/rosters/{id}`

**Success [204]**

---

## Attendances (`trx_attendances`)

### **List - GET** `GET /api/bmis/attendances?employee_id={uuid}&date_from=2026-12-01&date_to=2026-12-31&status=ON_TIME&source=MANUAL_ENTRY&office_id={uuid}`

### **Success [200]**
```JSON
{
    "data": [
        {
            "id": "uuid",
            "employee_id": "uuid",
            "roster_id": "uuid",
            "leave_request_id": null,
            "attendance_date": "2026-12-01",
            "office_id": "uuid",
            "status": "ON_TIME",
            "late_minutes": 0,
            "early_leave_minutes": 0,
            "work_duration_minutes": 480,
            "source": "MANUAL_ENTRY"
        }
    ]
}
```

### **Get By ID - GET** `GET /api/bmis/attendances/{id}`

### **Create - POST** `POST /api/bmis/attendances`

**Body**:
```JSON
{
    "employee_id": "uuid",
    "attendance_date": "2026-12-01",
    "office_id": "uuid",
    "status": "ON_TIME",
    "source": "MANUAL_ENTRY"
}
```

**Required**: `employee_id`, `attendance_date`, `office_id`

**Defaults**: `status`=`ON_TIME`, `source`=`MANUAL_ENTRY`, `late_minutes`=`0`, `early_leave_minutes`=`0`

### **Bulk Create - POST** `POST /api/bmis/attendances/bulk`

**Body** (array):
```JSON
[
    {
        "employee_id": "uuid",
        "attendance_date": "2026-12-01",
        "office_id": "uuid",
        "status": "ON_TIME",
        "source": "MANUAL_ENTRY"
    }
]
```

**Success [201]**:
```JSON
{
    "data": [...],
    "count": 1
}
```

### **Update - PUT** `PUT /api/bmis/attendances/{id}`

### **Delete - DELETE** `DELETE /api/bmis/attendances/{id}`

**Success [204]**

---

## Leave Requests (`trx_leave_requests`) — dengan Workflow

### **List - GET** `GET /api/bmis/leave-requests?employee_id={uuid}&leave_type_id={uuid}&status=DRAFT&date_from=2026-12-01&date_to=2026-12-31`

### **Success [200]**
```JSON
{
    "data": [
        {
            "id": "uuid",
            "employee_id": "uuid",
            "leave_type_id": "uuid",
            "start_date": "2026-12-10",
            "end_date": "2026-12-12",
            "duration_days": 3,
            "current_status": "DRAFT"
        }
    ]
}
```

### **Get By ID - GET** `GET /api/bmis/leave-requests/{id}`

### **Create - POST** `POST /api/bmis/leave-requests`

**Body**:
```JSON
{
    "employee_id": "uuid",
    "leave_type_id": "uuid",
    "start_date": "2026-12-10",
    "end_date": "2026-12-12"
}
```

**Required**: `employee_id`, `leave_type_id`, `start_date`, `end_date` (start_date <= end_date)

**Auto-computed**: `duration_days` (inclusive), `current_status` = `DRAFT`

**Validation**: No overlapping leave requests for same employee in DRAFT/SUBMITTED/APPROVED status.

### **Update - PUT** `PUT /api/bmis/leave-requests/{id}`

> Partial update. Field `current_status` tidak bisa diubah via PUT (gunakan workflow endpoints).

### **Delete - DELETE** `DELETE /api/bmis/leave-requests/{id}`

**Hanya boleh hapus jika status = DRAFT atau REJECTED.**

---

## Leave Request Workflow Endpoints

### **Submit - POST** `POST /api/bmis/leave-requests/{id}/submit`

**Dari**: `DRAFT` → **Ke**: `SUBMITTED`

### **Approve - POST** `POST /api/bmis/leave-requests/{id}/approve`

**Dari**: `SUBMITTED` → **Ke**: `APPROVED`

> **Side effect**: Otomatis membuat record `trx_attendances` untuk setiap hari di rentang cuti dengan:
> - `status` = `LEAVE`
> - `source` = `SYSTEM_LEAVE`
> - `leave_request_id` = id leave request
> - `office_id` diambil dari roster harian (fallback NULL)

### **Reject - POST** `POST /api/bmis/leave-requests/{id}/reject`

**Dari**: `SUBMITTED` → **Ke**: `REJECTED`

### **Cancel - POST** `POST /api/bmis/leave-requests/{id}/cancel`

**Dari**: `SUBMITTED` → **Ke**: `CANCELLED`

---

## Overtime Assignments (`trx_overtime_assignments`)

### **List - GET** `GET /api/bmis/overtime-assignments?employee_id={uuid}&day_type=WORKDAY&status=PLANNED&payroll_period=2026-12&date_from=2026-12-01&date_to=2026-12-31`

### **Success [200]**
```JSON
{
    "data": [
        {
            "id": "uuid",
            "overtime_order_id": "uuid",
            "employee_id": "uuid",
            "employee_roster_id": "uuid",
            "attendance_id": "uuid",
            "counted_minutes": 120,
            "day_type": "WORKDAY",
            "payroll_period": "2026-12",
            "status": "PLANNED",
            "is_locked": false
        }
    ]
}
```

### **Get By ID - GET** `GET /api/bmis/overtime-assignments/{id}`

### **Create - POST** `POST /api/bmis/overtime-assignments`

**Body**:
```JSON
{
    "overtime_order_id": "uuid",
    "employee_id": "uuid",
    "day_type": "WORKDAY",
    "payroll_period": "2026-12"
}
```

**Required**: `overtime_order_id` (harus exist di `payroll.overtime_orders`), `employee_id`

**Defaults**: `day_type`=`WORKDAY`, `status`=`PLANNED`, `is_locked`=false, `counted_minutes`=0

**Validasi**: `overtime_order_id` harus exist di tabel `payroll.overtime_orders`.

### **Update - PUT** `PUT /api/bmis/overtime-assignments/{id}`

> Partial update. Field `status` dan `is_locked` tidak bisa diubah via PUT (gunakan workflow endpoints).

### **Delete - DELETE** `DELETE /api/bmis/overtime-assignments/{id}`

**Hanya boleh hapus jika status = PLANNED atau REJECTED.**

---

## Overtime Assignment Workflow Endpoints

### **Verify - POST** `POST /api/bmis/overtime-assignments/{id}/verify`

**Dari**: `COMPLETED` → **Ke**: `VERIFIED`

### **Reject - POST** `POST /api/bmis/overtime-assignments/{id}/reject`

**Dari**: `PLANNED` atau `COMPLETED` → **Ke**: `REJECTED`

### **Lock - POST** `POST /api/bmis/overtime-assignments/{id}/lock`

Set `is_locked = true` (dari `false`)

---

## Error Responses Umum

| Kode | Kondisi | Format Output |
|------|---------|---------------|
| **400** | Field tidak dikenal / body kosong (PUT) / UUID invalid / tipe salah / constraint / overlap leave / invalid enum | `text` (plain) |
| **404** | ID tidak ditemukan / soft-deleted / resource tidak valid | `text` (plain) |
| **409** | Unique constraint violation | `text` (plain): `duplicate: <constraint_name>` |
| **500** | Kesalahan server lain | `text` (plain) |

---

---

# Ref Master Data (Generic CRUD)

> **Semua tabel di schema `ref` yang belum punya endpoint khusus (salary_components, salary_component_categories, salary_component_rules) kini dilayani via generic CRUD.**
> Endpoint: `GET/POST /api/ref/{table}`, `GET/PUT/DELETE /api/ref/{table}/{id}`
> Hanya role **admin** (header `Authorization: Bearer <token_admin>`).
> Format tanggal request: `YYYY-MM-DD`. Output UUID sebagai string, tanggal sebagai `YYYY-MM-DD`, JSONB sebagai object, numeric sebagai number.

## Daftar Tabel yang Didukung (23 tabel)

| Tabel | Soft Delete | Catatan |
|-------|-------------|---------|
| `bpjs_health_rates` | Ya | Tarif BPJS Kesehatan |
| `bpjs_labor_program_type` | Ya | Tipe program BPJS Tenaga Kerja |
| `bpjs_labor_rates` | Ya | Tarif BPJS Tenaga Kerja per program |
| `daily_rate_configs` | Ya | Konfigurasi daily rate (divisor_method, affected_components JSON) |
| `grade_salary_matrix` | Ya | Matriks gaji per grade |
| `job_expense_rates` | Ya | Tarif biaya jabatan |
| `job_levels` | Ya | Level jabatan |
| `leave_payroll_rules` | Ya | Aturan cuti untuk payroll |
| `monthly_component_configs` | Ya | Konfigurasi komponen bulanan (recipient_filter JSON) |
| `office_job_levels` | Ya | Mapping office - job level |
| `office_level_component_amounts` | Ya | Amount komponen per office/level/grade |
| `pay_grades` | Ya | Grade gaji |
| `pay_scheme_employment_types` | Ya | Mapping pay scheme - employment type |
| `pay_schemes` | Ya | Skema pembayaran |
| `payroll_auto_controls` | Ya | Kontrol otomatis payroll (run_filter JSON, execution_time TIME) |
| `position_job_levels` | Ya | Mapping posisi - job level |
| `progressive_tax_rates` | Ya | Tarif pajak progresif |
| `ptkp_categories` | Ya | Kategori PTKP |
| `ref_holidays` | **Tidak** (hard delete) | Hari libur nasional |
| `salary_component_eligibilities` | Ya | Eligibility komponen gaji (worker_category enum) |
| `ter_rates` | Ya | Tarif TER (insentif pajak) |
| `work_injury_office_tiers` | Ya | Tier kecelakaan kerja per office |
| `work_injury_rates` | Ya | Tarif kecelakaan kerja per tier |

> **Dikecualikan**: `config_revisions` (audit log, read-only), serta 3 tabel salary yang sudah punya endpoint khusus di atas.

## Contoh: `job_levels`

### **List - GET** `GET /api/ref/job_levels?is_active=true&level_code=SMOKE`

### **Success [200]**
```JSON
{
    "data": [
        {
            "id": "d99b78a4-e919-4cfc-ae89-0473a3bd435d",
            "level_code": "SMOKE_API",
            "level_name": "Smoke API 2",
            "level_order": 77,
            "level_category": "STRUCTURAL",
            "authority_description": null,
            "description": null,
            "echelon_id": null,
            "min_grade_id": null,
            "max_grade_id": null,
            "is_active": true,
            "created_at": "2026-11-27T12:00:00Z",
            "updated_at": "2026-11-27T12:05:00Z"
        }
    ]
}
```

### **Get By ID - GET** `GET /api/ref/job_levels/{id}`

### **Success [200]**
```JSON
{
    "id": "d99b78a4-e919-4cfc-ae89-0473a3bd435d",
    "level_code": "SMOKE_API",
    "level_name": "Smoke API 2",
    "level_order": 77,
    "level_category": "STRUCTURAL",
    "authority_description": null,
    "description": null,
    "echelon_id": null,
    "min_grade_id": null,
    "max_grade_id": null,
    "is_active": true,
    "created_at": "2026-11-27T12:00:00Z",
    "updated_at": "2026-11-27T12:05:00Z"
}
```

### **Not Found [404]**
```text
not found
```

### **Create - POST** `POST /api/ref/job_levels`

**Body**:
```JSON
{
    "level_code": "SMOKE_API",
    "level_name": "Smoke API",
    "level_order": 77,
    "is_active": true
}
```

**Success [201]**:
```JSON
{
    "id": "d99b78a4-e919-4cfc-ae89-0473a3bd435d",
    "level_code": "SMOKE_API",
    "level_name": "Smoke API",
    "level_order": 77,
    "level_category": "STRUCTURAL",
    "authority_description": null,
    "description": null,
    "echelon_id": null,
    "min_grade_id": null,
    "max_grade_id": null,
    "is_active": true,
    "created_at": "2026-11-27T12:00:00Z",
    "updated_at": "2026-11-27T12:00:00Z"
}
```

**Penjelasan**: Field yang tidak dikirim pakai default DB. `id` di-generate `gen_random_uuid()`, `created_by` otomatis diisi.

### **Update - PUT** `PUT /api/ref/job_levels/{id}`

**Body** (partial):
```JSON
{
    "level_name": "Smoke API 2"
}
```

**Success [200]**:
```JSON
{
    "id": "d99b78a4-e919-4cfc-ae89-0473a3bd435d",
    "level_code": "SMOKE_API",
    "level_name": "Smoke API 2",
    "level_order": 77,
    "level_category": "STRUCTURAL",
    "authority_description": null,
    "description": null,
    "echelon_id": null,
    "min_grade_id": null,
    "max_grade_id": null,
    "is_active": true,
    "created_at": "2026-11-27T12:00:00Z",
    "updated_at": "2026-11-27T12:05:00Z"
}
```

### **Delete - DELETE** `DELETE /api/ref/job_levels/{id}`

**Success [204]** (soft delete: set `deleted_at`, `deleted_by`)

---

## Contoh: `ref_holidays` (Hard Delete)

### **Create - POST** `POST /api/ref/ref_holidays`

**Body**:
```JSON
{
    "holiday_date": "2026-12-25",
    "holiday_name": "Natal",
    "is_joint_leave": true
}
```

**Success [201]**: mengembalikan row dengan `id` UUID (di-generate).

### **Delete - DELETE** `DELETE /api/ref/ref_holidays/{id}`

**Success [204]**: hard delete (baris benar-benar dihapus). Get setelah delete → **404**.

---

## Error Responses Umum

| Kode | Kondisi | Format Output |
|------|---------|---------------|
| **400** | Field tidak dikenal / body kosong (PUT) / UUID invalid / tipe salah / constraint | `text` (plain) |
| **404** | Tabel tidak dikenal / ID tidak ditemukan / soft-deleted | `text` (plain) |
| **409** | Unique constraint violation | `text` (plain): `duplicate: <constraint_name>` |
| **500** | Kesalahan server lain | `text` (plain) |

**Contoh 400 (field tidak dikenal)**:
```text
unknown field: bogus
```

**Contoh 400 (empty update)**:
```text
no fields to update
```

**Contoh 404 (unknown table)**:
```text
unknown table
```

---

---

## Quick Summary

| Kategori | Endpoint | Butuh Token | Butuh Role Admin |
|----------|----------|-------------|------------------|
| **Auth** | `GET /api/login` | Tidak | Tidak |
| **Auth** | `DELETE /api/logout` | Ya | Tidak |
| **Roles** | `GET /api/roles` | Ya | Ya |
| **Roles** | `GET /api/roles/{id}` | Ya | Ya |
| **Roles** | `POST /api/roles` | Ya | Ya |
| **Roles** | `PUT /api/roles/{id}` | Ya | Ya |
| **Roles** | `DELETE /api/roles/{id}` | Ya | Ya |
| **Permissions** | `GET /api/permissions` | Ya | Ya |
| **Permissions** | `GET /api/permissions/{id}` | Ya | Ya |
| **Permissions** | `POST /api/permissions` | Ya | Ya |
| **Permissions** | `PUT /api/permissions/{id}` | Ya | Ya |
| **Permissions** | `DELETE /api/permissions/{id}` | Ya | Ya |
| **Menus** | `GET /api/menus` | Ya | Ya |
| **Menus** | `GET /api/menus/{id}` | Ya | Ya |
| **Menus** | `POST /api/menus` | Ya | Ya |
| **Menus** | `PUT /api/menus/{id}` | Ya | Ya |
| **Menus** | `DELETE /api/menus/{id}` | Ya | Ya |
| **Mapping** | `GET /api/users/{id}/roles` | Ya | Ya |
| **Mapping** | `POST /api/users/{id}/roles` | Ya | Ya |
| **Mapping** | `DELETE /api/users/{id}/roles/{roleId}` | Ya | Ya |
| **Mapping** | `GET /api/roles/{id}/permissions` | Ya | Ya |
| **Mapping** | `POST /api/roles/{id}/permissions` | Ya | Ya |
| **Mapping** | `DELETE /api/roles/{id}/permissions/{permissionId}` | Ya | Ya |
| **Salary Component** | `GET /api/salary-components` | Ya | Ya |
| **Salary Component** | `GET /api/salary-components/{id}` | Ya | Ya |
| **Salary Component** | `POST /api/salary-components` | Ya | Ya |
| **Salary Component** | `PUT /api/salary-components/{id}` | Ya | Ya |
| **Salary Component** | `DELETE /api/salary-components/{id}` | Ya | Ya |
| **Salary Category** | `GET /api/salary-component-categories` | Ya | Ya |
| **Salary Category** | `GET /api/salary-component-categories/{id}` | Ya | Ya |
| **Salary Category** | `POST /api/salary-component-categories` | Ya | Ya |
| **Salary Category** | `PUT /api/salary-component-categories/{id}` | Ya | Ya |
| **Salary Category** | `DELETE /api/salary-component-categories/{id}` | Ya | Ya |
| **Salary Rule** | `GET /api/salary-component-rules` | Ya | Ya |
| **Salary Rule** | `GET /api/salary-component-rules/{id}` | Ya | Ya |
| **Salary Rule** | `POST /api/salary-component-rules` | Ya | Ya |
| **Salary Rule** | `PUT /api/salary-component-rules/{id}` | Ya | Ya |
| **Salary Rule** | `DELETE /api/salary-component-rules/{id}` | Ya | Ya |
| **Ref Master Data** | `GET /api/ref/{table}` | Ya | Ya |
| **Ref Master Data** | `GET /api/ref/{table}/{id}` | Ya | Ya |
| **Ref Master Data** | `POST /api/ref/{table}` | Ya | Ya |
| **Ref Master Data** | `PUT /api/ref/{table}/{id}` | Ya | Ya |
| **Ref Master Data** | `DELETE /api/ref/{table}/{id}` | Ya | Ya |
| **BMIS Leave Types** | `GET /api/bmis/leave-types` | Ya | Ya |
| **BMIS Leave Types** | `GET /api/bmis/leave-types/{id}` | Ya | Ya |
| **BMIS Leave Types** | `POST /api/bmis/leave-types` | Ya | Ya |
| **BMIS Leave Types** | `PUT /api/bmis/leave-types/{id}` | Ya | Ya |
| **BMIS Leave Types** | `DELETE /api/bmis/leave-types/{id}` | Ya | Ya |
| **BMIS Rosters** | `GET /api/bmis/rosters` | Ya | Ya |
| **BMIS Rosters** | `GET /api/bmis/rosters/{id}` | Ya | Ya |
| **BMIS Rosters** | `POST /api/bmis/rosters` | Ya | Ya |
| **BMIS Rosters** | `PUT /api/bmis/rosters/{id}` | Ya | Ya |
| **BMIS Rosters** | `DELETE /api/bmis/rosters/{id}` | Ya | Ya |
| **BMIS Attendances** | `GET /api/bmis/attendances` | Ya | Ya |
| **BMIS Attendances** | `GET /api/bmis/attendances/{id}` | Ya | Ya |
| **BMIS Attendances** | `POST /api/bmis/attendances` | Ya | Ya |
| **BMIS Attendances** | `POST /api/bmis/attendances/bulk` | Ya | Ya |
| **BMIS Attendances** | `PUT /api/bmis/attendances/{id}` | Ya | Ya |
| **BMIS Attendances** | `DELETE /api/bmis/attendances/{id}` | Ya | Ya |
| **BMIS Leave Requests** | `GET /api/bmis/leave-requests` | Ya | Ya |
| **BMIS Leave Requests** | `GET /api/bmis/leave-requests/{id}` | Ya | Ya |
| **BMIS Leave Requests** | `POST /api/bmis/leave-requests` | Ya | Ya |
| **BMIS Leave Requests** | `PUT /api/bmis/leave-requests/{id}` | Ya | Ya |
| **BMIS Leave Requests** | `DELETE /api/bmis/leave-requests/{id}` | Ya | Ya |
| **BMIS Leave Workflow** | `POST /api/bmis/leave-requests/{id}/submit` | Ya | Ya |
| **BMIS Leave Workflow** | `POST /api/bmis/leave-requests/{id}/approve` | Ya | Ya |
| **BMIS Leave Workflow** | `POST /api/bmis/leave-requests/{id}/reject` | Ya | Ya |
| **BMIS Leave Workflow** | `POST /api/bmis/leave-requests/{id}/cancel` | Ya | Ya |
| **BMIS Overtime** | `GET /api/bmis/overtime-assignments` | Ya | Ya |
| **BMIS Overtime** | `GET /api/bmis/overtime-assignments/{id}` | Ya | Ya |
| **BMIS Overtime** | `POST /api/bmis/overtime-assignments` | Ya | Ya |
| **BMIS Overtime** | `PUT /api/bmis/overtime-assignments/{id}` | Ya | Ya |
| **BMIS Overtime** | `DELETE /api/bmis/overtime-assignments/{id}` | Ya | Ya |
| **BMIS Overtime Workflow** | `POST /api/bmis/overtime-assignments/{id}/verify` | Ya | Ya |
| **BMIS Overtime Workflow** | `POST /api/bmis/overtime-assignments/{id}/reject` | Ya | Ya |
| **BMIS Overtime Workflow** | `POST /api/bmis/overtime-assignments/{id}/lock` | Ya | Ya |

---

## Cara Test di Postman/Bruno

### 1. Login (Public)
- Method: `GET`
- URL: `http://localhost:8080/api/login`
- Auth: **Basic Auth** → Username: `admin`, Password: `admin123`
- Atau manual header: `Authorization: Basic YWRtaW46YWRtaW4xMjM=`

### 2. Copy Token
Response: `{"token": "d08ff0b02559fb3c7759cf1c0a99e55a6c2b0692b42eae5726b9c45e242ba86d"}`

### 3. Test Endpoint Terproteksi
- Method: `GET` / `POST` / `PUT` / `DELETE`
- URL: `http://localhost:8080/api/roles` (contoh)
- Header: `Authorization: Bearer <token_dari_login>`
- Content-Type: `application/json` (untuk POST/PUT dengan body)

### 4. Cek Response Code
- `200` / `201` = Sukses
- `204` = Sukses tanpa body (delete)
- `400` = Validasi gagal / UUID tidak valid / melanggar constraint / field tidak dikenal
- `401` = Belum login / token expired
- `403` = Login tapi bukan admin
- `404` = Data tidak ditemukan / tabel tidak dikenal
- `409` = Duplikat (unique constraint)
- `500` = Kesalahan server