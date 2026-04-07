package db

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRetryConfig struct {
	MaxAttempts     int           // Default: 3
	BaseBackoff     time.Duration // Default: 200ms
	MaxBackoff      time.Duration // Default: 5s
	PingTimeout     time.Duration // Default: 2s
	ConnectTimeout  time.Duration // Default: 5s
	MaxConns        int32
	MinConns        int32
	MaxConnIdleTime time.Duration
	MaxConnLifetime time.Duration
}

func NewPostgresPoolWithRetry(ctx context.Context, databaseURL string, cfg PostgresRetryConfig, log *slog.Logger) (*pgxpool.Pool, error) {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 3
	}
	if cfg.BaseBackoff <= 0 {
		cfg.BaseBackoff = 1000 * time.Millisecond
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = 5 * time.Second
	}
	if cfg.PingTimeout <= 0 {
		cfg.PingTimeout = 2 * time.Second
	}
	if cfg.ConnectTimeout <= 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}

	pgxCfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("fatal error parsing database URL: %w", err)
	}

	// Apply optional pool tuning
	if cfg.MaxConns > 0 {
		pgxCfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		pgxCfg.MinConns = cfg.MinConns
	}
	if cfg.MaxConnIdleTime > 0 {
		pgxCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	}
	if cfg.MaxConnLifetime > 0 {
		pgxCfg.MaxConnLifetime = cfg.MaxConnLifetime
	}

	var lastErr error

	// 3. Start retry loop
	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		log.Debug("attempting postgres connection", slog.Int("attempt", attempt), slog.Int("max_attempts", cfg.MaxAttempts))

		// Respect outer context (e.g., app shutdown during startup)
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		pool, err := tryCreateAndPingPool(ctx, pgxCfg, cfg)
		if err == nil {
			log.Info("postgres connection established", slog.Int("attempt", attempt))
			return pool, nil // Connection established successfully
		}

		lastErr = err

		// Break early if we reached the maximum attempts to avoid sleeping
		if attempt == cfg.MaxAttempts {
			break
		}
		log.Warn("postgres connection failed, retrying", slog.Int("attempt", attempt), slog.String("error", err.Error()))

		// Calculate sleep time using exponential backoff + jitter
		sleep := backoffWithJitter(cfg.BaseBackoff, cfg.MaxBackoff, attempt)
		select {
		case <-time.After(sleep):
			fmt.Printf("sleep is %s", sleep)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	return nil, fmt.Errorf("postgres connection failed after %d attempts: %w", cfg.MaxAttempts, lastErr)
}

// MustPostgresPool wraps NewPostgresPoolWithRetry and panics if the connection cannot be established.
func MustPostgresPool(ctx context.Context, databaseURL string, cfg PostgresRetryConfig, log *slog.Logger) *pgxpool.Pool {
	pool, err := NewPostgresPoolWithRetry(ctx, databaseURL, cfg, log)
	if err != nil {
		// Panics immediately if N retries fail, stopping app startup.
		panic(fmt.Errorf("DB_INIT_FAILURE: %w", err))
	}
	return pool
}

// tryCreateAndPingPool uses the pre-parsed config to attempt connection and ping
func tryCreateAndPingPool(ctx context.Context, pgxCfg *pgxpool.Config, cfg PostgresRetryConfig) (*pgxpool.Pool, error) {
	// Create pool (bounded by connect timeout)
	connectCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(connectCtx, pgxCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize pool: %w", err)
	}

	// Ping with its own short timeout to ensure the network/DB is actually accepting queries
	pingCtx, cancelPing := context.WithTimeout(ctx, cfg.PingTimeout)
	defer cancelPing()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping failed: %w\n", err)
	}

	return pool, nil
}

// backoffWithJitter calculates sleep time using formula: $base * 2^{attempt-1}$
func backoffWithJitter(base, max time.Duration, attempt int) time.Duration {
	exp := float64(base) * math.Pow(2, float64(attempt-1))

	if exp > float64(max) {
		exp = float64(max)
	}

	return time.Duration(exp)
}
