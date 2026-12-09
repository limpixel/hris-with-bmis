package refdata

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

type Handler struct {
	store  *Store
	tables map[string]Table
}

func NewHandler(db *database.Pool) *Handler {
	return &Handler{store: NewStore(db), tables: tableByName}
}

func NewMasterHandler(db *database.Pool) *Handler {
	return &Handler{store: NewStore(db), tables: masterTableByName}
}

func NewPayrollHandler(db *database.Pool) *Handler {
	return &Handler{store: NewStore(db), tables: payrollTableByName}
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
	case errors.Is(err, errNoFields), errors.Is(err, errBadParam), errors.Is(err, errBadBody):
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

func (h *Handler) lookup(r *http.Request) (Table, bool) {
	t, ok := h.tables[r.PathValue("table")]
	return t, ok
}

func decodeBody(r *http.Request, t Table) (map[string]json.RawMessage, error) {
	var body map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, errBadBody
	}
	for name := range body {
		if _, ok := t.field(name); !ok {
			return nil, errors.New("unknown field: " + name)
		}
	}
	return body, nil
}

// List godoc: GET /api/ref/{table}?field=value
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	t, ok := h.lookup(r)
	if !ok {
		http.Error(w, "unknown table", http.StatusNotFound)
		return
	}
	filters := map[string]string{}
	for name, vals := range r.URL.Query() {
		if _, ok := t.field(name); ok && len(vals) > 0 {
			filters[name] = vals[0]
		}
	}
	items, err := h.store.List(r.Context(), t, filters)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

// Get godoc: GET /api/ref/{table}/{id}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	t, ok := h.lookup(r)
	if !ok {
		http.Error(w, "unknown table", http.StatusNotFound)
		return
	}
	item, err := h.store.Get(r.Context(), t, r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Create godoc: POST /api/ref/{table}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	t, ok := h.lookup(r)
	if !ok {
		http.Error(w, "unknown table", http.StatusNotFound)
		return
	}
	body, err := decodeBody(r, t)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.store.Create(r.Context(), t, body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// Update godoc: PUT /api/ref/{table}/{id} (partial)
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	t, ok := h.lookup(r)
	if !ok {
		http.Error(w, "unknown table", http.StatusNotFound)
		return
	}
	body, err := decodeBody(r, t)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item, err := h.store.Update(r.Context(), t, r.PathValue("id"), body)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Delete godoc: DELETE /api/ref/{table}/{id}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	t, ok := h.lookup(r)
	if !ok {
		http.Error(w, "unknown table", http.StatusNotFound)
		return
	}
	if err := h.store.Delete(r.Context(), t, r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
