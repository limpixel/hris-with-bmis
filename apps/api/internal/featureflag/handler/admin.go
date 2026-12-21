package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/featureflag/repository"
)

// AdminListFunc lists every stored flag.
type AdminListFunc func(ctx context.Context) ([]repository.Flag, error)

// AdminUpsertFunc creates or updates one flag.
type AdminUpsertFunc func(ctx context.Context, key, description string, enabled bool) (repository.Flag, error)

// AdminHandler serves the admin feature flag screen.
type AdminHandler struct {
	list   AdminListFunc
	upsert AdminUpsertFunc
}

// NewAdminHandler returns an AdminHandler.
func NewAdminHandler(list AdminListFunc, upsert AdminUpsertFunc) *AdminHandler {
	return &AdminHandler{list: list, upsert: upsert}
}

var flagKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

func writeAdminJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAdminErr(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && (pgErr.Code == "23514" || pgErr.Code == "23502"):
		http.Error(w, pgErr.Message, http.StatusBadRequest)
	default:
		http.Error(w, "failed to process feature flag", http.StatusInternalServerError)
	}
}

type flagInput struct {
	Key         string `json:"key"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

// List serves GET /api/admin/feature-flags.
func (h *AdminHandler) List(w http.ResponseWriter, r *http.Request) {
	flags, err := h.list(r.Context())
	if err != nil {
		writeAdminErr(w, err)
		return
	}
	if flags == nil {
		flags = []repository.Flag{}
	}
	writeAdminJSON(w, http.StatusOK, map[string]any{"data": flags})
}

// Upsert serves POST /api/admin/feature-flags and PUT /api/admin/feature-flags/{key}.
func (h *AdminHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	var in flagInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	key := r.PathValue("key")
	if key == "" {
		key = strings.TrimSpace(in.Key)
	}
	if !flagKeyPattern.MatchString(key) {
		http.Error(w, "invalid feature flag key", http.StatusBadRequest)
		return
	}
	flag, err := h.upsert(r.Context(), key, strings.TrimSpace(in.Description), in.Enabled)
	if err != nil {
		writeAdminErr(w, err)
		return
	}
	status := http.StatusOK
	if r.Method == http.MethodPost {
		status = http.StatusCreated
	}
	writeAdminJSON(w, status, flag)
}
