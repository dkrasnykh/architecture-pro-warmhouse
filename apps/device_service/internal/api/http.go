package api

import (
	"context"
	"net/http"

	"github.com/dkrasnykh/architecture-pro-warmhouse/apps/device_service/internal/pkg/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-http-utils/headers"
)

type Storager interface {
	GetDevices(ctx context.Context) ([]domain.Device, error)
	CreateDevice(ctx context.Context, d domain.Device) (domain.Device, error)
	UpsertDevice(ctx context.Context, d domain.Device) (domain.Device, error)
}

// Handler ...
type Handler struct {
	storage Storager
}

// NewHandler ...
func NewHandler(storage Storager) *Handler {
	return &Handler{
		storage: storage,
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.POST("/device", h.create)
	router.GET("/devices", h.getAll)

	return router
}

func (h *Handler) getAll(c *gin.Context) {
	var (
		resp []domain.Device
		err  error
	)
	ctx := c.Request.Context()

	if resp, err = h.storage.GetDevices(ctx); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{err.Error()})
		return
	}
	if len(resp) == 0 {
		c.AbortWithStatusJSON(http.StatusNoContent, errorResponse{"response is empty"})
		return
	}
	c.Header(headers.ContentType, "application/json")
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) create(c *gin.Context) {
	ctx := c.Request.Context()

	var device domain.Device
	if err := c.BindJSON(&device); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, errorResponse{"invalid input body"})
		return
	}
	if _, err := h.storage.UpsertDevice(ctx, device); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, errorResponse{err.Error()})
		return
	}
	c.Status(http.StatusAccepted)
}

type errorResponse struct {
	Message string `json:"message"`
}
