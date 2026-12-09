package user_group

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// Handler mengatur endpoint CRUD user group.
type Handler struct {
	store *Store
}

// NewHandler membuat Handler user group.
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
	case errors.Is(err, errTargetMissing), errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		http.Error(w, "duplicate: "+pgErr.ConstraintName, http.StatusConflict)
	case errors.As(err, &pgErr) && (pgErr.Code == "23502" || pgErr.Code == "23503" ||
		pgErr.Code == "23514" || pgErr.Code == "22P02"):
		http.Error(w, pgErr.Message, http.StatusBadRequest)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func idParam(r *http.Request) (int64, bool) {
	n, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n, err == nil
}

func decodeJSON(r *http.Request, v any) bool {
	return json.NewDecoder(r.Body).Decode(v) == nil
}

// List godoc: GET /api/user-groups
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.List(r.Context())
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

// Get godoc: GET /api/user-groups/{id}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetByID(r.Context(), id)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Create godoc: POST /api/user-groups
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in tblUserGroup
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.NamaGroup == "" {
		http.Error(w, "nama_group is required", http.StatusBadRequest)
		return
	}
	item, err := h.store.Create(r.Context(), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// Update godoc: PUT /api/user-groups/{id}
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var in tblUserGroup
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.NamaGroup == "" {
		http.Error(w, "nama_group is required", http.StatusBadRequest)
		return
	}
	item, err := h.store.Update(r.Context(), id, in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Delete godoc: DELETE /api/user-groups/{id}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.Delete(r.Context(), id); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
