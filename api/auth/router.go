package auth

import (
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/1440603524/forma-api/service"
)

type Handler struct {
	FormaService *service.FormaService
}

func (h *Handler) RegisterPublicRouter(router *echo.Group) {
	loginLimiter := middleware.RateLimiter(middleware.NewRateLimiterMemoryStoreWithConfig(
		middleware.RateLimiterMemoryStoreConfig{
			Rate:      1.0 / 6.0,
			Burst:     5,
			ExpiresIn: 10 * time.Minute,
		},
	))
	router.POST("/auth/login", h.Login, loginLimiter, middleware.BodyLimit(4*1024))
}

func (h *Handler) RegisterProtectedRouter(router *echo.Group) {
	router.GET("/auth/me", h.Me)
}
