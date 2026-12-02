package platform

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Store struct {
	DB    *pgxpool.Pool
	Redis *redis.Client
}

func (s *Store) Close() {
	if s == nil {
		return
	}
	if s.Redis != nil {
		s.Redis.Close()
	}
	if s.DB != nil {
		s.DB.Close()
	}
}

func NewStore(ctx context.Context, cfg Config) (*Store, error) {
	dbCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	dbCfg.MaxConns = 20
	dbCfg.MinConns = 2
	dbCfg.MaxConnLifetime = 30 * time.Minute
	dbCfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, dbCfg)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	fmt.Println("database connection established")

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	redisPingCtx, redisCancel := context.WithTimeout(ctx, 3*time.Second)
	defer redisCancel()

	// Ping Redis to ensure the connection is established
	// close the database pool and Redis client if ping fails
	if err := rdb.Ping(redisPingCtx).Err(); err != nil {
		pool.Close()
		rdb.Close()
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	fmt.Println("redis connection established")

	return &Store{
		DB:    pool,
		Redis: rdb,
	}, nil
}
