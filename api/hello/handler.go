package hello

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func Get(c *echo.Context) error {
	return c.JSON(http.StatusOK, response{
		Message: "Hello from Go",
		Service: "setline-api",
		Status:  "ok",
	})
}
