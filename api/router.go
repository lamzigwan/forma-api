package api

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/1440603524/setline-api/api/hello"
)

func NewRouter() *echo.Echo {
	router := echo.New()
	router.Use(middleware.Recover())
	router.GET("/api/hello", hello.Get)
	return router
}
