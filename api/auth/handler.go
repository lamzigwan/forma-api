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

type loginRequest struct {
	Username string `json:"username"` // 登录账号
	Password string `json:"password"` // 登录密码
}

func (h *Handler) Login(c *echo.Context) error {
	var input loginRequest
	if err := c.Bind(&input); err != nil {
		return util.ErrorResponse(c, echo.StatusCode(err))
	}

	username := strings.TrimSpace(input.Username)
	if username == "" || input.Password == "" {
		return util.ErrorResponse(c, http.StatusBadRequest)
	}

	session, err := h.FormaService.AuthService.Login(c.Request().Context(), username, input.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		return util.ErrorResponse(c, http.StatusUnauthorized)
	}
	if err != nil {
		log.Printf("auth login failed: %v", err)
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	return util.SuccessResponse(c, session)
}

func (h *Handler) Me(c *echo.Context) error {
	userID := UserID(c)
	user, err := h.FormaService.AuthService.GetUser(c.Request().Context(), userID)
	if errors.Is(err, service.ErrInvalidCredentials) {
		return util.ErrorResponse(c, http.StatusUnauthorized)
	}
	if err != nil {
		log.Printf("auth me failed: %v", err)
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	return util.SuccessResponse(c, user)
}
