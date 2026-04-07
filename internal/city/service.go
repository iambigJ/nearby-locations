package city

import (
	"context"
	"log/slog"
	"time"

	"nearby-locations/pkg/env"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var radiusKm = env.GetFloat64("CITY_INSIDE_RADIUS_KM", 30)

type cityService struct {
	repo CityRepository
	log  *slog.Logger
}

func NewCityService(repo CityRepository, log *slog.Logger) CityService {
	return &cityService{
		repo: repo,
		log: log.With(
			slog.String("layer", "service"),
			slog.String("component", "city_service"),
		),
	}
}

func (s *cityService) List(ctx context.Context, filter ListFilter) ([]City, error) {
	s.log.Debug("listing cities", slog.Any("filter", filter))
	res, _ := s.repo.List(ctx, filter)
	s.log.Debug("res is", res)
	return res, nil
}

func (s *cityService) GetByID(ctx context.Context, id string) (*City, error) {
	s.log.Debug("get by id", slog.String("id", id))
	return s.repo.GetByID(ctx, id)
}

func (s *cityService) Create(ctx context.Context, input CreateCityInput) (*City, error) {
	now := pgtype.Timestamp{Time: time.Now(), Valid: true}
	pointWKT := defaultPointWKT
	if input.PointWKT != nil && *input.PointWKT != "" {
		pointWKT = *input.PointWKT
	}
	c := City{
		ID:        uuid.New().String(),
		Name:      input.Name,
		LocalName: input.LocalName,
		StateID:   input.StateID,
		CreatedAt: now,
		UpdatedAt: now,
		PointWKT:  pointWKT,
	}
	s.log.Info("creating city",
		slog.String("id", c.ID),
		slog.String("name", c.Name),
		slog.String("state_id", c.StateID))
	if err := s.repo.Create(ctx, c); err != nil {
		s.log.Error("create failed", slog.String("id", c.ID), slog.String("error", err.Error()))
		return nil, err
	}
	return &c, nil
}

func (s *cityService) Update(ctx context.Context, id string, input UpdateCityInput) (*City, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Name != nil {
		existing.Name = *input.Name
	}
	if input.LocalName != nil {
		existing.LocalName = input.LocalName
	}
	if input.StateID != nil {
		existing.StateID = *input.StateID
	}
	if input.PointWKT != nil {
		existing.PointWKT = *input.PointWKT
	}
	existing.UpdatedAt = pgtype.Timestamp{Time: time.Now(), Valid: true}
	s.log.Info("city.service: updating city", slog.String("id", id))
	s.log.Info("updating city", slog.String("id", id))
	if err := s.repo.Update(ctx, *existing); err != nil {
		s.log.Error("update failed", slog.String("id", id), slog.String("error", err.Error()))
		return nil, err
	}
	return existing, nil
}

func (s *cityService) Delete(ctx context.Context, id string) error {
	s.log.Info("deleting city", slog.String("id", id))
	if err := s.repo.Delete(ctx, id); err != nil {
		s.log.Error("delete failed", slog.String("id", id), slog.String("error", err.Error()))
		return err
	}
	return nil
}

func (s *cityService) GetClosestCity(
	ctx context.Context,
	lat float64,
	long float64,
) (*CityWithDistance, error) {
	s.log.Debug("get closest city", slog.Float64("lat", lat), slog.Float64("long", long))
	return s.repo.FindClosest(ctx, lat, long)
}

func (s *cityService) GetClosestCities(
	ctx context.Context,
	lat float64,
	long float64,
) (*ClosestCitiesResponse, error) {
	s.log.Debug("get closest cities",
		slog.Float64("lat", lat),
		slog.Float64("long", long),
		slog.Float64("radius_km", radiusKm),
	)
	items, err := s.repo.FindClosestCities(ctx, lat, long, 2, radiusKm)
	if err != nil {
		s.log.Error("get closest cities failed",
			slog.Float64("lat", lat),
			slog.Float64("long", long),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return &ClosestCitiesResponse{
		RadiusKm: radiusKm,
		Items:    items,
	}, nil
}
