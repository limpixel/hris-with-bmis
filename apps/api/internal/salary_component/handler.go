package salary_component

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// Handler mengatur endpoint CRUD tabel ref.salary_*.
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
	case errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "not found", http.StatusNotFound)
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		http.Error(w, "duplicate: "+pgErr.ConstraintName, http.StatusConflict)
	case errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "23514" || pgErr.Code == "22P02" || pgErr.Code == "22007"):
		http.Error(w, pgErr.Message, http.StatusBadRequest)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

// --- Salary Components ---

// List godoc: GET /api/salary-components?is_active=true&category_id=<uuid>
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	var isActive *bool
	if v := r.URL.Query().Get("is_active"); v != "" {
		b := v == "true"
		isActive = &b
	}
	items, err := h.store.ListSalaryComponents(r.Context(), isActive, r.URL.Query().Get("category_id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

// Get godoc: GET /api/salary-components/{id}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetSalaryComponent(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Create godoc: POST /api/salary-components
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in SalaryComponentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.ComponentCode == "" || in.ComponentName == "" || in.ComponentType == "" || in.EffectiveFrom == nil {
		http.Error(w, "component_code, component_name, component_type, effective_from are required", http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateSalaryComponent(r.Context(), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// Update godoc: PUT /api/salary-components/{id} (partial, field kosong/null tidak diubah)
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var in SalaryComponentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateSalaryComponent(r.Context(), r.PathValue("id"), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Delete godoc: DELETE /api/salary-components/{id} (soft delete)
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteSalaryComponent(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Salary Component Categories ---

func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListSalaryComponentCategories(r.Context())
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetCategory(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetSalaryComponentCategory(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var in SalaryComponentCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.CategoryCode == "" || in.CategoryName == "" {
		http.Error(w, "category_code and category_name are required", http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateSalaryComponentCategory(r.Context(), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	var in SalaryComponentCategoryInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateSalaryComponentCategory(r.Context(), r.PathValue("id"), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteSalaryComponentCategory(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Salary Component Rules ---

// ListRules godoc: GET /api/salary-component-rules?salary_component_id=<uuid>
func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListSalaryComponentRules(r.Context(), r.URL.Query().Get("salary_component_id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetRule(w http.ResponseWriter, r *http.Request) {
	item, err := h.store.GetSalaryComponentRule(r.Context(), r.PathValue("id"))
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateRule(w http.ResponseWriter, r *http.Request) {
	var in SalaryComponentRuleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.SalaryComponentID == "" || in.RuleKey == "" || in.RuleValue == "" || in.EffectiveFrom == nil {
		http.Error(w, "salary_component_id, rule_key, rule_value, effective_from are required", http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateSalaryComponentRule(r.Context(), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	var in SalaryComponentRuleInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateSalaryComponentRule(r.Context(), r.PathValue("id"), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	if err := h.store.DeleteSalaryComponentRule(r.Context(), r.PathValue("id")); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
