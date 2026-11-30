package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"gitlab.com/internship-nusa-tekno-global/human-resource-information-system-2.0/hris/apps/api/internal/config"
)

// Pool menyimpan koneksi PostgreSQL dan Redis yang digunakan seluruh aplikasi.
type Pool struct {
	Pgx   *pgxpool.Pool
	Redis *redis.Client
}

// Init menginisialisasi koneksi ke PostgreSQL dan Redis.
// Harap dipanggil di main() sebelum server dimulai.
func Init(ctx context.Context, logger *slog.Logger, cfg *config.Config) (Pool, error) {
	connString := "host=" + cfg.DBHost +
		" port=" + cfg.DBPort +
		" user=" + cfg.DBUser +
		" password=" + cfg.DBPassword +
		" dbname=" + cfg.DBName +
		" sslmode=disable"

	pgxPool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return Pool{}, fmt.Errorf("connect postgres: %w", err)
	}

	// Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.RedisAddr,
		Password:     cfg.RedisPassword,
		DB:           cfg.RedisDB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	// Test koneksi Redis
	if err := rdb.Ping(ctx).Err(); err != nil {
		pgxPool.Close()
		return Pool{}, fmt.Errorf("connect redis: %w", err)
	}

	return Pool{
		Pgx:   pgxPool,
		Redis: rdb,
	}, nil
}

// Close menutup koneksi ke PostgreSQL dan Redis.
func (p Pool) Close() {
	if p.Pgx != nil {
		p.Pgx.Close()
	}
	if p.Redis != nil {
		p.Redis.Close()
	}
}