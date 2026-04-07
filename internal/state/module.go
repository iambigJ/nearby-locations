package state

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	handler *stateHandler
}

func NewStateContainer(pool *pgxpool.Pool, redis *redis.Client, log *slog.Logger) *Container {
	repo := NewStateRepository(pool, log)
	svc := NewStateService(repo, log)
	handler := NewStateHandler(svc, log)
	return &Container{handler: handler}
}

func (c *Container) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("", c.handler.List)
	r.GET("/:id", c.handler.GetByID)
	r.POST("", c.handler.Create)
	r.PUT("/:id", c.handler.Update)
	r.DELETE("/:id", c.handler.Delete)
}
