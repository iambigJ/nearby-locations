package city

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	handler *cityHandler
}

func NewCityContainer(pool *pgxpool.Pool, redis *redis.Client, log *slog.Logger) *Container {
	repo := NewCityRepository(pool, log)
	svc := NewCityService(repo, log)
	handler := NewCityHandler(svc, log)
	return &Container{handler: handler}
}

func (c *Container) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("", c.handler.List)
	r.GET("/closest", c.handler.GetClosestCity)
	r.GET("/:id", c.handler.GetByID)
	r.POST("", c.handler.Create)
	r.PUT("/:id", c.handler.Update)
	r.DELETE("/:id", c.handler.Delete)
}
