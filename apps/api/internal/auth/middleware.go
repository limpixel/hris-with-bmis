package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/database"
)

// RequireAdmin middleware cek apakah user yang login adalah role admin.
// Digunakan setelah login sukses, cek di Redis + DB.
func RequireAdmin(logger *slog.Logger, rdb *redis.Client, db *database.Pool, tokenTTL time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Ambil token dari header Authorization: Bearer
			auth := r.Header.Get("Authorization")
			if auth == "" || len(auth) < len("Bearer ")+1 {
				logger.WarnContext(r.Context(), "missing authorization header")
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			token := auth[len("Bearer "):]

			// Cek di Redis dapat user_id
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()

			val, err := rdb.Get(ctx, token).Result()
			if err != nil {
				logger.WarnContext(r.Context(), "invalid or expired token", "token", token[:10]+"...")
				http.Error(w, "Unauthorized - invalid or expired token", http.StatusUnauthorized)
				return
			}

			// Parse user_id dari string di Redis
			userID, err := strconv.Atoi(val)
			if err != nil {
				logger.WarnContext(r.Context(), "invalid user_id in token", "err", err)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Cek di model_has_roles: user punya role admin?
			ctx2, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()

			var roleName string
			err = db.Pgx.QueryRow(ctx2, "SELECT r.name FROM authorize.roles r "+
				"JOIN authorize.model_has_roles mhr ON r.id = mhr.role_id "+
				"WHERE mhr.model_id = $1 AND mhr.model_type = 'tbl_user'", userID).Scan(&roleName)
			if err != nil || roleName != "admin" {
				logger.WarnContext(r.Context(), "user is not admin", "role", roleName, "user_id", userID)
				http.Error(w, "Forbidden - admin only", http.StatusForbidden)
				return
			}

			// Lanjutkan ke handler selanjutnya
			next.ServeHTTP(w, r)
		})
	}
}