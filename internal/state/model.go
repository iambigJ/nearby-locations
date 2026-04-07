package state

import "time"

type State struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

type CreateStateInput struct {
	Name string `json:"name" binding:"required"`
}

type UpdateStateInput struct {
	Name *string `json:"name,omitempty"`
}
