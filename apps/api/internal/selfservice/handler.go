package selfservice

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/auth"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

type Handler struct {
	store *Store
}

func NewHandler(db *database.Pool) *Handler {
	return &Handler{store: NewStore(db)}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func respondErr(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, errNotLinked):
		http.Error(w, "user is not linked to an employee", http.StatusNotFound)
	case errors.Is(err, errNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.Is(err, errInvalid):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		http.Error(w, "duplicate: "+pgErr.ConstraintName, http.StatusConflict)
	case errors.As(err, &pgErr) && (pgErr.Code == "23502" || pgErr.Code == "23503" ||
		pgErr.Code == "23514" || pgErr.Code == "22P02" || pgErr.Code == "22007" || pgErr.Code == "22008"):
		http.Error(w, pgErr.Message, http.StatusBadRequest)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func decodeBody(r *http.Request, v any) bool {
	return json.NewDecoder(r.Body).Decode(v) == nil
}

// employeeID mengambil employee yang terhubung ke user login.
func (h *Handler) employeeID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return "", false
	}
	id, err := h.store.EmployeeID(r.Context(), userID)
	if err != nil {
		respondErr(w, err)
		return "", false
	}
	return id, true
}

func monthRange(month string) (string, string, bool) {
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	start, err := time.Parse("2006-01", month)
	if err != nil {
		return "", "", false
	}
	return start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02"), true
}

func validDate(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}

// Profile godoc: GET /api/me/employee
func (h *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	employee, err := h.store.Profile(r.Context(), employeeID)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, employee)
}

// Attendances godoc: GET /api/me/attendances?month=YYYY-MM
func (h *Handler) Attendances(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	from, to, ok := monthRange(r.URL.Query().Get("month"))
	if !ok {
		http.Error(w, "invalid month, expected YYYY-MM", http.StatusBadRequest)
		return
	}
	list, err := h.store.Attendances(r.Context(), employeeID, from, to)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

// SaveAttendance godoc: POST /api/me/attendances
func (h *Handler) SaveAttendance(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	var in struct {
		AttendanceDate      string `json:"attendance_date"`
		Status              string `json:"status"`
		LateMinutes         *int   `json:"late_minutes"`
		EarlyLeaveMinutes   *int   `json:"early_leave_minutes"`
		WorkDurationMinutes *int   `json:"work_duration_minutes"`
	}
	if !decodeBody(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.AttendanceDate == "" {
		in.AttendanceDate = time.Now().Format("2006-01-02")
	}
	if !validDate(in.AttendanceDate) {
		http.Error(w, "attendance_date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	if in.AttendanceDate != time.Now().Format("2006-01-02") {
		http.Error(w, "self-service attendance can only be recorded for today", http.StatusBadRequest)
		return
	}
	if in.Status == "" {
		in.Status = "ON_TIME"
	}
	switch in.Status {
	case "ON_TIME", "LATE":
	default:
		http.Error(w, "status must be ON_TIME or LATE", http.StatusBadRequest)
		return
	}
	if (in.LateMinutes != nil && *in.LateMinutes < 0) ||
		(in.EarlyLeaveMinutes != nil && *in.EarlyLeaveMinutes < 0) ||
		(in.WorkDurationMinutes != nil && *in.WorkDurationMinutes < 0) {
		http.Error(w, "minutes must not be negative", http.StatusBadRequest)
		return
	}
	attendance, err := h.store.SaveAttendance(r.Context(), employeeID, in.AttendanceDate,
		in.Status, in.LateMinutes, in.EarlyLeaveMinutes, in.WorkDurationMinutes)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, attendance)
}

// LeaveRequests godoc: GET /api/me/leave-requests
func (h *Handler) LeaveRequests(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	list, err := h.store.LeaveRequests(r.Context(), employeeID)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

// CreateLeaveRequest godoc: POST /api/me/leave-requests
func (h *Handler) CreateLeaveRequest(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	var in struct {
		LeaveTypeID string `json:"leave_type_id"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date"`
	}
	if !decodeBody(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.LeaveTypeID == "" || in.StartDate == "" || in.EndDate == "" {
		http.Error(w, "leave_type_id, start_date, and end_date are required", http.StatusBadRequest)
		return
	}
	start, err := time.Parse("2006-01-02", in.StartDate)
	if err != nil {
		http.Error(w, "start_date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	end, err := time.Parse("2006-01-02", in.EndDate)
	if err != nil {
		http.Error(w, "end_date must be YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	if end.Before(start) {
		http.Error(w, "end_date must not be before start_date", http.StatusBadRequest)
		return
	}
	days := int(end.Sub(start).Hours()/24) + 1
	leave, err := h.store.CreateLeaveRequest(r.Context(), employeeID, in.LeaveTypeID, in.StartDate, in.EndDate, days)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, leave)
}

// CancelLeaveRequest godoc: POST /api/me/leave-requests/{id}/cancel
func (h *Handler) CancelLeaveRequest(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	if err := h.store.CancelLeaveRequest(r.Context(), employeeID, r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// LeaveBalances godoc: GET /api/me/leave-balance
func (h *Handler) LeaveBalances(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	list, err := h.store.LeaveBalances(r.Context(), employeeID)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

// OvertimeAssignments godoc: GET /api/me/overtime-assignments
func (h *Handler) OvertimeAssignments(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	list, err := h.store.OvertimeAssignments(r.Context(), employeeID)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

// CreateOvertimeAssignment godoc: POST /api/me/overtime-assignments
func (h *Handler) CreateOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	var in struct {
		DayType        string `json:"day_type"`
		PayrollPeriod  string `json:"payroll_period"`
		CountedMinutes int    `json:"counted_minutes"`
	}
	if !decodeBody(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	switch in.DayType {
	case "WORKDAY", "REST_DAY", "PUBLIC_HOLIDAY":
	default:
		http.Error(w, "day_type must be WORKDAY, REST_DAY, or PUBLIC_HOLIDAY", http.StatusBadRequest)
		return
	}
	if _, err := time.Parse("2006-01", in.PayrollPeriod); err != nil {
		http.Error(w, "payroll_period must be YYYY-MM", http.StatusBadRequest)
		return
	}
	if in.CountedMinutes <= 0 {
		http.Error(w, "counted_minutes must be greater than zero", http.StatusBadRequest)
		return
	}
	overtime, err := h.store.CreateOvertimeAssignment(r.Context(), employeeID,
		in.DayType, in.PayrollPeriod, in.CountedMinutes)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, overtime)
}

// CancelOvertimeAssignment godoc: POST /api/me/overtime-assignments/{id}/cancel
func (h *Handler) CancelOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := h.employeeID(w, r)
	if !ok {
		return
	}
	if err := h.store.CancelOvertimeAssignment(r.Context(), employeeID, r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
