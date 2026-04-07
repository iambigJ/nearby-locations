package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"nearby-locations/pkg/db"
	"nearby-locations/pkg/env"
	"nearby-locations/pkg/logger"
	"os"
	"path/filepath"
	"time"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type City struct {
	LocalCityName string  `json:"localCityName"`
	CityName      string  `json:"cityName"`
	StateName     string  `json:"stateName"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
}

func main() {
	if err := migrator(); err != nil {
		fmt.Println("Migration failed:", err)
		os.Exit(1)
	}
}

func migrator() error {
	ctx := context.Background()

	if err := env.Load(); err != nil {
		return fmt.Errorf("load env: %w", err)
	}

	log := logger.New()

	pool, err := db.NewPostgresPoolWithRetry(
		ctx,
		env.PostgresURL(),
		db.PostgresRetryConfig{
			MaxAttempts:    env.GetInt("PG_MAX_ATTEMPTS", 5),
			BaseBackoff:    200 * time.Millisecond,
			MaxBackoff:     5 * time.Second,
			PingTimeout:    env.GetDurationSeconds("PG_PING_TIMEOUT_SECONDS", 2*time.Second),
			ConnectTimeout: env.GetDurationSeconds("PG_CONNECT_TIMEOUT_SECONDS", 5*time.Second),
			MaxConns:       int32(env.GetInt("PG_MAX_CONNS", 10)),
			MinConns:       int32(env.GetInt("PG_MIN_CONNS", 1)),
		},
		log,
	)
	if err != nil {
		log.Error("failed to connect postgres", slog.String("error", err.Error()))
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()

	// Use filepath for OS-agnostic path building
	dirName, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getwd: %w", err)
	}
	migrationFile := filepath.Join(dirName, "migrations", "iran.json")

	fmt.Println("Reading:", migrationFile)

	jsonFile, err := os.Open(migrationFile)
	if err != nil {
		return fmt.Errorf("could not open file: %w", err)
	}
	defer jsonFile.Close()

	decoder := json.NewDecoder(jsonFile)

	// Expect the file to start with '['
	t, err := decoder.Token()
	if err != nil || t != json.Delim('[') {
		return fmt.Errorf("invalid JSON array")
	}

	stateMap := make(map[string]string)

	// Prepare batching for bulk inserts
	batch := &pgx.Batch{}
	const batchSizeLimit = 1000
	queuedCount := 0

	for decoder.More() {
		var cit City
		if err := decoder.Decode(&cit); err != nil {
			return fmt.Errorf("decode city: %w", err)
		}

		//------------------------------------------
		// 1. Insert or get State
		//------------------------------------------
		stateID, stateExists := stateMap[cit.StateName]
		if !stateExists {
			err = pool.QueryRow(
				ctx,
				`INSERT INTO "State" (name)
				 VALUES ($1)
				 ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
				 RETURNING id`,
				cit.StateName,
			).Scan(&stateID)

			if err != nil {
				// Don't kill the whole migration for one state, but log it
				log.Error("insert state failed", slog.String("state", cit.StateName), slog.String("error", err.Error()))
				continue
			}
			stateMap[cit.StateName] = stateID
		}

		//------------------------------------------
		// 2. Queue City Insert into Batch
		//------------------------------------------
		batch.Queue(
			`INSERT INTO "City" (name, "localName", "stateId", point)
			 VALUES ($1, $2, $3, ST_SetSRID(ST_MakePoint($4, $5), 4326)::geography)`,
			cit.CityName,
			cit.LocalCityName,
			stateID,
			cit.Lon,
			cit.Lat,
		)
		queuedCount++

		// Execute batch when it hits the limit
		if queuedCount >= batchSizeLimit {
			if err := executeBatch(ctx, pool, batch); err != nil {
				return err
			}
			// Reset batch
			batch = &pgx.Batch{}
			queuedCount = 0
		}
	}

	// Execute any remaining queries in the final batch
	if queuedCount > 0 {
		if err := executeBatch(ctx, pool, batch); err != nil {
			return err
		}
	}

	// Expect closing ']'
	_, err = decoder.Token()
	if err != nil {
		return fmt.Errorf("invalid JSON ending")
	}

	fmt.Println("Migration complete.")
	return nil
}

// executeBatch is a helper to run and properly close a batch
func executeBatch(ctx context.Context, pool *pgxpool.Pool, batch *pgx.Batch) error {
	br := pool.SendBatch(ctx, batch)
	defer br.Close() // Essential: must close the batch results

	// Verify all operations in the batch succeeded
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("batch execution failed at index %d: %w", i, err)
		}
	}
	return nil
}
