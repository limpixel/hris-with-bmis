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

type userIDKey struct{}

// UserIDFromContext mengambil id_user yang sudah divalidasi RequireAuth.
func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey{}).(int)
	return id, ok
}

// RequireAuth memvalidasi token Redis dan menaruh id_user di context.
func RequireAuth(logger *slog.Logger, rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || len(authHeader) < len("Bearer ")+1 {
				logger.WarnContext(r.Context(), "missing authorization header")
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			token := authHeader[len("Bearer "):]

			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()

			val, err := rdb.Get(ctx, token).Result()
			if err != nil {
				logger.WarnContext(r.Context(), "invalid or expired token")
				http.Error(w, "Unauthorized - invalid or expired token", http.StatusUnauthorized)
				return
			}

			userID, err := strconv.Atoi(val)
			if err != nil {
				logger.WarnContext(r.Context(), "invalid user_id in token", "err", err)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, userID)))
		})
	}
}

// RequireRole memvalidasi token lalu memastikan user punya salah satu role.
func RequireRole(logger *slog.Logger, rdb *redis.Client, db *database.Pool, roles ...string) func(http.Handler) http.Handler {
	withAuth := RequireAuth(logger, rdb)
	return func(next http.Handler) http.Handler {
		return withAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, _ := UserIDFromContext(r.Context())

			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()

			var allowed bool
			err := db.Pgx.QueryRow(ctx, `SELECT EXISTS (
				SELECT 1
				FROM authorize.roles r
				JOIN authorize.model_has_roles mhr ON r.id = mhr.role_id
				WHERE mhr.model_id = $1
				  AND mhr.model_type = 'tbl_user'
				  AND r.name = ANY($2::text[])
			)`, userID, roles).Scan(&allowed)
			if err != nil {
				logger.ErrorContext(r.Context(), "check role", "err", err)
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			if !allowed {
				logger.WarnContext(r.Context(), "user is not allowed", "user_id", userID, "roles", roles)
				http.Error(w, "Forbidden - insufficient role", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		}))
	}
}

// RequireAdmin middleware cek apakah user yang login adalah role admin.
func RequireAdmin(logger *slog.Logger, rdb *redis.Client, db *database.Pool, tokenTTL time.Duration) func(http.Handler) http.Handler {
	return RequireRole(logger, rdb, db, "admin")
}
