package bmis

import (
	"strconv"
	"strings"
)

// Kind menentukan cara decode input JSON dan cast SQL per kolom.
type Kind int

const (
	KText Kind = iota
	KInt
	KBool
	KDate
	KUUID
	KJSON
	KEnum // attendance_status, attendance_source, leave_request_status, day_type, overtime_assignment_status
)

type Field struct {
	Name     string
	Kind     Kind
	EnumType string // untuk KEnum: nama tipe enum di DB
	Required bool   // untuk create validation
	Default  string // default SQL expression (optional)
}

type Table struct {
	Name       string  // bmis.<name>
	Fields     []Field // business fields (audit excluded)
	SoftDelete bool    // tidak dipakai di bmis (semua hard delete)
	PK         string  // primary key column name (default "id")
}

// Enum types di schema bmis
const (
	EnumAttendanceStatus         = "attendance_status"
	EnumAttendanceSource         = "attendance_source"
	EnumLeaveRequestStatus       = "leave_request_status"
	EnumDayType                  = "day_type"
	EnumOvertimeAssignmentStatus = "overtime_assignment_status"
)

// Valid enum values untuk validasi input
var EnumValues = map[string][]string{
	EnumAttendanceStatus:         {"ON_TIME", "LATE", "ABSENT", "PERMITTED", "LEAVE"},
	EnumAttendanceSource:         {"SELF_SERVICE", "MANUAL_ENTRY", "SYSTEM_LEAVE"},
	EnumLeaveRequestStatus:       {"DRAFT", "SUBMITTED", "APPROVED", "REJECTED", "CANCELLED"},
	EnumDayType:                  {"WORKDAY", "REST_DAY", "PUBLIC_HOLIDAY"},
	EnumOvertimeAssignmentStatus: {"PLANNED", "COMPLETED", "VERIFIED", "REJECTED"},
}

func IsValidEnum(enumType, value string) bool {
	vals, ok := EnumValues[enumType]
	if !ok {
		return false
	}
	for _, v := range vals {
		if v == value {
			return true
		}
	}
	return false
}

// Tables adalah daftar tabel bmis yang dilayani
var Tables = []Table{
	// ref_leave_types - reference table, full CRUD
	{
		Name: "ref_leave_types",
		PK:   "id",
		Fields: []Field{
			{Name: "name", Kind: KText, Required: true},
			{Name: "default_quota_per_year", Kind: KInt, Required: false, Default: "0"},
		},
	},

	// trx_employee_rosters - roster harian karyawan
	{
		Name: "trx_employee_rosters",
		PK:   "id",
		Fields: []Field{
			{Name: "employee_id", Kind: KUUID, Required: true},
			{Name: "office_id", Kind: KUUID, Required: true},
			{Name: "roster_date", Kind: KDate, Required: true},
			{Name: "shift_id", Kind: KUUID, Required: false},
		},
	},

	// trx_attendances - kehadiran harian
	{
		Name: "trx_attendances",
		PK:   "id",
		Fields: []Field{
			{Name: "employee_id", Kind: KUUID, Required: true},
			{Name: "roster_id", Kind: KUUID, Required: false},
			{Name: "leave_request_id", Kind: KUUID, Required: false},
			{Name: "attendance_date", Kind: KDate, Required: true},
			{Name: "office_id", Kind: KUUID, Required: true},
			{Name: "status", Kind: KEnum, EnumType: EnumAttendanceStatus, Required: false, Default: "'ON_TIME'::attendance_status"},
			{Name: "late_minutes", Kind: KInt, Required: false, Default: "0"},
			{Name: "early_leave_minutes", Kind: KInt, Required: false, Default: "0"},
			{Name: "work_duration_minutes", Kind: KInt, Required: false},
			{Name: "source", Kind: KEnum, EnumType: EnumAttendanceSource, Required: false, Default: "'MANUAL_ENTRY'::attendance_source"},
		},
	},

	// trx_leave_requests - pengajuan cuti dengan workflow
	{
		Name: "trx_leave_requests",
		PK:   "id",
		Fields: []Field{
			{Name: "employee_id", Kind: KUUID, Required: true},
			{Name: "leave_type_id", Kind: KUUID, Required: true},
			{Name: "start_date", Kind: KDate, Required: true},
			{Name: "end_date", Kind: KDate, Required: true},
			{Name: "duration_days", Kind: KInt, Required: false}, // bisa dihitung otomatis
			{Name: "current_status", Kind: KEnum, EnumType: EnumLeaveRequestStatus, Required: false, Default: "'DRAFT'::leave_request_status"},
		},
	},

	// trx_overtime_assignments - assign lembur
	{
		Name: "trx_overtime_assignments",
		PK:   "id",
		Fields: []Field{
			{Name: "overtime_order_id", Kind: KUUID, Required: true},
			{Name: "employee_id", Kind: KUUID, Required: true},
			{Name: "employee_roster_id", Kind: KUUID, Required: false},
			{Name: "attendance_id", Kind: KUUID, Required: false},
			{Name: "counted_minutes", Kind: KInt, Required: false, Default: "0"},
			{Name: "day_type", Kind: KEnum, EnumType: EnumDayType, Required: false, Default: "'WORKDAY'::day_type"},
			{Name: "payroll_period", Kind: KText, Required: false}, // format YYYY-MM
			{Name: "status", Kind: KEnum, EnumType: EnumOvertimeAssignmentStatus, Required: false, Default: "'PLANNED'::overtime_assignment_status"},
			{Name: "is_locked", Kind: KBool, Required: false, Default: "false"},
		},
	},
}

var tableByName = func() map[string]Table {
	m := make(map[string]Table, len(Tables))
	for _, t := range Tables {
		m[t.Name] = t
	}
	return m
}()

func (t Table) field(name string) (Field, bool) {
	for _, f := range t.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// projection untuk SELECT - enum/text/date di-cast ke text untuk JSON output
func (t Table) projection() string {
	parts := []string{t.PK + "::text AS " + t.PK}
	for _, f := range t.Fields {
		expr := f.Name
		switch f.Kind {
		case KUUID, KDate:
			expr = f.Name + "::text"
		case KEnum:
			expr = f.Name + "::text" // enum di-cast ke text
		}
		parts = append(parts, expr+" AS "+f.Name)
	}
	return strings.Join(parts, ", ")
}

// placeholder untuk INSERT/UPDATE
func placeholder(f Field, n int) string {
	s := strconv.Itoa(n)
	switch f.Kind {
	case KDate:
		return "$" + s + "::date"
	case KUUID:
		return "$" + s + "::uuid"
	case KEnum:
		return "$" + s + "::bmis." + f.EnumType
	case KBool:
		return "$" + s
	case KInt:
		return "$" + s
	default:
		return "$" + s
	}
}
