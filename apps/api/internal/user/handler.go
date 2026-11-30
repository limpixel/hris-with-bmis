package user

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/httpapi"
)

// Handler mengatur endpoint CRUD user.
type Handler struct {
	logger   *slog.Logger
	store    *Store
	requiresAdmin httpapi.RequireAdminMiddleware
}

// NewHandler membuat Handler user.
func NewHandler(logger *slog.Logger, store *Store, requiresAdmin httpapi.RequireAdminMiddleware) *Handler {
	return &Handler{
		logger:   logger,
		store:    store,
		requiresAdmin: requiresAdmin,
	}
}

// Get users list godoc
// Summary List all users
// Security Users with role admin
// Tags user
// Param username query false "filter by username"
// Param status query false "filter by status (1=active)"
// Success 200 {object} responseUserList
// Failure 401 {object} errorResponse "Unauthorized", 403 "Forbidden"
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameters
	username := r.URL.Query().Get("username")
	status := 0
	if s := r.URL.Query().Get("status"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			status = n
		}
	}

	// Hanya admin yang bisa lihat list user
	if !h.requiresAdmin(r, w, r.Context()) {
		return
	}

	users, err := h.store.List(r.Context(), username, status)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to list users", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Response
	type responseUser struct {
		IdUser    int    `json:"id_user"`
		Username  string `json:"username"`
		Email     string `json:"email"`
		Status    int    `json:"status"`
	}
	resp := make([]responseUser, len(users))
	for i, u := range users {
		resp[i] = responseUser{IdUser: u.IdUser, Username: u.Username, Email: u.Email, Status: u.Status}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// Get user by ID godoc
// Summary Get user by ID
// Security Users with role admin
// Tags user
// Param id_user path true "user ID"
// Success 200 {object} responseUser
// Failure 401 {object} errorResponse "Unauthorized", 404 "Not Found"
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract id_user dari URL
	path := r.URL.Path
	// /api/users/123
	parts := strings.Split(path, "/")
	idStr := parts[len(parts)-1]
	idUser, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if !h.requiresAdmin(r, w, r.Context()) {
		return
	}

	u, err := h.store.GetByID(r.Context(), idUser)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to get user", "err", err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	type responseUser struct {
		IdUser    int    `json:"id_user"`
		Username  string `json:"username"`
		Email     string `json:"email"`
		Status    int    `json:"status"`
	}
	resp := responseUser{IdUser: u.IdUser, Username: u.Username, Email: u.Email, Status: u.Status}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// Create user godoc
// Summary Create new user (register by admin)
// Security Admin only
// Tags user
// Param request body true "user data"
// Success 201 {object} responseUser
// Failure 400 {object} errorResponse "Bad Request", 401 "Unauthorized", 403 "Forbidden"
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !h.requiresAdmin(r, w, r.Context()) {
		return
	}

	// Decode body user
	var u database.tbl_user
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Hash password MD5 sebelum simpan
	// (Asumsi password dari body belum di-hash, kita hash di sini)
	hash := hex.EncodeToString(md5.Sum([]byte(u.Passwd)))
	u.Passwd = hash

	if err := h.store.Create(r.Context(), &u); err != nil {
		slog.ErrorContext(r.Context(), "failed to create user", "err", err)
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	type responseUser struct {
		IdUser int    `json:"id_user"`
		Username string `json:"username"`
	}
	resp := responseUser{IdUser: u.IdUser, Username: u.Username}

	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// Delete user godoc
// Summary Delete user
// Security Admin only
// Tags user
// Param id_user path true "user ID"
// Success 204 "No Content"
// Failure 401 "Unauthorized", 404 "Not Found"
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !h.requiresAdmin(r, w, r.Context()) {
		return
	}

	// Extract id_user dari URL
	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[len(parts)-1]
	idUser, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.store.Delete(r.Context(), idUser); err != nil {
		slog.ErrorContext(r.Context(), "failed to delete user", "err", err)
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}