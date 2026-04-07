package cache

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-redis/redis/v8"
)

type Config struct {
	URL      string
	Host     string
	Port     int
	Password string
	DB       int
	PoolSize int
}

func DefaultConfig() Config {
	return Config{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
		PoolSize: 10,
	}
}

func NewRedisClient(ctx context.Context, cfg Config, log *slog.Logger) (*redis.Client, error) {
	defaults := DefaultConfig()
	if cfg.Host == "" {
		cfg.Host = defaults.Host
	}
	if cfg.Port == 0 {
		cfg.Port = defaults.Port
	}
	if cfg.PoolSize == 0 {
		cfg.PoolSize = defaults.PoolSize
	}

	var options *redis.Options
	var err error

	log.Debug("connecting to redis", slog.String("host", cfg.Host), slog.Int("port", cfg.Port))

	if cfg.URL != "" {
		options, err = redis.ParseURL(cfg.URL)
		if err != nil {
			return nil, fmt.Errorf("parse redis url: %w", err)
		}
		if cfg.PoolSize > 0 {
			options.PoolSize = cfg.PoolSize
		}
	} else {
		options = &redis.Options{
			Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Password: cfg.Password,
			DB:       cfg.DB,
			PoolSize: cfg.PoolSize,
		}
	}

	client := redis.NewClient(options)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		log.Error("redis ping failed", slog.String("error", err.Error()))
		_ = client.Close()
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	log.Info("redis connection established", slog.String("addr", options.Addr))
	return client, nil
}
