package auth

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// SessionManager mengelola session token di Redis.
type SessionManager struct {
	rdb *redis.Client
}

// NewSessionManager membuat SessionManager baru.
func NewSessionManager(rdb *redis.Client) *SessionManager {
	return &SessionManager{rdb: rdb}
}

// Create menyimpan user ID di Redis dengan token sebagai key dan TTL.
func (s *SessionManager) Create(ctx context.Context, token string, userID int, ttl time.Duration) error {
	return s.rdb.Set(ctx, token, userID, ttl).Err()
}

// Get mengambil user ID dari Redis berdasarkan token.
func (s *SessionManager) Get(ctx context.Context, token string) (int, error) {
	val, err := s.rdb.Get(ctx, token).Result()
	if err != nil {
		return 0, err
	}
	userID, err := strconv.Atoi(val)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

// Delete menghapus session dari Redis saat logout.
func (s *SessionManager) Delete(ctx context.Context, token string) error {
	return s.rdb.Del(ctx, token).Err()
}
