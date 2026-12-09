package bmis

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

var (
	errNoFields       = errors.New("no fields to update")
	errInvalidEnum    = errors.New("invalid enum value")
	errInvalidDate    = errors.New("invalid date range")
	errLeaveOverlap   = errors.New("leave request overlaps with existing request")
	errNotFoundTarget = errors.New("referenced record not found")
)

type Store struct {
	db *database.Pool
}

func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

// ========== Generic CRUD Helpers ==========

func (s *Store) listGeneric(ctx context.Context, t Table, filters map[string]string, orderBy string) ([]map[string]any, error) {
	q := "SELECT " + t.projection() + " FROM bmis." + t.Name
	where := []string{}
	args := []any{}

	for name, val := range filters {
		f, ok := t.field(name)
		if !ok {
			continue
		}
		v, err := parseFilter(f.Kind, f.EnumType, val)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
		where = append(where, fmt.Sprintf("%s = $%d", name, len(args)))
	}

	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	if orderBy != "" {
		q += " ORDER BY " + orderBy
	} else {
		q += " ORDER BY " + t.PK
	}

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, t)
}

func (s *Store) getGeneric(ctx context.Context, t Table, id string) (map[string]any, error) {
	q := "SELECT " + t.projection() + " FROM bmis." + t.Name + " WHERE " + t.PK + " = $1"
	rows, err := s.db.Pgx.Query(ctx, q, id)
	if err != nil {
		return nil, err
	}
	list, err := scanRows(rows, t)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, pgx.ErrNoRows
	}
	return list[0], nil
}

func (s *Store) createGeneric(ctx context.Context, t Table, body map[string]any) (map[string]any, error) {
	cols := []string{t.PK}
	vals := []string{"gen_random_uuid()"}
	args := []any{}

	for _, f := range t.Fields {
		v, ok := body[f.Name]
		if !ok {
			if f.Default != "" {
				vals = append(vals, f.Default)
				cols = append(cols, f.Name)
			}
			continue
		}
		args = append(args, v)
		cols = append(cols, f.Name)
		vals = append(vals, placeholder(f, len(args)))
	}

	q := fmt.Sprintf("INSERT INTO bmis.%s (%s) VALUES (%s) RETURNING %s",
		t.Name, strings.Join(cols, ", "), strings.Join(vals, ", "), t.projection())
	return s.one(ctx, t, q, args...)
}

func (s *Store) updateGeneric(ctx context.Context, t Table, id string, body map[string]any) (map[string]any, error) {
	sets := []string{}
	args := []any{}

	for _, f := range t.Fields {
		v, ok := body[f.Name]
		if !ok {
			continue
		}
		args = append(args, v)
		sets = append(sets, f.Name+" = "+placeholder(f, len(args)))
	}
	if len(sets) == 0 {
		return nil, errNoFields
	}

	args = append(args, id)
	q := fmt.Sprintf("UPDATE bmis.%s SET %s WHERE %s = $%d RETURNING %s",
		t.Name, strings.Join(sets, ", "), t.PK, len(args), t.projection())
	return s.one(ctx, t, q, args...)
}

func (s *Store) deleteGeneric(ctx context.Context, t Table, id string) error {
	q := "DELETE FROM bmis." + t.Name + " WHERE " + t.PK + " = $1"
	tag, err := s.db.Pgx.Exec(ctx, q, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Store) one(ctx context.Context, t Table, q string, args ...any) (map[string]any, error) {
	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	list, err := scanRows(rows, t)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, pgx.ErrNoRows
	}
	return list[0], nil
}

