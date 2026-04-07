package state

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type stateRepository struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

func NewStateRepository(pool *pgxpool.Pool, log *slog.Logger) StateRepository {
	return &stateRepository{
		pool: pool,
		log: log.With(
			slog.String("layer", "repository"),
			slog.String("component", "state_repository"),
		),
	}
}

func (r *stateRepository) List(ctx context.Context) ([]State, error) {
	r.log.Debug("listing states")
	rows, err := r.pool.Query(ctx, `SELECT "id", "name", "createdAt", COALESCE("updatedAt", "createdAt") FROM "State" ORDER BY "name"`)
	if err != nil {
		r.log.Error("list query failed", slog.String("error", err.Error()))
		return nil, err
	}
	defer rows.Close()

	var list []State
	for rows.Next() {
		var s State
		err := rows.Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			r.log.Error("scan failed", slog.String("error", err.Error()))
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *stateRepository) GetByID(ctx context.Context, id string) (*State, error) {
	r.log.Debug("get by id", slog.String("id", id))
	var s State
	err := r.pool.QueryRow(ctx,
		`SELECT "id", "name", "createdAt", COALESCE("updatedAt", "createdAt") FROM "State" WHERE "id" = $1`,
		id,
	).Scan(&s.ID, &s.Name, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		r.log.Error("get by id failed", slog.String("id", id), slog.String("error", err.Error()))
		return nil, err
	}
	return &s, nil
}

func (r *stateRepository) Create(ctx context.Context, s State) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO "State" ("id", "name", "createdAt", "updatedAt") VALUES ($1, $2, $3, $4)`,
		s.ID, s.Name, s.CreatedAt, s.UpdatedAt,
	)
	r.log.Debug("created state", slog.String("id", s.ID))
	return err
}

func (r *stateRepository) Update(ctx context.Context, s State) error {
	result, err := r.pool.Exec(ctx,
		`UPDATE "State" SET "name" = $2, "updatedAt" = $3 WHERE "id" = $1`,
		s.ID, s.Name, s.UpdatedAt,
	)
	if err != nil {
		r.log.Error("update failed", slog.String("id", s.ID), slog.String("error", err.Error()))
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *stateRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM "State" WHERE "id" = $1`, id)
	if err != nil {
		r.log.Error("delete failed", slog.String("id", id), slog.String("error", err.Error()))
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
