package city

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("city not found")

type ListFilter struct {
	StateID *string
	limit   int
	offset  int
}

type CityRepository interface {
	List(ctx context.Context, filter ListFilter) ([]City, error)
	GetByID(ctx context.Context, id string) (*City, error)
	Create(ctx context.Context, c City) error
	Update(ctx context.Context, c City) error
	Delete(ctx context.Context, id string) error
	FindClosest(ctx context.Context, lat float64, long float64) (*CityWithDistance, error)
	FindClosestCities(ctx context.Context, lat float64, long float64, limit int, radiusKm float64) ([]ClosestCity, error)
}
type CityService interface {
	List(ctx context.Context, filter ListFilter) ([]City, error)
	GetByID(ctx context.Context, id string) (*City, error)
	Create(ctx context.Context, input CreateCityInput) (*City, error)
	Update(ctx context.Context, id string, input UpdateCityInput) (*City, error)
	Delete(ctx context.Context, id string) error
	GetClosestCity(ctx context.Context, lat float64, long float64) (*CityWithDistance, error)

	GetClosestCities(ctx context.Context, lat float64, long float64) (*ClosestCitiesResponse, error)
}