func scanRows(rows pgx.Rows, t Table) ([]map[string]any, error) {
	defer rows.Close()
	fields := rows.FieldDescriptions()
	var out []map[string]any
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		m := make(map[string]any, len(vals))
		for i, fd := range fields {
			m[fd.Name] = vals[i]
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func parseFilter(k Kind, enumType, val string) (any, error) {
	switch k {
	case KBool:
		return strconv.ParseBool(val)
	case KInt:
		return strconv.ParseInt(val, 10, 64)
	case KEnum:
		if !IsValidEnum(enumType, val) {
			return nil, fmt.Errorf("%w: %s not in %s", errInvalidEnum, val, enumType)
		}
		return val, nil
	case KDate:
		// validate date format
		if _, err := time.Parse("2006-01-02", val); err != nil {
			return nil, fmt.Errorf("%w: %s", errInvalidDate, val)
		}
		return val, nil
	default:
		return val, nil
	}
}

// ========== ref_leave_types (Generic CRUD) ==========

func (s *Store) ListLeaveTypes(ctx context.Context, filters map[string]string) ([]map[string]any, error) {
	return s.listGeneric(ctx, tableByName["ref_leave_types"], filters, "name")
}

func (s *Store) GetLeaveType(ctx context.Context, id string) (map[string]any, error) {
	return s.getGeneric(ctx, tableByName["ref_leave_types"], id)
}

func (s *Store) CreateLeaveType(ctx context.Context, body map[string]any) (map[string]any, error) {
	return s.createGeneric(ctx, tableByName["ref_leave_types"], body)
}

func (s *Store) UpdateLeaveType(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return s.updateGeneric(ctx, tableByName["ref_leave_types"], id, body)
}

func (s *Store) DeleteLeaveType(ctx context.Context, id string) error {
	return s.deleteGeneric(ctx, tableByName["ref_leave_types"], id)
}

// ========== trx_employee_rosters ==========

func (s *Store) ListRosters(ctx context.Context, filters map[string]string) ([]map[string]any, error) {
	t := tableByName["trx_employee_rosters"]
	// date range filters
	q := "SELECT " + t.projection() + " FROM bmis.trx_employee_rosters"
	where := []string{}
	args := []any{}

	for name, val := range filters {
		f, ok := t.field(name)
		if !ok {
			// handle date range
			if name == "roster_date_from" || name == "roster_date_to" {
				continue // handled below
			}
			continue
		}
		v, err := parseFilter(f.Kind, f.EnumType, val)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
		where = append(where, fmt.Sprintf("%s = $%d", name, len(args)))
	}

	if from := filters["roster_date_from"]; from != "" {
		if _, err := time.Parse("2006-01-02", from); err == nil {
			args = append(args, from)
			where = append(where, fmt.Sprintf("roster_date >= $%d", len(args)))
		}
	}
	if to := filters["roster_date_to"]; to != "" {
		if _, err := time.Parse("2006-01-02", to); err == nil {
			args = append(args, to)
			where = append(where, fmt.Sprintf("roster_date <= $%d", len(args)))
		}
	}

	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY roster_date, employee_id"

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, t)
}

func (s *Store) GetRoster(ctx context.Context, id string) (map[string]any, error) {
	return s.getGeneric(ctx, tableByName["trx_employee_rosters"], id)
}

func (s *Store) CreateRoster(ctx context.Context, body map[string]any) (map[string]any, error) {
	return s.createGeneric(ctx, tableByName["trx_employee_rosters"], body)
}

func (s *Store) UpdateRoster(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return s.updateGeneric(ctx, tableByName["trx_employee_rosters"], id, body)
}

func (s *Store) DeleteRoster(ctx context.Context, id string) error {
	return s.deleteGeneric(ctx, tableByName["trx_employee_rosters"], id)
}

// ========== trx_attendances ==========

func (s *Store) ListAttendances(ctx context.Context, filters map[string]string) ([]map[string]any, error) {
	t := tableByName["trx_attendances"]
	q := "SELECT " + t.projection() + " FROM bmis.trx_attendances"
	where := []string{}
	args := []any{}

	for name, val := range filters {
		f, ok := t.field(name)
		if !ok {
			if name == "date_from" || name == "date_to" {
				continue
			}
			continue
		}
		v, err := parseFilter(f.Kind, f.EnumType, val)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
		where = append(where, fmt.Sprintf("%s = $%d", name, len(args)))
	}

	if from := filters["date_from"]; from != "" {
		if _, err := time.Parse("2006-01-02", from); err == nil {
			args = append(args, from)
			where = append(where, fmt.Sprintf("attendance_date >= $%d", len(args)))
		}
	}
	if to := filters["date_to"]; to != "" {
		if _, err := time.Parse("2006-01-02", to); err == nil {
			args = append(args, to)
			where = append(where, fmt.Sprintf("attendance_date <= $%d", len(args)))
		}
	}

	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY attendance_date, employee_id"

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, t)
}

