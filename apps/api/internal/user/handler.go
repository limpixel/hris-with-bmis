package user

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

// Handler mengatur endpoint CRUD user.
type Handler struct {
	logger *slog.Logger
	store  *Store
}

// NewHandler membuat Handler user.
func NewHandler(logger *slog.Logger, store *Store) *Handler {
	return &Handler{logger: logger, store: store}
}

// List users list godoc
// Summary List all users
// Tags user
// Param username query false "filter by username"
// Param status query false "filter by status (1=active)"
// Success 200 {object} []responseUser
// Failure 401 "Unauthorized", 403 "Forbidden"
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := r.URL.Query().Get("username")
	status := 0
	if s := r.URL.Query().Get("status"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			status = n
		}
	}

	users, err := h.store.List(r.Context(), username, status)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to list users", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	resp := make([]responseUser, len(users))
	for i, u := range users {
		resp[i] = responseUser{IdUser: int(u.IdUser), Username: u.Username, Email: ptrStr(u.Email), Status: u.Status}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// Get user by ID godoc
// Summary Get user by ID
// Tags user
// Param id_user path true "user ID"
// Success 200 {object} responseUser
// Failure 401 "Unauthorized", 403 "Forbidden", 404 "Not Found"
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[len(parts)-1]
	idUser, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	u, err := h.store.GetByID(r.Context(), idUser)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to get user", "err", err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	resp := responseUser{IdUser: int(u.IdUser), Username: u.Username, Email: ptrStr(u.Email), Status: u.Status}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// Create user godoc
// Summary Create new user (register by admin)
// Tags user
// Param request body true "user data"
// Success 201 {object} responseUser
// Failure 400 "Bad Request", 401 "Unauthorized", 403 "Forbidden"
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var u tblUser
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Hash password MD5 sebelum simpan
	u.Passwd = hashMD5(u.Passwd)

	if err := h.store.Create(r.Context(), &u); err != nil {
		slog.ErrorContext(r.Context(), "failed to create user", "err", err)
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	resp := responseUser{IdUser: int(u.IdUser), Username: u.Username, Email: ptrStr(u.Email), Status: u.Status}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(resp)
}

// Update user godoc
// Summary Update user by ID
// Tags user
// Param id_user path true "user ID"
// Param request body true "user data"
// Success 200 {object} responseUser
// Failure 400 "Bad Request", 401 "Unauthorized", 403 "Forbidden", 404 "Not Found"
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	parts := strings.Split(path, "/")
	idStr := parts[len(parts)-1]
	idUser, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var u tblUser
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if u.Passwd != "" {
		u.Passwd = hashMD5(u.Passwd)
	}

	u.IdUser = int64(idUser)
	if err := h.store.Update(r.Context(), &u); err != nil {
		slog.ErrorContext(r.Context(), "failed to update user", "err", err)
		http.Error(w, "Failed to update user", http.StatusInternalServerError)
		return
	}

	// Fetch updated user to return full data
	updated, err := h.store.GetByID(r.Context(), idUser)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to get updated user", "err", err)
		http.Error(w, "Failed to fetch updated user", http.StatusInternalServerError)
		return
	}

	resp := responseUser{IdUser: int(updated.IdUser), Username: updated.Username, Email: ptrStr(updated.Email), Status: updated.Status}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// Delete user godoc
// Summary Delete user
// Tags user
// Param id_user path true "user ID"
// Success 204 "No Content"
// Failure 401 "Unauthorized", 403 "Forbidden", 404 "Not Found"
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

type responseUser struct {
	IdUser   int    `json:"id_user"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Status   int    `json:"status"`
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func hashMD5(pw string) string {
	var d [16]byte
	d = md5.Sum([]byte(pw))
	return hex.EncodeToString(d[:])
}
