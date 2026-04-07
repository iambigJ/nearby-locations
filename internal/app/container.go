package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"nearby-locations/pkg/cache"
	"nearby-locations/pkg/db"
	"nearby-locations/pkg/env"

	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	PG    *pgxpool.Pool
	Redis *redis.Client
	Log   *slog.Logger
}

func NewContainer(ctx context.Context, log *slog.Logger) (*Container, error) {
	if err := env.Load(); err != nil {
		return nil, err
	}

	pool, err := db.NewPostgresPoolWithRetry(ctx, env.PostgresURL(), db.PostgresRetryConfig{
		MaxAttempts:    env.GetInt("PG_MAX_ATTEMPTS", 5),
		BaseBackoff:    200 * time.Millisecond,
		MaxBackoff:     5 * time.Second,
		PingTimeout:    env.GetDurationSeconds("PG_PING_TIMEOUT_SECONDS", 2*time.Second),
		ConnectTimeout: env.GetDurationSeconds("PG_CONNECT_TIMEOUT_SECONDS", 5*time.Second),
		MaxConns:       int32(env.GetInt("PG_MAX_CONNS", 10)),
		MinConns:       int32(env.GetInt("PG_MIN_CONNS", 1)),
	}, log)
	if err != nil {
		log.Error("failed to connect postgres", slog.String("error", err.Error()))
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	redisClient, err := cache.NewRedisClient(ctx, cache.Config{
		URL:      os.Getenv("REDIS_URL"),
		Host:     env.GetString("REDIS_HOST", "localhost"),
		Port:     env.GetInt("REDIS_PORT", 6379),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       env.GetInt("REDIS_DB", 0),
		PoolSize: env.GetInt("REDIS_POOL_SIZE", 10),
	}, log)
	if err != nil {
		// pool.Close()
		log.Error("failed to connect redis", slog.String("error", err.Error()))
		return nil, fmt.Errorf("connect redis: %w", err)
	}

	log.Info("app container created", slog.String("env", os.Getenv("APP_ENV")))

	return &Container{
		PG:    pool,
		Redis: redisClient,
		Log:   log,
	}, nil
}

func (c *Container) Close() error {
	if c.Redis != nil {
		if err := c.Redis.Close(); err != nil {
			return err
		}
	}
	if c.PG != nil {
		c.PG.Close()
	}
	return nil
}