func (s *Store) GetAttendance(ctx context.Context, id string) (map[string]any, error) {
	return s.getGeneric(ctx, tableByName["trx_attendances"], id)
}

func (s *Store) CreateAttendance(ctx context.Context, body map[string]any) (map[string]any, error) {
	return s.createGeneric(ctx, tableByName["trx_attendances"], body)
}

func (s *Store) CreateAttendancesBulk(ctx context.Context, items []map[string]any) ([]map[string]any, error) {
	t := tableByName["trx_attendances"]
	if len(items) == 0 {
		return nil, errors.New("no items to insert")
	}

	// Build multi-row insert - collect all column names first
	allCols := []string{t.PK}
	for _, f := range t.Fields {
		allCols = append(allCols, f.Name)
	}

	valsList := []string{}
	allArgs := []any{}

	for _, item := range items {
		rowVals := []string{"gen_random_uuid()"} // id
		rowArgs := []any{}
		baseIdx := len(allArgs) // track starting index for this row

		for _, f := range t.Fields {
			v, ok := item[f.Name]
			if !ok {
				if f.Default != "" {
					rowVals = append(rowVals, f.Default)
				} else {
					rowVals = append(rowVals, "NULL")
				}
				continue
			}
			rowArgs = append(rowArgs, v)
			rowVals = append(rowVals, placeholder(f, baseIdx+len(rowArgs)))
		}
		allArgs = append(allArgs, rowArgs...)
		valsList = append(valsList, "("+strings.Join(rowVals, ", ")+")")
	}

	q := fmt.Sprintf("INSERT INTO bmis.%s (%s) VALUES %s RETURNING %s",
		t.Name, strings.Join(allCols, ", "), strings.Join(valsList, ", "), t.projection())

	rows, err := s.db.Pgx.Query(ctx, q, allArgs...)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, t)
}

func (s *Store) UpdateAttendance(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	return s.updateGeneric(ctx, tableByName["trx_attendances"], id, body)
}

func (s *Store) DeleteAttendance(ctx context.Context, id string) error {
	return s.deleteGeneric(ctx, tableByName["trx_attendances"], id)
}

// ========== trx_leave_requests ==========

func (s *Store) ListLeaveRequests(ctx context.Context, filters map[string]string) ([]map[string]any, error) {
	t := tableByName["trx_leave_requests"]
	q := "SELECT " + t.projection() + " FROM bmis.trx_leave_requests"
	where := []string{}
	args := []any{}

	for name, val := range filters {
		f, ok := t.field(name)
		if !ok {
			if name == "date_from" || name == "date_to" {
				continue
			}
			continue
		}
		v, err := parseFilter(f.Kind, f.EnumType, val)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
		where = append(where, fmt.Sprintf("%s = $%d", name, len(args)))
	}

	if from := filters["date_from"]; from != "" {
		if _, err := time.Parse("2006-01-02", from); err == nil {
			args = append(args, from)
			where = append(where, fmt.Sprintf("start_date >= $%d", len(args)))
		}
	}
	if to := filters["date_to"]; to != "" {
		if _, err := time.Parse("2006-01-02", to); err == nil {
			args = append(args, to)
			where = append(where, fmt.Sprintf("end_date <= $%d", len(args)))
		}
	}

	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY start_date, employee_id"

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, t)
}

