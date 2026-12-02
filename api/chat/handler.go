package chat

import (
	"log"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/model"
	"github.com/1440603524/forma-api/util"
)

const chatHistoryLimit = 50

type sendRequest struct {
	Content string `json:"content"`
}

func (h *Handler) ListMessages(c *echo.Context) error {
	var rows []model.ChatMessage
	err := h.Database.WithContext(c.Request().Context()).Order("id DESC").Limit(chatHistoryLimit).Find(&rows).Error
	if err != nil {
		log.Printf("list chat messages failed: %v", err)
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	items := make([]model.ChatMessage, len(rows))
	for i, row := range rows {
		if row.Actions == nil {
			row.Actions = []string{}
		}
		items[len(rows)-1-i] = row
	}

	return util.SuccessResponse(c, items)
}

func (h *Handler) Send(c *echo.Context) error {
	var input sendRequest
	if err := c.Bind(&input); err != nil {
		return util.ErrorResponse(c, echo.StatusCode(err))
	}

	if strings.TrimSpace(input.Content) == "" {
		return util.ErrorResponse(c, http.StatusBadRequest)
	}

	exchange, err := h.FormaService.ChatService.Reply(c.Request().Context(), input.Content)
	if err != nil {
		log.Printf("chat reply failed: %v", err)
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	return util.SuccessResponse(c, exchange)
}
