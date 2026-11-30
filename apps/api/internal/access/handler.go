package access

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
	case errors.Is(err, errTargetMissing):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		http.Error(w, "duplicate: "+pgErr.ConstraintName, http.StatusConflict)
	case errors.As(err, &pgErr) && (pgErr.Code == "23502" || pgErr.Code == "23503" ||
		pgErr.Code == "23514" || pgErr.Code == "22P02"):
		http.Error(w, pgErr.Message, http.StatusBadRequest)
	default:
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func intParam(r *http.Request, name string) (int64, bool) {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return n, err == nil
}

func decodeJSON(r *http.Request, v any) bool {
	return json.NewDecoder(r.Body).Decode(v) == nil
}

// --- roles ---

func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListNamed(r.Context(), "roles")
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetRole(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetNamed(r.Context(), "roles", id)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var in NamedInput
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.Name == "" || in.GuardName == "" {
		http.Error(w, "name and guard_name are required", http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateNamed(r.Context(), "roles", in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var in NamedInput
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateNamed(r.Context(), "roles", id, in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteNamed(r.Context(), "roles", id); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- permissions ---

func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListNamed(r.Context(), "permissions")
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetPermission(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetNamed(r.Context(), "permissions", id)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreatePermission(w http.ResponseWriter, r *http.Request) {
	var in NamedInput
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.Name == "" || in.GuardName == "" {
		http.Error(w, "name and guard_name are required", http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateNamed(r.Context(), "permissions", in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var in NamedInput
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateNamed(r.Context(), "permissions", id, in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeletePermission(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteNamed(r.Context(), "permissions", id); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- menus ---

func (h *Handler) ListMenus(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListMenus(r.Context())
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) GetMenu(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	item, err := h.store.GetMenu(r.Context(), id)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateMenu(w http.ResponseWriter, r *http.Request) {
	var in MenuInput
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.Name == "" || in.URI == "" || in.Order == nil {
		http.Error(w, "name, order, and uri are required", http.StatusBadRequest)
		return
	}
	item, err := h.store.CreateMenu(r.Context(), in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) UpdateMenu(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var in MenuInput
	if !decodeJSON(r, &in) {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	item, err := h.store.UpdateMenu(r.Context(), id, in)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) DeleteMenu(w http.ResponseWriter, r *http.Request) {
	id, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.store.DeleteMenu(r.Context(), id); err != nil {
		respondErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- mapping ---

func (h *Handler) ListUserRoles(w http.ResponseWriter, r *http.Request) {
	userID, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	items, err := h.store.ListUserRoles(r.Context(), userID)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) AssignUserRole(w http.ResponseWriter, r *http.Request) {
	userID, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	var in struct {
		RoleID int64 `json:"role_id"`
	}
	if !decodeJSON(r, &in) || in.RoleID <= 0 {
		http.Error(w, "role_id is required", http.StatusBadRequest)
		return
	}
	if err := h.store.AssignUserRole(r.Context(), userID, in.RoleID); err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Role assigned to user successfully",
		"data":    map[string]any{"role_id": in.RoleID, "model_id": userID, "model_type": "tbl_user"},
	})
}

func (h *Handler) RemoveUserRole(w http.ResponseWriter, r *http.Request) {
	userID, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	roleID, ok := intParam(r, "roleId")
	if !ok {
		http.Error(w, "invalid role id", http.StatusBadRequest)
		return
	}
	if err := h.store.RemoveUserRole(r.Context(), userID, roleID); err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Role removed from user successfully"})
}

func (h *Handler) ListRolePermissions(w http.ResponseWriter, r *http.Request) {
	roleID, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid role id", http.StatusBadRequest)
		return
	}
	items, err := h.store.ListRolePermissions(r.Context(), roleID)
	if err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) AssignRolePermission(w http.ResponseWriter, r *http.Request) {
	roleID, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid role id", http.StatusBadRequest)
		return
	}
	var in struct {
		PermissionID int64 `json:"permission_id"`
	}
	if !decodeJSON(r, &in) || in.PermissionID <= 0 {
		http.Error(w, "permission_id is required", http.StatusBadRequest)
		return
	}
	if err := h.store.AssignRolePermission(r.Context(), roleID, in.PermissionID); err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Permission assigned to role successfully",
		"data":    map[string]any{"role_id": roleID, "permission_id": in.PermissionID},
	})
}

func (h *Handler) RemoveRolePermission(w http.ResponseWriter, r *http.Request) {
	roleID, ok := intParam(r, "id")
	if !ok {
		http.Error(w, "invalid role id", http.StatusBadRequest)
		return
	}
	permissionID, ok := intParam(r, "permissionId")
	if !ok {
		http.Error(w, "invalid permission id", http.StatusBadRequest)
		return
	}
	if err := h.store.RemoveRolePermission(r.Context(), roleID, permissionID); err != nil {
		respondErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": "Permission removed from role successfully"})
}