func (s *Store) GetLeaveRequest(ctx context.Context, id string) (map[string]any, error) {
	return s.getGeneric(ctx, tableByName["trx_leave_requests"], id)
}

func (s *Store) CreateLeaveRequest(ctx context.Context, body map[string]any) (map[string]any, error) {
	// validate date range
	start, ok := body["start_date"].(string)
	if !ok {
		return nil, errors.New("start_date required")
	}
	end, ok := body["end_date"].(string)
	if !ok {
		return nil, errors.New("end_date required")
	}
	if start > end {
		return nil, errInvalidDate
	}

	// compute duration_days if not provided
	if _, ok := body["duration_days"]; !ok {
		startTime, _ := time.Parse("2006-01-02", start)
		endTime, _ := time.Parse("2006-01-02", end)
		days := int(endTime.Sub(startTime).Hours()/24) + 1
		body["duration_days"] = int64(days)
	}

	// set default status DRAFT
	if _, ok := body["current_status"]; !ok {
		body["current_status"] = "DRAFT"
	}

	// check overlap with existing leave requests for same employee
	empID := body["employee_id"]
	var count int
	err := s.db.Pgx.QueryRow(ctx,
		`SELECT count(*) FROM bmis.trx_leave_requests 
		 WHERE employee_id = $1 AND current_status IN ('DRAFT','SUBMITTED','APPROVED')
		 AND NOT (end_date < $2 OR start_date > $3)`,
		empID, start, end).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errLeaveOverlap
	}

	return s.createGeneric(ctx, tableByName["trx_leave_requests"], body)
}

func (s *Store) UpdateLeaveRequest(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	// prevent status change via generic update (use workflow endpoints)
	delete(body, "current_status")
	return s.updateGeneric(ctx, tableByName["trx_leave_requests"], id, body)
}

func (s *Store) DeleteLeaveRequest(ctx context.Context, id string) error {
	// only allow delete if status is DRAFT or REJECTED
	var status string
	err := s.db.Pgx.QueryRow(ctx, `SELECT current_status::text FROM bmis.trx_leave_requests WHERE id = $1`, id).Scan(&status)
	if err != nil {
		return err
	}
	if status != "DRAFT" && status != "REJECTED" {
		return errors.New("can only delete leave request in DRAFT or REJECTED status")
	}
	return s.deleteGeneric(ctx, tableByName["trx_leave_requests"], id)
}

// Workflow: Submit
func (s *Store) SubmitLeaveRequest(ctx context.Context, id string) (map[string]any, error) {
	return s.updateStatus(ctx, id, "SUBMITTED", "DRAFT")
}

