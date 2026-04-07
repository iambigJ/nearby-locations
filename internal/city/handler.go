package city

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type cityHandler struct {
	svc CityService
	log *slog.Logger
}

func NewCityHandler(svc CityService, log *slog.Logger) *cityHandler {
	return &cityHandler{
		svc: svc,
		log: log.With(
			slog.String("layer", "handler"),
			slog.String("component", "city_handler"),
		),
	}
}
func (h *cityHandler) List(c *gin.Context) {
	var filter ListFilter

	if stateID := c.Query("state_id"); stateID != "" {
		filter.StateID = &stateID
	}

	limitInt := 100 
	pageInt := 1    

	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limitInt = min(100, parsedLimit)
		}
	}
	filter.limit = limitInt

	if pageStr := c.Query("page"); pageStr != "" {
		if parsedPage, err := strconv.Atoi(pageStr); err == nil && parsedPage > 0 {
			pageInt = parsedPage
		}
	}

	filter.offset = (pageInt - 1) * limitInt

	list, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		h.log.Error("List failed", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, list)
}

func (h *cityHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	ct, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "city not found"})
			return
		}
		h.log.Error("GetByID failed", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ct)
}

func (h *cityHandler) Create(c *gin.Context) {
	var input CreateCityInput
	if err := c.Bind(&input); err != nil {
		h.log.Warn("Create bad request", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ct, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		h.log.Error("Create failed", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ct)
}

func (h *cityHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var input UpdateCityInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("Update bad request", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ct, err := h.svc.Update(c.Request.Context(), id, input)
	if err != nil {
		if err == ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "city not found"})
			return
		}
		h.log.Error("Update failed", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ct)
}

func (h *cityHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if err == ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "city not found"})
			return
		}
		h.log.Error("Delete failed", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *cityHandler) GetClosestCity(c *gin.Context) {
	lat, err := strconv.ParseFloat(c.Query("lat"), 64)
	if err != nil {
		h.log.Warn("invalid lat", slog.String("lat", c.Query("lat")))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid lat"})
		return
	}

	longValue := c.Query("long")
	if longValue == "" {
		longValue = c.Query("lon")
	}

	long, err := strconv.ParseFloat(longValue, 64)
	if err != nil {
		h.log.Warn("invalid long", slog.String("long", longValue))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid long"})
		return
	}

	result, err := h.svc.GetClosestCities(c.Request.Context(), lat, long)
	if err != nil {
		h.log.Error("GetClosestCity failed",
			slog.Float64("lat", lat),
			slog.Float64("long", long),
			slog.String("error", err.Error()),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
