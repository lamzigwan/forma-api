package auth

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/service"
	"github.com/1440603524/forma-api/util"
)

const authUserIDKey = "authUserID"

func RequireAuth(authService *service.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			header := strings.TrimSpace(c.Request().Header.Get("Authorization"))
			if len(header) <= len("Bearer ") || !strings.EqualFold(header[:len("Bearer ")], "Bearer ") {
				return util.ErrorResponse(c, http.StatusUnauthorized)
			}

			token := strings.TrimSpace(header[len("Bearer "):])
			userID, err := authService.VerifyToken(token)
			if errors.Is(err, service.ErrInvalidCredentials) {
				return util.ErrorResponse(c, http.StatusUnauthorized)
			}
			if err != nil {
				log.Printf("auth verify failed: %v", err)
				return util.ErrorResponse(c, http.StatusInternalServerError)
			}

			c.Set(authUserIDKey, userID)
			return next(c)
		}
	}
}

func UserID(c *echo.Context) int64 {
	value, _ := c.Get(authUserIDKey).(int64)
	return value
}