// Workflow: Approve - with auto-generate attendances
func (s *Store) ApproveLeaveRequest(ctx context.Context, id string) (map[string]any, error) {
	tx, err := s.db.Pgx.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Get leave request details
	var empID, leaveTypeID, startDate, endDate string
	var durationDays int
	err = tx.QueryRow(ctx,
		`SELECT employee_id::text, leave_type_id::text, start_date::text, end_date::text, duration_days 
		 FROM bmis.trx_leave_requests WHERE id = $1 AND current_status = 'SUBMITTED'`, id).
		Scan(&empID, &leaveTypeID, &startDate, &endDate, &durationDays)
	if err == pgx.ErrNoRows {
		return nil, errors.New("leave request not found or not in SUBMITTED status")
	}
	if err != nil {
		return nil, err
	}

	// 2. Update status to APPROVED
	_, err = tx.Exec(ctx,
		`UPDATE bmis.trx_leave_requests SET current_status = 'APPROVED'::bmis.leave_request_status WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}

	// 3. Generate attendances for each day in range
	// Find office_id from roster for each date, or fallback to NULL
	_, err = tx.Exec(ctx,
		`INSERT INTO bmis.trx_attendances (id, employee_id, attendance_date, office_id, status, source, leave_request_id)
		 SELECT gen_random_uuid(), $1::uuid, d::date, 
		        COALESCE((SELECT office_id FROM bmis.trx_employee_rosters 
		                  WHERE employee_id = $1::uuid AND roster_date = d::date LIMIT 1), NULL),
		        'LEAVE'::bmis.attendance_status, 'SYSTEM_LEAVE'::bmis.attendance_source, $2::uuid
		 FROM generate_series($3::date, $4::date, '1 day') d`,
		empID, id, startDate, endDate)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Return updated leave request
	return s.GetLeaveRequest(ctx, id)
}

// Workflow: Reject
func (s *Store) RejectLeaveRequest(ctx context.Context, id string) (map[string]any, error) {
	return s.updateStatus(ctx, id, "REJECTED", "SUBMITTED")
}

// Workflow: Cancel (from SUBMITTED back to DRAFT? or CANCELLED)
func (s *Store) CancelLeaveRequest(ctx context.Context, id string) (map[string]any, error) {
	return s.updateStatus(ctx, id, "CANCELLED", "SUBMITTED")
}

func (s *Store) updateStatus(ctx context.Context, id, newStatus, fromStatus string) (map[string]any, error) {
	tag, err := s.db.Pgx.Exec(ctx,
		`UPDATE bmis.trx_leave_requests SET current_status = $3::bmis.leave_request_status 
		 WHERE id = $1 AND current_status = $2::bmis.leave_request_status`, id, fromStatus, newStatus)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, fmt.Errorf("leave request not found or not in %s status", fromStatus)
	}
	return s.GetLeaveRequest(ctx, id)
}

// ========== trx_overtime_assignments ==========

func (s *Store) ListOvertimeAssignments(ctx context.Context, filters map[string]string) ([]map[string]any, error) {
	t := tableByName["trx_overtime_assignments"]
	q := "SELECT " + t.projection() + " FROM bmis.trx_overtime_assignments"
	where := []string{}
	args := []any{}

	for name, val := range filters {
		f, ok := t.field(name)
		if !ok {
			if name == "date_from" || name == "date_to" {
				continue
			}
			continue
		}
		v, err := parseFilter(f.Kind, f.EnumType, val)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
		where = append(where, fmt.Sprintf("%s = $%d", name, len(args)))
	}

	// payroll_period filter (exact match)
	if pp := filters["payroll_period"]; pp != "" {
		args = append(args, pp)
		where = append(where, fmt.Sprintf("payroll_period = $%d", len(args)))
	}

	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY payroll_period, employee_id"

	rows, err := s.db.Pgx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return scanRows(rows, t)
}

func (s *Store) GetOvertimeAssignment(ctx context.Context, id string) (map[string]any, error) {
	return s.getGeneric(ctx, tableByName["trx_overtime_assignments"], id)
}

func (s *Store) CreateOvertimeAssignment(ctx context.Context, body map[string]any) (map[string]any, error) {
	// validate overtime_order_id exists in payroll.overtime_orders
	if oid, ok := body["overtime_order_id"].(string); ok {
		var exists bool
		err := s.db.Pgx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM payroll.overtime_orders WHERE id = $1::uuid)`, oid).Scan(&exists)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, fmt.Errorf("%w: overtime_order_id %s", errNotFoundTarget, oid)
		}
	}
	return s.createGeneric(ctx, tableByName["trx_overtime_assignments"], body)
}

func (s *Store) UpdateOvertimeAssignment(ctx context.Context, id string, body map[string]any) (map[string]any, error) {
	// prevent status change via generic update (use workflow endpoints)
	delete(body, "status")
	delete(body, "is_locked")
	return s.updateGeneric(ctx, tableByName["trx_overtime_assignments"], id, body)
}

func (s *Store) DeleteOvertimeAssignment(ctx context.Context, id string) error {
	var status string
	err := s.db.Pgx.QueryRow(ctx, `SELECT status::text FROM bmis.trx_overtime_assignments WHERE id = $1`, id).Scan(&status)
	if err != nil {
		return err
	}
	if status != "PLANNED" && status != "REJECTED" {
		return errors.New("can only delete overtime assignment in PLANNED or REJECTED status")
	}
	return s.deleteGeneric(ctx, tableByName["trx_overtime_assignments"], id)
}

