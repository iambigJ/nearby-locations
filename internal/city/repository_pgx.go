package city

import (
	"context"
	"log/slog"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultPointWKT = "POINT(0 0)"

type cityRepository struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

func NewCityRepository(pool *pgxpool.Pool, log *slog.Logger) CityRepository {
	return &cityRepository{
		pool: pool,
		log: log.With(
			slog.String("layer", "repository"),
			slog.String("component", "city_repository"),
		),
	}
}

func (r *cityRepository) List(ctx context.Context, filter ListFilter) ([]City, error) {
	r.log.Debug("listing cities", slog.Any("filter", filter))
	var rows pgx.Rows
	var err error
	if filter.StateID != nil && *filter.StateID != "" {
		rows, err = r.pool.Query(ctx,
			`SELECT "id", "name", "localName", "stateId", "createdAt", "updatedAt", ST_AsText("point") 
			  FROM "City" WHERE "stateId" = $1
			  Limit  $2 offset  $3 ORDER BY "name"
			`,
			*filter.StateID,
		)
	} else {
		rows, err = r.pool.Query(ctx,
			`SELECT "id", "name", "localName", "stateId", "createdAt", "updatedAt", ST_AsText("point") FROM "City" ORDER BY "name"
			Limit  $1 offset  $2`,
			filter.limit, filter.offset)
	}
	
	if err != nil {
		r.log.Error("list query failed", slog.String("error", err.Error()))
		return nil, err
	}
	defer rows.Close()

	var list []City
	for rows.Next() {
		var c City
		err := rows.Scan(&c.ID, &c.Name, &c.LocalName, &c.StateID, &c.CreatedAt, &c.UpdatedAt, &c.PointWKT)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *cityRepository) FindClosest(
	ctx context.Context,
	lat float64,
	long float64,
) (*CityWithDistance, error) {
	r.log.Debug("finding closest city", slog.Float64("lat", lat), slog.Float64("long", long))

	query := `
        SELECT
            c.id,
            c.name,
            c."localName",
            c."stateId",
            ST_DistanceSphere(
                c.point::geometry,
                ST_SetSRID(ST_MakePoint($1, $2), 4326)
            ) AS distance
        FROM "City" c
        ORDER BY distance
        LIMIT 1
    `

	row := r.pool.QueryRow(ctx, query, long, lat)

	var city CityWithDistance

	err := row.Scan(
		&city.ID,
		&city.Name,
		&city.LocalName,
		&city.StateID,
		&city.Distance,
	)

	if err != nil {
		r.log.Error("find closest failed", slog.Float64("lat", lat), slog.Float64("long", long), slog.String("error", err.Error()))
		return nil, err
	}

	return &city, nil
}

func (r *cityRepository) FindClosestCities(
	ctx context.Context,
	lat float64,
	long float64,
	limit int,
	radiusKm float64,
) ([]ClosestCity, error) {
	r.log.Debug("finding closest cities", slog.Float64("lat", lat), slog.Float64("long", long), slog.Int("limit", limit), slog.Float64("radius_km", radiusKm))
	query := `
		SELECT
			c.id,
			c.name,
			c."localName",
			s.id,
			s.name,
			ST_Distance(
				c.point,
				ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography
			) AS distance_meters,
			ST_DWithin(
				c.point,
				ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
				$3
			) AS is_inside
		FROM "City" c
		JOIN "State" s ON s.id = c."stateId"
		ORDER BY distance_meters
		LIMIT $4
	`

	rows, err := r.pool.Query(ctx, query, long, lat, radiusKm*1000, limit)
	if err != nil {
		r.log.Error("find closest cities query failed", slog.String("error", err.Error()))
		return nil, err
	}
	defer rows.Close()

	items := make([]ClosestCity, 0, limit)
	for rows.Next() {
		var item ClosestCity
		var distanceMeters float64
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.LocalName,
			&item.State.ID,
			&item.State.Name,
			&distanceMeters,
			&item.IsInside,
		); err != nil {
			r.log.Error("scan failed", slog.String("error", err.Error()))
			return nil, err
		}
		item.DistanceKm = math.Round((distanceMeters/1000)*100) / 100
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *cityRepository) GetByID(ctx context.Context, id string) (*City, error) {
	r.log.Debug("get by id", slog.String("id", id))
	var c City
	err := r.pool.QueryRow(ctx,
		`SELECT "id", "name", "localName", "stateId", "createdAt", "updatedAt", ST_AsText("point") FROM "City" WHERE "id" = $1`,
		id,
	).Scan(&c.ID, &c.Name, &c.LocalName, &c.StateID, &c.CreatedAt, &c.UpdatedAt, &c.PointWKT)
	if err != nil {
		r.log.Error("get by id failed", slog.String("id", id), slog.String("error", err.Error()))
		return nil, err
	}
	return &c, nil
}

func (r *cityRepository) Create(ctx context.Context, c City) error {
	pointWKT := c.PointWKT
	if pointWKT == "" {
		pointWKT = defaultPointWKT
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO "City" ("id", "name", "localName", "stateId", "createdAt", "updatedAt", "point") VALUES ($1, $2, $3, $4, $5, $6, ST_GeogFromText($7))`,
		c.ID, c.Name, c.LocalName, c.StateID, c.CreatedAt, c.UpdatedAt, pointWKT,
	)
	r.log.Debug("created city", slog.String("id", c.ID))
	return err
}

func (r *cityRepository) Update(ctx context.Context, c City) error {
	pointWKT := c.PointWKT
	if pointWKT == "" {
		pointWKT = defaultPointWKT
	}
	result, err := r.pool.Exec(ctx,
		`UPDATE "City" SET "name" = $2, "localName" = $3, "stateId" = $4, "updatedAt" = $5, "point" = ST_GeogFromText($6) WHERE "id" = $1`,
		c.ID, c.Name, c.LocalName, c.StateID, c.UpdatedAt, pointWKT,
	)
	if err != nil {
		r.log.Error("update failed", slog.String("id", c.ID), slog.String("error", err.Error()))
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *cityRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM "City" WHERE "id" = $1`, id)
	if err != nil {
		r.log.Error("delete failed", slog.String("id", id), slog.String("error", err.Error()))
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
