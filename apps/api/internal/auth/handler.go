package auth

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// Handler mengatur endpoint autentikasi.
type Handler struct {
	logger   *slog.Logger
	db       *database.Pool
	session  *SessionManager
	tokenTTL time.Duration
}

// NewHandler membuat Handler autentikasi.
func NewHandler(logger *slog.Logger, db *database.Pool, session *SessionManager, tokenTTL time.Duration) *Handler {
	return &Handler{
		logger:   logger,
		db:       db,
		session:  session,
		tokenTTL: tokenTTL,
	}
}

// LoginResponse response dari login.
type LoginResponse struct {
	Token string `json:"token"`
}

// Login melakukan login via Basic Auth header.
// Method: GET /api/login
// Header: Authorization: Basic base64(username:password)
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse Basic Auth dari header
	auth := r.Header.Get("Authorization")
	if auth == "" {
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	if !strings.HasPrefix(auth, "Basic ") {
		http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
		return
	}

	// Decode base64
	decoded, err := base64.StdEncoding.DecodeString(auth[len("Basic "):])
	if err != nil {
		http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
		return
	}

	// Parse username:password
	cred := strings.SplitN(string(decoded), ":", 2)
	if len(cred) != 2 {
		http.Error(w, "Invalid credentials format", http.StatusUnauthorized)
		return
	}
	username := cred[0]
	password := cred[1]

	// Query dari DB: ambil id_user dan passwd
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var idUser int
	var storedHash string
	err = h.db.Pgx.QueryRow(ctx, "SELECT id_user, passwd FROM authorize.tbl_user WHERE LOWER(username) = LOWER($1)", username).Scan(&idUser, &storedHash)
	if err != nil {
		h.logger.WarnContext(r.Context(), "user not found", "username", username)
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Verify md5 hash
	var hash [16]byte
	hash = md5.Sum([]byte(password))
	hashInput := hex.EncodeToString(hash[:])
	if !strings.EqualFold(hashInput, storedHash) {
		h.logger.WarnContext(r.Context(), "password mismatch", "username", username)
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Generate random token
	token := generateToken()

	// Simpan ke Redis menggunakan id_user
	if err := h.session.Create(ctx, token, idUser, h.tokenTTL); err != nil {
		h.logger.ErrorContext(r.Context(), "failed to create session", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Kembalikan token
	resp := LoginResponse{Token: token}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Logout melakukan logout dengan menghapus session di Redis.
// Method: DELETE /api/logout
// Header: Authorization: Bearer <token>
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Ambil token dari header Authorization: Bearer
	auth := r.Header.Get("Authorization")
	if auth == "" || len(auth) < len("Bearer ")+1 {
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	token := auth[len("Bearer "):]

	// Hapus dari Redis
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.session.Delete(ctx, token); err != nil {
		h.logger.ErrorContext(r.Context(), "failed to delete session", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// generateToken membuat token random 32 karakter.
func generateToken() string {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		// fallback ke timestamp jika gagal generate random
		return time.Now().Format("20060102150405.999999999")
	}
	return hex.EncodeToString(b)
}
