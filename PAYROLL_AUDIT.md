# Payroll Menu & Backend Connectivity Audit

## Sidebar "Pengaturan Payroll" Dropdown Items

| Menu Item | Frontend Page | Backend API | DB Table | Status |
|-----------|---------------|-------------|----------|--------|
| **Validasi & Approval** | `ValidasiApproval.vue` | ❌ None | ❌ None | **LocalStorage only** (`bmis_shared_payroll_approval_v1`) |
| **Komponen Gaji** | `KomponenGaji.vue` + `KomponenGajiForm.vue` | ✅ `/api/salary-components` | ✅ `ref.salary_components` | **Connected** |
| **Grade Pegawai** | `GradePegawai.vue` + `GradePegawaiForm.vue` | ✅ `/api/ref/pay_grades` | ✅ `ref.pay_grades` | **Connected** |
| **Eselon / Level Jabatan** | `EselonJabatan.vue` + `EselonJabatanForm.vue` | ❌ None | ❌ None | **LocalStorage only** (`bmis_shared_payroll_eselon_v1`) |

---

## Backend API Routes (from `router.go`)

### Connected to DB
| Method | Path | Handler | DB Table/Schema |
|--------|------|---------|-----------------|
| GET | `/api/salary-components` | salary_component.List | `ref.salary_components` |
| GET | `/api/salary-components/{id}` | salary_component.Get | `ref.salary_components` |
| POST | `/api/salary-components` | salary_component.Create | `ref.salary_components` |
| PUT | `/api/salary-components/{id}` | salary_component.Update | `ref.salary_components` |
| DELETE | `/api/salary-components/{id}` | salary_component.Delete | `ref.salary_components` |
| GET | `/api/salary-component-categories` | salary_component.ListCategories | `ref.salary_component_categories` |
| GET | `/api/salary-component-categories/{id}` | salary_component.GetCategory | `ref.salary_component_categories` |
| POST | `/api/salary-component-categories` | salary_component.CreateCategory | `ref.salary_component_categories` |
| PUT | `/api/salary-component-categories/{id}` | salary_component.UpdateCategory | `ref.salary_component_categories` |
| DELETE | `/api/salary-component-categories/{id}` | salary_component.DeleteCategory | `ref.salary_component_categories` |
| GET | `/api/salary-component-rules` | salary_component.ListRules | `ref.salary_component_rules` |
| GET | `/api/salary-component-rules/{id}` | salary_component.GetRule | `ref.salary_component_rules` |
| POST | `/api/salary-component-rules` | salary_component.CreateRule | `ref.salary_component_rules` |
| PUT | `/api/salary-component-rules/{id}` | salary_component.UpdateRule | `ref.salary_component_rules` |
| DELETE | `/api/salary-component-rules/{id}` | salary_component.DeleteRule | `ref.salary_component_rules` |
| GET | `/api/ref/{table}` | refdata.List (generic) | **ref.\*** tables (incl. `ref.pay_grades`) |
| POST | `/api/ref/{table}` | refdata.Create (generic) | **ref.\*** tables |
| PUT | `/api/ref/{table}/{id}` | refdata.Update (generic) | **ref.\*** tables |
| DELETE | `/api/ref/{table}/{id}` | refdata.Delete (generic) | **ref.\*** tables |
| POST | `/api/payroll/runs/{id}/calculate` | payroll.CalculatePayrollRun | `payroll.*` tables (runs, items, etc.) |

### NOT Connected (Missing Backend Routes)
| Frontend Need | Missing Route | Notes |
|---------------|---------------|-------|
| Eselon / Level Jabatan | `/api/ref/echelons` or `/api/master/echelons` | Table `master.echelons` exists but NOT in `refdata.Tables` (served by `ref` schema only) |
| Validasi & Approval (data) | `/api/ref/payroll_approvals` or similar | No approval table in `ref` or `payroll` schema served via generic CRUD |
| Payroll calculation (trigger) | `/api/payroll/runs/{id}/calculate` | Exists but NO frontend page calls it |

---

## Frontend Composables & Repositories

| Composable | Repository | Backend Call | Data Source |
|------------|------------|--------------|-------------|
| `useKomponenGajiStore` | `komponenRepository` | `/api/salary-components` | **API (DB)** ✓ |
| `useGradePegawaiStore` | `gradeRepository` | `/api/ref/pay_grades` | **API (DB)** ✓ |
| `useEselonStore` | `eselonRepository` | ❌ None | **LocalStorage** (`bmis_shared_payroll_eselon_v1`) ✗ |
| `usePayrollApprovalStore` | `payrollApprovalRepository` | ❌ None | **LocalStorage** (`bmis_shared_payroll_approval_v1`) ✗ |

---

## DB Tables Reference

### `ref` schema (served by `/api/ref/{table}` generic CRUD)
- `salary_components` ✅
- `salary_component_categories` ✅
- `salary_component_rules` ✅
- `pay_grades` ✅ (Grade Pegawai)
- ... (20+ other tables)

### `master` schema (NOT served by any route)
- `echelons` → **Eselon / Level Jabatan** ❌

### `payroll` schema (served only by calculation endpoint)
- `attendance_summaries`
- `employee_bpjs_memberships`
- `payroll_items`
- `payroll_runs`
- `payroll_periods`
- ... (no approval table)

---

## Test Coverage

| Layer | Test Files | Coverage |
|-------|------------|----------|
| **Backend Unit** | `internal/payroll/tests/calc_test.go` | Payroll calculation logic only |
| **Backend Integration** | `tests/integration/router_test.go` | Readiness + basic 404 test only |
| **Frontend Unit** | `services/tests/payrollApi.test.ts` | API transformers only |
| **Frontend E2E** | `tests/e2e/payroll-navigation.spec.ts`, `payroll-validasi-approval.spec.ts`, `shell-sidebar.spec.ts` | Sidebar navigation + ValidasiApproval UI only |
| **Missing** | — | **No CRUD E2E tests for any payroll page** |

---

## Summary: What Works vs What Doesn't

### ✅ Working (Frontend ↔ Backend ↔ DB)
1. **Komponen Gaji** - Full CRUD via `/api/salary-components`
2. **Grade Pegawai** - Full CRUD via `/api/ref/pay_grades`

### ❌ Not Connected to Backend/DB
1. **Eselon / Level Jabatan** - Uses localStorage seed only. Backend has `master.echelons` table but no route exposes it.
2. **Validasi & Approval** - Uses localStorage seed only. No backend table/route for approval workflow.

### ⚠️ Backend Exists But Unused by Frontend
- `POST /api/payroll/runs/{id}/calculate` - Calculation endpoint exists but no frontend page triggers it.

---

## Recommended Fixes (If Scope Expands)

1. **Eselon**: Add `master.echelons` to a new `/api/master/{table}` route using `refdata.NewMasterHandler`, or move echelons to `ref` schema.
2. **Validasi & Approval**: Create `ref.payroll_approvals` table + expose via `/api/ref/payroll_approvals`, or create dedicated payroll approval endpoints.
3. **Tests**: Add E2E CRUD tests for Komponen Gaji & Grade Pegawai pages.