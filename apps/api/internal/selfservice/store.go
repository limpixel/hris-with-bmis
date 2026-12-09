package selfservice

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

var (
	errNotLinked = errors.New("user is not linked to an employee")
	errNotFound  = errors.New("not found")
	errInvalid   = errors.New("invalid input")
)

type Store struct {
	db *database.Pool
}

func NewStore(db *database.Pool) *Store {
	return &Store{db: db}
}

type Employee struct {
	ID             string `json:"id"`
	EmployeeNumber string `json:"employee_number"`
	FullName       string `json:"full_name"`
}

type Attendance struct {
	ID                  string `json:"id"`
	AttendanceDate      string `json:"attendance_date"`
	Status              string `json:"status"`
	LateMinutes         *int   `json:"late_minutes"`
	EarlyLeaveMinutes   *int   `json:"early_leave_minutes"`
	WorkDurationMinutes *int   `json:"work_duration_minutes"`
}

type LeaveRequest struct {
	ID           string `json:"id"`
	LeaveTypeID  string `json:"leave_type_id"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	DurationDays int    `json:"duration_days"`
	Status       string `json:"status"`
}

type LeaveBalance struct {
	LeaveTypeID string `json:"leave_type_id"`
	Name        string `json:"name"`
	Quota       *int   `json:"quota"`
	Used        int    `json:"used"`
	Remaining   *int   `json:"remaining"`
}

type OvertimeAssignment struct {
	ID             string `json:"id"`
	DayType        string `json:"day_type"`
	PayrollPeriod  string `json:"payroll_period"`
	CountedMinutes int    `json:"counted_minutes"`
	Status         string `json:"status"`
	IsLocked       bool   `json:"is_locked"`
}

const attendanceCols = `id::text,
	COALESCE(attendance_date::text, ''),
	COALESCE(status::text, ''),
	late_minutes,
	early_leave_minutes,
	work_duration_minutes`

func scanAttendance(row pgx.Row) (Attendance, error) {
	var a Attendance
	err := row.Scan(&a.ID, &a.AttendanceDate, &a.Status, &a.LateMinutes, &a.EarlyLeaveMinutes, &a.WorkDurationMinutes)
	return a, err
}

func (s *Store) EmployeeID(ctx context.Context, userID int) (string, error) {
	var id string
	err := s.db.Pgx.QueryRow(ctx, `
		SELECT e.id::text
		FROM master.employees e
		LEFT JOIN authorize.tbl_user u ON u.id_user = $1
		LEFT JOIN authorize.users au ON au.id = $1
		WHERE (e.employee_number = NULLIF(u.id_identitas, '') OR e.employee_number = au.nip)
		  AND (e.end_date IS NULL OR e.end_date >= CURRENT_DATE)
		ORDER BY e.start_date DESC NULLS LAST
		LIMIT 1`, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errNotLinked
	}
	if err != nil {
		return "", fmt.Errorf("find employee: %w", err)
	}
	return id, nil
}

func (s *Store) Profile(ctx context.Context, employeeID string) (Employee, error) {
	var e Employee
	err := s.db.Pgx.QueryRow(ctx, `
		SELECT e.id::text, COALESCE(e.employee_number, ''), COALESCE(p.full_name, '')
		FROM master.employees e
		JOIN master.people p ON p.id = e.person_id
		WHERE e.id = $1`, employeeID).Scan(&e.ID, &e.EmployeeNumber, &e.FullName)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, errNotFound
	}
	return e, err
}

func (s *Store) Attendances(ctx context.Context, employeeID, from, to string) ([]Attendance, error) {
	rows, err := s.db.Pgx.Query(ctx, `
		SELECT `+attendanceCols+`
		FROM bmis.trx_attendances
		WHERE employee_id = $1
		  AND attendance_date >= $2::date
		  AND attendance_date < $3::date
		ORDER BY attendance_date`, employeeID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Attendance{}
	for rows.Next() {
		var a Attendance
		if err := rows.Scan(&a.ID, &a.AttendanceDate, &a.Status, &a.LateMinutes, &a.EarlyLeaveMinutes, &a.WorkDurationMinutes); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (s *Store) SaveAttendance(ctx context.Context, employeeID, date, status string, late, early, work *int) (Attendance, error) {
	a, err := scanAttendance(s.db.Pgx.QueryRow(ctx, `
		UPDATE bmis.trx_attendances
		SET status = $3::bmis.attendance_status,
		    late_minutes = $4,
		    early_leave_minutes = $5,
		    work_duration_minutes = $6,
		    source = 'SELF_SERVICE'::bmis.attendance_source
		WHERE employee_id = $1 AND attendance_date = $2::date
		  AND (status IS NULL OR status NOT IN (
		      'LEAVE'::bmis.attendance_status,
		      'PERMITTED'::bmis.attendance_status
		  ))
		RETURNING `+attendanceCols, employeeID, date, status, late, early, work))
	if err == nil {
		return a, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Attendance{}, err
	}

	var exists bool
	if err := s.db.Pgx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM bmis.trx_attendances
			WHERE employee_id = $1 AND attendance_date = $2::date
		)`, employeeID, date).Scan(&exists); err != nil {
		return Attendance{}, err
	}
	if exists {
		return Attendance{}, fmt.Errorf("%w: attendance is already recorded as leave or permitted", errInvalid)
	}

	return scanAttendance(s.db.Pgx.QueryRow(ctx, `
		INSERT INTO bmis.trx_attendances
			(id, employee_id, attendance_date, status, late_minutes, early_leave_minutes, work_duration_minutes, source)
		VALUES
			(gen_random_uuid(), $1, $2::date, $3::bmis.attendance_status, $4, $5, $6, 'SELF_SERVICE'::bmis.attendance_source)
		RETURNING `+attendanceCols, employeeID, date, status, late, early, work))
}

