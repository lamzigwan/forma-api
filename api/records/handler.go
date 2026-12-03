package records

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/1440603524/forma-api/api/auth"
	"github.com/1440603524/forma-api/model"
	"github.com/1440603524/forma-api/util"
)

type recordResponse struct {
	model.Record
	RecordDate string `json:"recordDate"` // 记录日期
}

func (h *Handler) List(c *echo.Context) error {
	userID := auth.UserID(c)

	var rows []model.Record
	err := h.Database.WithContext(c.Request().Context()).
		Where("user_id = ?", userID).
		Order("recorded_at DESC, id DESC").
		Find(&rows).Error
	if err != nil {
		log.Printf("list records failed: %v", err)
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	items := make([]recordResponse, len(rows))
	for i, row := range rows {
		items[i] = recordResponse{
			Record:     row,
			RecordDate: time.UnixMilli(row.RecordedAt).In(h.Location).Format(time.DateOnly),
		}
	}

	return util.SuccessResponse(c, items)
}

func (h *Handler) Save(c *echo.Context) error {
	var input model.Record
	if err := c.Bind(&input); err != nil {
		return util.ErrorResponse(c, echo.StatusCode(err))
	}

	record, valid := h.FormaService.RecordService.PrepareRecord(input)
	if !valid {
		return util.ErrorResponse(c, http.StatusBadRequest)
	}

	recordedAt := time.Now().In(h.Location)
	record.UserID = auth.UserID(c)
	record.RecordedAt = recordedAt.UnixMilli()
	ctx := c.Request().Context()

	var err error
	if record.Kind == model.RecordWeight {
		err = h.FormaService.RecordService.SaveWeight(ctx, record, recordedAt)
	} else {
		err = h.Database.WithContext(ctx).Create(&record).Error
	}

	if err != nil {
		log.Printf("save record failed: %v", err)
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	return util.SuccessResponse(c, nil)
}

func (h *Handler) Delete(c *echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return util.ErrorResponse(c, http.StatusBadRequest)
	}

	userID := auth.UserID(c)
	result := h.Database.WithContext(c.Request().Context()).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&model.Record{})
	if result.Error != nil {
		log.Printf("delete record failed: %v", result.Error)
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	if result.RowsAffected == 0 {
		return util.ErrorResponse(c, http.StatusNotFound)
	}

	return util.SuccessResponse(c, nil)
}
