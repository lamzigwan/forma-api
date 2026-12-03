package api

import (
	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/api/auth"
	"github.com/1440603524/forma-api/api/chat"
	"github.com/1440603524/forma-api/service"
)

func RegisterRoutes(
	router *echo.Echo,
	authService *service.AuthService,
	authHandler *auth.Handler,
	chatHandler *chat.Handler,
) {
	apiRoutes := router.Group("/api")
	authHandler.RegisterPublicRouter(apiRoutes)

	protected := apiRoutes.Group("", auth.RequireAuth(authService))
	authHandler.RegisterProtectedRouter(protected)
	chatHandler.RegisterRouter(protected)
}
