package bmis

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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
	case errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.Is(err, errNoFields), errors.Is(err, errInvalidEnum), errors.Is(err, errInvalidDate),
		errors.Is(err, errLeaveOverlap), errors.Is(err, errNotFoundTarget):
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

func decodeBody(r *http.Request) (map[string]any, error) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	return body, nil
}

func decodeBulkBody(r *http.Request) ([]map[string]any, error) {
	var body []map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	return body, nil
}

func validateBody(t Table, body map[string]any) error {
	for _, f := range t.Fields {
		if f.Required {
			if _, ok := body[f.Name]; !ok {
				return errors.New(f.Name + " is required")
			}
		}
		if f.Kind == KEnum {
			if v, ok := body[f.Name].(string); ok && !IsValidEnum(f.EnumType, v) {
				return errors.New("invalid " + f.Name + ": " + v)
			}
		}
	}
	return nil
}

func (h *Handler) tableFromPath(resource string) Table {
	tableMap := map[string]string{
		"leave-types":          "ref_leave_types",
		"rosters":              "trx_employee_rosters",
		"attendances":          "trx_attendances",
		"leave-requests":       "trx_leave_requests",
		"overtime-assignments": "trx_overtime_assignments",
	}
	tname := tableMap[resource]
	return tableByName[tname]
}

// ========== leave-types (ref_leave_types) ==========

func (h *Handler) ListLeaveTypes(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("leave-types")
	filters := extractFilters(r, t)
	items, err := h.store.ListLeaveTypes(r.Context(), filters)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetLeaveType(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetLeaveType(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateLeaveType(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("leave-types")
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := validateBody(t, body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateLeaveType(r.Context(), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateLeaveType(w http.ResponseWriter, r *http.Request) {
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateLeaveType(r.Context(), r.PathValue("id"), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteLeaveType(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteLeaveType(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ========== rosters ==========

func (h *Handler) ListRosters(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("rosters")
	filters := extractFilters(r, t)
	// add date range
	if from := r.URL.Query().Get("roster_date_from"); from != "" {
		filters["roster_date_from"] = from
	}
	if to := r.URL.Query().Get("roster_date_to"); to != "" {
		filters["roster_date_to"] = to
	}
	items, err := h.store.ListRosters(r.Context(), filters)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetRoster(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetRoster(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateRoster(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("rosters")
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := validateBody(t, body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateRoster(r.Context(), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateRoster(w http.ResponseWriter, r *http.Request) {
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateRoster(r.Context(), r.PathValue("id"), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteRoster(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteRoster(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ========== attendances ==========

func (h *Handler) ListAttendances(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("attendances")
	filters := extractFilters(r, t)
	if from := r.URL.Query().Get("date_from"); from != "" {
		filters["date_from"] = from
	}
	if to := r.URL.Query().Get("date_to"); to != "" {
		filters["date_to"] = to
	}
	items, err := h.store.ListAttendances(r.Context(), filters)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetAttendance(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetAttendance(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateAttendance(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("attendances")
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := validateBody(t, body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateAttendance(r.Context(), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) CreateAttendancesBulk(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("attendances")
	items, err := decodeBulkBody(r)
	if err != nil {
		http.Error(w, "invalid request body (expected array)", http.StatusBadRequest)
		return
	}
	if len(items) == 0 {
		http.Error(w, "empty array", http.StatusBadRequest)
		return
	}
	for i, item := range items {
		if err := validateBody(t, item); err != nil {
			http.Error(w, "item "+strconv.Itoa(i)+": "+err.Error(), http.StatusBadRequest)
			return
		}
	}
	created, err := h.store.CreateAttendancesBulk(r.Context(), items)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": created, "count": len(created)})
}

func (h *Handler) UpdateAttendance(w http.ResponseWriter, r *http.Request) {
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateAttendance(r.Context(), r.PathValue("id"), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteAttendance(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteAttendance(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ========== leave-requests ==========

func (h *Handler) ListLeaveRequests(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("leave-requests")
	filters := extractFilters(r, t)
	if from := r.URL.Query().Get("date_from"); from != "" {
		filters["date_from"] = from
	}
	if to := r.URL.Query().Get("date_to"); to != "" {
		filters["date_to"] = to
	}
	items, err := h.store.ListLeaveRequests(r.Context(), filters)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetLeaveRequest(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetLeaveRequest(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateLeaveRequest(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("leave-requests")
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := validateBody(t, body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateLeaveRequest(r.Context(), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateLeaveRequest(w http.ResponseWriter, r *http.Request) {
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	// prevent status change via PUT
	delete(body, "current_status")
	item, err := h.store.UpdateLeaveRequest(r.Context(), r.PathValue("id"), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteLeaveRequest(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteLeaveRequest(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Workflow endpoints
func (h *Handler) SubmitLeaveRequest(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.SubmitLeaveRequest(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) ApproveLeaveRequest(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.ApproveLeaveRequest(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) RejectLeaveRequest(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.RejectLeaveRequest(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CancelLeaveRequest(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.CancelLeaveRequest(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// ========== overtime-assignments ==========

func (h *Handler) ListOvertimeAssignments(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("overtime-assignments")
	filters := extractFilters(r, t)
	if pp := r.URL.Query().Get("payroll_period"); pp != "" {
		filters["payroll_period"] = pp
	}
	if from := r.URL.Query().Get("date_from"); from != "" {
		filters["date_from"] = from
	}
	if to := r.URL.Query().Get("date_to"); to != "" {
		filters["date_to"] = to
	}
	items, err := h.store.ListOvertimeAssignments(r.Context(), filters)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetOvertimeAssignment(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	t := h.tableFromPath("overtime-assignments")
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := validateBody(t, body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateOvertimeAssignment(r.Context(), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	body, err := decodeBody(r)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateOvertimeAssignment(r.Context(), r.PathValue("id"), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteOvertimeAssignment(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Workflow endpoints
func (h *Handler) VerifyOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.VerifyOvertimeAssignment(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) RejectOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.RejectOvertimeAssignment(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) LockOvertimeAssignment(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.LockOvertimeAssignment(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// AttendanceRecap godoc: GET /api/bmis/attendance-recap?period=YYYY-MM
func (h *Handler) AttendanceRecap(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	if period == "" {
		http.Error(w, "period is required (YYYY-MM)", http.StatusBadRequest)
		return
	}
	start, err := time.Parse("2006-01", period)
	if err != nil {
		http.Error(w, "invalid period, expected YYYY-MM", http.StatusBadRequest)
		return
	}
	items, err := h.store.AttendanceRecap(r.Context(),
		start.Format("2006-01-02"), start.AddDate(0, 1, 0).Format("2006-01-02"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"period": period, "data": items})
}

// ========== helpers ==========

func extractFilters(r *http.Request, t Table) map[string]string {
	filters := map[string]string{}
	for name, vals := range r.URL.Query() {
		if _, ok := t.field(name); ok && len(vals) > 0 {
			filters[name] = vals[0]
		}
	}
	// also allow known filter params not in table fields (date_from, date_to, etc.)
	// they are handled in specific List methods
	return filters
}
