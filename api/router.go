package api

import (
	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/api/auth"
	"github.com/1440603524/forma-api/api/chat"
	"github.com/1440603524/forma-api/api/hello"
	"github.com/1440603524/forma-api/api/records"
	"github.com/1440603524/forma-api/service"
)

func RegisterRoutes(
	router *echo.Echo,
	authService *service.AuthService,
	authHandler *auth.Handler,
	recordHandler *records.Handler,
	chatHandler *chat.Handler,
) {
	apiRoutes := router.Group("/api")
	apiRoutes.GET("/hello", hello.Get)
	authHandler.RegisterPublicRouter(apiRoutes)

	protected := apiRoutes.Group("", auth.RequireAuth(authService))
	authHandler.RegisterProtectedRouter(protected)
	recordHandler.RegisterRouter(protected)
	chatHandler.RegisterRouter(protected)
}