// Workflow: Verify
func (s *Store) VerifyOvertimeAssignment(ctx context.Context, id string) (map[string]any, error) {
	tag, err := s.db.Pgx.Exec(ctx,
		`UPDATE bmis.trx_overtime_assignments SET status = 'VERIFIED'::overtime_assignment_status 
		 WHERE id = $1 AND status = 'COMPLETED'::overtime_assignment_status`, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, errors.New("overtime assignment not found or not in COMPLETED status")
	}
	return s.GetOvertimeAssignment(ctx, id)
}

// Workflow: Reject
func (s *Store) RejectOvertimeAssignment(ctx context.Context, id string) (map[string]any, error) {
	tag, err := s.db.Pgx.Exec(ctx,
		`UPDATE bmis.trx_overtime_assignments SET status = 'REJECTED'::overtime_assignment_status 
		 WHERE id = $1 AND status IN ('PLANNED','COMPLETED')`, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, errors.New("overtime assignment not found or not in PLANNED/COMPLETED status")
	}
	return s.GetOvertimeAssignment(ctx, id)
}

// Workflow: Lock
func (s *Store) LockOvertimeAssignment(ctx context.Context, id string) (map[string]any, error) {
	tag, err := s.db.Pgx.Exec(ctx,
		`UPDATE bmis.trx_overtime_assignments SET is_locked = true 
		 WHERE id = $1 AND is_locked = false`, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, errors.New("overtime assignment not found or already locked")
	}
	return s.GetOvertimeAssignment(ctx, id)
}

// AttendanceRecapRow adalah rekap kehadiran seorang karyawan per bulan.
type AttendanceRecapRow struct {
	EmployeeID          string `json:"employee_id"`
	Period              string `json:"period"`
	OnTime              int    `json:"on_time"`
	Late                int    `json:"late"`
	Absent              int    `json:"absent"`
	Permitted           int    `json:"permitted"`
	Leave               int    `json:"leave"`
	LateMinutes         int    `json:"late_minutes"`
	EarlyLeaveMinutes   int    `json:"early_leave_minutes"`
	WorkDurationMinutes int    `json:"work_duration_minutes"`
}

// AttendanceRecap menghitung rekap kehadiran per karyawan pada rentang tanggal.
func (s *Store) AttendanceRecap(ctx context.Context, from, to string) ([]AttendanceRecapRow, error) {
	rows, err := s.db.Pgx.Query(ctx, `
		SELECT employee_id::text,
		       to_char(attendance_date, 'YYYY-MM'),
		       count(*) FILTER (WHERE status = 'ON_TIME')::int,
		       count(*) FILTER (WHERE status = 'LATE')::int,
		       count(*) FILTER (WHERE status = 'ABSENT')::int,
		       count(*) FILTER (WHERE status = 'PERMITTED')::int,
		       count(*) FILTER (WHERE status = 'LEAVE')::int,
		       COALESCE(sum(late_minutes), 0)::int,
		       COALESCE(sum(early_leave_minutes), 0)::int,
		       COALESCE(sum(work_duration_minutes), 0)::int
		FROM bmis.trx_attendances
		WHERE attendance_date >= $1::date AND attendance_date < $2::date
		GROUP BY employee_id, to_char(attendance_date, 'YYYY-MM')
		ORDER BY employee_id`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []AttendanceRecapRow
	for rows.Next() {
		var row AttendanceRecapRow
		if err := rows.Scan(&row.EmployeeID, &row.Period, &row.OnTime, &row.Late,
			&row.Absent, &row.Permitted, &row.Leave, &row.LateMinutes,
			&row.EarlyLeaveMinutes, &row.WorkDurationMinutes); err != nil {
			return nil, err
		}
		list = append(list, row)
	}
	return list, rows.Err()
}
