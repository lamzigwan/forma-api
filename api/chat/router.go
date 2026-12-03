package chat

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"

	"github.com/1440603524/forma-api/service"
)

type Handler struct {
	Database     *gorm.DB
	FormaService *service.FormaService
}

func (h *Handler) RegisterRouter(router *echo.Group) {
	router.GET("/chat/messages", h.ListMessages)
	router.POST("/chat/stream", h.Stream, middleware.BodyLimit(4*1024*1024))
}
