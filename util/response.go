package util

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type errorBody struct {
	Message string `json:"message"` // 错误提示
}

func SuccessResponse(c *echo.Context, body any) error {
	return c.JSON(http.StatusOK, body)
}

func ErrorResponse(c *echo.Context, statusCode int) error {
	return c.JSON(statusCode, errorBody{Message: http.StatusText(statusCode)})
}
