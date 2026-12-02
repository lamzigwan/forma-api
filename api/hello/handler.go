package hello

import (
	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/util"
)

type helloResponse struct {
	Message string `json:"message"`
	Service string `json:"service"`
	Status  string `json:"status"`
}

func Get(c *echo.Context) error {
	return util.SuccessResponse(c, helloResponse{
		Message: "Hello from Go",
		Service: "forma-api",
		Status:  "ok",
	})
}
