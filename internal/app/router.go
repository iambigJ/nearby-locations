package app

import (
	"fmt"
	"nearby-locations/internal/city"
	"nearby-locations/internal/middleware"
	"nearby-locations/internal/state"
	"net/http"

	"github.com/gin-gonic/gin"
)

func customRecovery(c *gin.Context, err any) {
	c.JSON(501, "internal server error")
}

func NewRouter(c *Container) *gin.Engine {
	stateContainer := state.NewStateContainer(c.PG, c.Redis, c.Log)
	cityContainer := city.NewCityContainer(c.PG, c.Redis, c.Log)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.Use(gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// 'recovered' contains the value passed to panic()

		// 1. Log the error (you can send this to your logging service)
		errMsg := fmt.Sprintf("System panic caught: %v", recovered)
		fmt.Println("[Custom Logger] " + errMsg)

		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "An unexpected internal server error occurred.",
		})

		c.Abort()
	}))

	router.Use(middleware.Logger(c.Log))
	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"status": 404,
			"error": "endpoint not found",
		})
	})

	api := router.Group("/api")
	stateContainer.RegisterRoutes(api.Group("/states"))
	cityContainer.RegisterRoutes(api.Group("/cities"))

	return router
}