const leaveRequestCols = `id::text,
	COALESCE(leave_type_id::text, ''),
	COALESCE(start_date::text, ''),
	COALESCE(end_date::text, ''),
	COALESCE(duration_days, 0),
	COALESCE(current_status::text, '')`

func scanLeaveRequest(row pgx.Row) (LeaveRequest, error) {
	var l LeaveRequest
	err := row.Scan(&l.ID, &l.LeaveTypeID, &l.StartDate, &l.EndDate, &l.DurationDays, &l.Status)
	return l, err
}

func (s *Store) LeaveRequests(ctx context.Context, employeeID string) ([]LeaveRequest, error) {
	rows, err := s.db.Pgx.Query(ctx, `
		SELECT `+leaveRequestCols+`
		FROM bmis.trx_leave_requests
		WHERE employee_id = $1
		ORDER BY start_date DESC NULLS LAST`, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []LeaveRequest{}
	for rows.Next() {
		var l LeaveRequest
		if err := rows.Scan(&l.ID, &l.LeaveTypeID, &l.StartDate, &l.EndDate, &l.DurationDays, &l.Status); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

func (s *Store) CreateLeaveRequest(ctx context.Context, employeeID, leaveTypeID, startDate, endDate string, days int) (LeaveRequest, error) {
	var overlap bool
	err := s.db.Pgx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM bmis.trx_leave_requests
			WHERE employee_id = $1
			  AND start_date IS NOT NULL
			  AND end_date IS NOT NULL
			  AND current_status IN (
			      'DRAFT'::bmis.leave_request_status,
			      'SUBMITTED'::bmis.leave_request_status,
			      'APPROVED'::bmis.leave_request_status
			  )
			  AND daterange(start_date, end_date, '[]') && daterange($2::date, $3::date, '[]')
		)`, employeeID, startDate, endDate).Scan(&overlap)
	if err != nil {
		return LeaveRequest{}, err
	}
	if overlap {
		return LeaveRequest{}, fmt.Errorf("%w: leave dates overlap an existing request", errInvalid)
	}

	return scanLeaveRequest(s.db.Pgx.QueryRow(ctx, `
		INSERT INTO bmis.trx_leave_requests
			(id, employee_id, leave_type_id, start_date, end_date, duration_days, current_status)
		VALUES
			(gen_random_uuid(), $1, $2, $3::date, $4::date, $5, 'SUBMITTED'::bmis.leave_request_status)
		RETURNING `+leaveRequestCols, employeeID, leaveTypeID, startDate, endDate, days))
}

func (s *Store) CancelLeaveRequest(ctx context.Context, employeeID, id string) error {
	tag, err := s.db.Pgx.Exec(ctx, `
		UPDATE bmis.trx_leave_requests
		SET current_status = 'CANCELLED'::bmis.leave_request_status
		WHERE id = $1 AND employee_id = $2
		  AND current_status IN ('DRAFT'::bmis.leave_request_status, 'SUBMITTED'::bmis.leave_request_status)`,
		id, employeeID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}

func (s *Store) LeaveBalances(ctx context.Context, employeeID string) ([]LeaveBalance, error) {
	rows, err := s.db.Pgx.Query(ctx, `
		SELECT lt.id::text,
		       COALESCE(lt.name, ''),
		       lt.default_quota_per_year::int,
		       COALESCE(SUM(lr.duration_days) FILTER (
		           WHERE lr.current_status = 'APPROVED'::bmis.leave_request_status
		             AND lr.start_date >= date_trunc('year', CURRENT_DATE)::date
		             AND lr.start_date < (date_trunc('year', CURRENT_DATE) + interval '1 year')::date
		       ), 0)::int
		FROM bmis.ref_leave_types lt
		LEFT JOIN bmis.trx_leave_requests lr
		  ON lr.leave_type_id = lt.id AND lr.employee_id = $1
		GROUP BY lt.id, lt.name, lt.default_quota_per_year
		ORDER BY lt.name`, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []LeaveBalance{}
	for rows.Next() {
		var b LeaveBalance
		var quota *int
		if err := rows.Scan(&b.LeaveTypeID, &b.Name, &quota, &b.Used); err != nil {
			return nil, err
		}
		b.Quota = quota
		if quota != nil {
			remaining := *quota - b.Used
			if remaining < 0 {
				remaining = 0
			}
			b.Remaining = &remaining
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

const overtimeCols = `id::text,
	COALESCE(day_type::text, ''),
	COALESCE(payroll_period, ''),
	COALESCE(counted_minutes, 0),
	COALESCE(status::text, ''),
	COALESCE(is_locked, false)`

func scanOvertime(row pgx.Row) (OvertimeAssignment, error) {
	var o OvertimeAssignment
	err := row.Scan(&o.ID, &o.DayType, &o.PayrollPeriod, &o.CountedMinutes, &o.Status, &o.IsLocked)
	return o, err
}

func (s *Store) OvertimeAssignments(ctx context.Context, employeeID string) ([]OvertimeAssignment, error) {
	rows, err := s.db.Pgx.Query(ctx, `
		SELECT `+overtimeCols+`
		FROM bmis.trx_overtime_assignments
		WHERE employee_id = $1
		ORDER BY payroll_period DESC NULLS LAST`, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []OvertimeAssignment{}
	for rows.Next() {
		var o OvertimeAssignment
		if err := rows.Scan(&o.ID, &o.DayType, &o.PayrollPeriod, &o.CountedMinutes, &o.Status, &o.IsLocked); err != nil {
			return nil, err
		}
		list = append(list, o)
	}
	return list, rows.Err()
}

func (s *Store) CreateOvertimeAssignment(ctx context.Context, employeeID, dayType, payrollPeriod string, minutes int) (OvertimeAssignment, error) {
	return scanOvertime(s.db.Pgx.QueryRow(ctx, `
		INSERT INTO bmis.trx_overtime_assignments
			(id, employee_id, counted_minutes, day_type, payroll_period, status, is_locked)
		VALUES
			(gen_random_uuid(), $1, $2, $3::bmis.day_type, $4, 'PLANNED'::bmis.overtime_assignment_status, false)
		RETURNING `+overtimeCols, employeeID, minutes, dayType, payrollPeriod))
}

func (s *Store) CancelOvertimeAssignment(ctx context.Context, employeeID, id string) error {
	tag, err := s.db.Pgx.Exec(ctx, `
		DELETE FROM bmis.trx_overtime_assignments
		WHERE id = $1 AND employee_id = $2
		  AND status = 'PLANNED'::bmis.overtime_assignment_status
		  AND is_locked = false`, id, employeeID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errNotFound
	}
	return nil
}
