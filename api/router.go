package api

import (
	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/api/chat"
	"github.com/1440603524/forma-api/api/hello"
	"github.com/1440603524/forma-api/api/records"
)

func RegisterRoutes(router *echo.Echo, recordHandler *records.Handler, chatHandler *chat.Handler) {
	apiRoutes := router.Group("/api")
	apiRoutes.GET("/hello", hello.Get)
	recordHandler.RegisterRouter(apiRoutes)
	chatHandler.RegisterRouter(apiRoutes)
}
