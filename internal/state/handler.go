package state

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type stateHandler struct {
	svc StateService
	log *slog.Logger
}

func NewStateHandler(svc StateService, log *slog.Logger) *stateHandler {
	return &stateHandler{
		svc: svc,
		log: log.With(
			slog.String("layer", "handler"),
			slog.String("component", "state_handler"),
		),
	}
}

func (h *stateHandler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context())
	if err != nil {
		h.log.Error("List failed", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *stateHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	s, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "state not found"})
			return
		}
		h.log.Error("GetByID failed", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *stateHandler) Create(c *gin.Context) {
	var input CreateStateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("Create bad request", slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		h.log.Error("Create failed", slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, s)
}

func (h *stateHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var input UpdateStateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		h.log.Warn("Update bad request", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s, err := h.svc.Update(c.Request.Context(), id, input)
	if err != nil {
		if err == ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "state not found"})
			return
		}
		h.log.Error("Update failed", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *stateHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		if err == ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "state not found"})
			return
		}
		h.log.Error("Delete failed", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
