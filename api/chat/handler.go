package chat

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/api/auth"
	"github.com/1440603524/forma-api/model"
	"github.com/1440603524/forma-api/service"
	"github.com/1440603524/forma-api/util"
)

const (
	chatHistoryLimit = 50
	maxChatImages    = 4
)

type sendRequest struct {
	Content string   `json:"content"` // 消息内容
	Images  []string `json:"images"`  // 图片列表
}

func (h *Handler) ListMessages(c *echo.Context) error {
	userID := auth.UserID(c)

	var rows []model.ChatMessage
	err := h.Database.WithContext(c.Request().Context()).
		Where("user_id = ?", userID).
		Order("id DESC").
		Limit(chatHistoryLimit).
		Find(&rows).Error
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

func (h *Handler) Stream(c *echo.Context) error {
	content, images, status := parseSendRequest(c)
	if status != 0 {
		return util.ErrorResponse(c, status)
	}

	res := c.Response()
	res.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	res.Header().Set("Cache-Control", "no-cache, no-transform")
	res.Header().Set("X-Accel-Buffering", "no")
	res.WriteHeader(http.StatusOK)

	controller := http.NewResponseController(res)
	_ = controller.Flush()

	userID := auth.UserID(c)
	exchange, err := h.FormaService.ChatService.ReplyStream(
		c.Request().Context(),
		userID,
		content,
		images,
		service.ChatStreamCallbacks{
			OnAction: func(action string) {
				writeSSE(res, controller, "action", map[string]string{
					"action": action,
				})
			},
			OnDelta: func(text string) {
				writeSSE(res, controller, "delta", map[string]string{
					"text": text,
				})
			},
			OnReset: func() {
				writeSSE(res, controller, "reset", struct{}{})
			},
		},
	)
	if err != nil {
		log.Printf("chat stream failed: %v", err)
		writeSSE(res, controller, "error", map[string]string{
			"message": "回复失败，请稍后重试",
		})
		return nil
	}

	writeSSE(res, controller, "done", exchange)
	return nil
}

func parseSendRequest(c *echo.Context) (string, []string, int) {
	var input sendRequest
	if err := c.Bind(&input); err != nil {
		return "", nil, echo.StatusCode(err)
	}

	if len(input.Images) > maxChatImages {
		return "", nil, http.StatusBadRequest
	}

	images := make([]string, 0, len(input.Images))
	for _, raw := range input.Images {
		image := strings.TrimSpace(raw)
		prefix, payload, ok := strings.Cut(image, ";base64,")
		if !ok || !strings.HasPrefix(prefix, "data:image/") || strings.TrimSpace(payload) == "" {
			return "", nil, http.StatusBadRequest
		}
		images = append(images, image)
	}

	hasContent := strings.TrimSpace(input.Content) != ""
	if !hasContent && len(images) == 0 {
		return "", nil, http.StatusBadRequest
	}

	return input.Content, images, 0
}

func writeSSE(writer io.Writer, controller *http.ResponseController, event string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(writer, "event: %s\ndata: %s\n\n", event, raw)
	_ = controller.Flush()
}
