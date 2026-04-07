package state

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("state not found")

type StateRepository interface {
	List(ctx context.Context) ([]State, error)
	GetByID(ctx context.Context, id string) (*State, error)
	Create(ctx context.Context, s State) error
	Update(ctx context.Context, s State) error
	Delete(ctx context.Context, id string) error
}
