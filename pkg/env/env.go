package env

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strconv"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

var loadOnce sync.Once
var loadErr error

func Load() error {
	if os.Getenv("GO_ENV") == "production" {
		return errors.New("sss")
	}
	loadOnce.Do(func() {
		rootDir, _ := os.Getwd()
		envPath := path.Join(rootDir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			if err := godotenv.Load(envPath); err != nil {
				loadErr = fmt.Errorf("load %s: %w", envPath, err)
			}
			return
		}
	})

	return loadErr
}

func GetString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func GetInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func GetFloat64(key string, fallback float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}

	return parsed
}

func GetDurationSeconds(key string, fallback time.Duration) time.Duration {
	return time.Duration(GetInt(key, int(fallback/time.Second))) * time.Second
}

func PostgresURL() string {
	return GetString("DATABASE_URL", "postgres://localhost:5432/nearby?sslmode=disable")
}

var ErrMissingEnv = errors.New("missing environment variable")

func Require(keys ...string) error {
	for _, key := range keys {
		if os.Getenv(key) == "" {
			return fmt.Errorf("%w: %s", ErrMissingEnv, key)
		}
	}
	return nil
}
