package city

import (
	"github.com/jackc/pgx/v5/pgtype"
)

type City struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	LocalName *string          `json:"localName,omitempty"`
	StateID   string           `json:"stateId"`
	CreatedAt pgtype.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt pgtype.Timestamp 
	PointWKT  string           `json:"pointWkt,omitempty"` // WKT representation for API (e.g. "POINT(0 0)")
}

type CreateCityInput struct {
	Name      string  `json:"name" binding:"required"`
	LocalName *string `json:"localName,omitempty"`
	StateID   string  `json:"stateId" binding:"required"`
	PointWKT  *string `json:"pointWkt,omitempty"` // optional; default POINT(0 0) if not provided
}

type UpdateCityInput struct {
	Name      *string `json:"name,omitempty"`
	LocalName *string `json:"localName,omitempty"`
	StateID   *string `json:"stateId,omitempty"`
	PointWKT  *string `json:"pointWkt,omitempty"`
}

type CityWithDistance struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	StateID   string  `json:"stateId"`
	LocalName *string `json:"localName,omitempty"`
	Distance  float64 `json:"distance"`
}

type ClosestState struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ClosestCity struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	LocalName  *string      `json:"localName,omitempty"`
	State      ClosestState `json:"state"`
	DistanceKm float64      `json:"distanceKm"`
	IsInside   bool         `json:"isInside"`
}

type ClosestCitiesResponse struct {
	RadiusKm float64       `json:"radiusKm"`
	Items    []ClosestCity `json:"items"`
}
