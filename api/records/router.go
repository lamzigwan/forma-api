package records

import (
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"

	"github.com/1440603524/setline-api/service"
)

type Handler struct {
	Database       *gorm.DB
	Location       *time.Location
	SetlineService *service.SetlineService
}

func (h *Handler) RegisterRouter(router *echo.Group) {
	router.GET("/records", h.List)
	router.POST("/records", h.Save, middleware.BodyLimit(8*1024))
}
