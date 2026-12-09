package payroll

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

type Handler struct {
	store *Store
}

// NewHandler membuat Handler.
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
	case errors.Is(err, ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.Is(err, ErrRunLocked):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrPeriodLocked):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrNoEmployees):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	case errors.Is(err, ErrNoPayAssignment):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	case errors.Is(err, ErrNoBPJSRate):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	case errors.Is(err, ErrNoTaxProfile):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	case errors.Is(err, ErrNoTaxRate):
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
	case errors.As(err, &pgErr) && (pgErr.Code == "23502" || pgErr.Code == "23503" ||
		pgErr.Code == "23514" || pgErr.Code == "22P02" || pgErr.Code == "22007" || pgErr.Code == "22008"):
		http.Error(w, pgErr.Message, http.StatusBadRequest)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

// CalculatePayrollRun handles POST /api/payroll/runs/{id}/calculate.
// Hanya admin yang bisa memicu perhitungan payroll.
func (h *Handler) CalculatePayrollRun(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.CalculateRun(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}