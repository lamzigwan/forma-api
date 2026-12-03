package hello

import (
	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/util"
)

type helloResponse struct {
	Message string `json:"message"` // 欢迎提示
	Service string `json:"service"` // 服务标识
	Status  string `json:"status"`  // 健康状态
}

func Get(c *echo.Context) error {
	return util.SuccessResponse(c, helloResponse{
		Message: "Hello from Go",
		Service: "forma-api",
		Status:  "ok",
	})
}
