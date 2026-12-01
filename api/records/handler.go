package records

import (
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/1440603524/setline-api/model"
	"github.com/1440603524/setline-api/util"
)

type recordResponse struct {
	model.Record
	ID         int64  `json:"id"`
	RecordedAt int64  `json:"recordedAt"`
	RecordDate string `json:"recordDate"`
}

func (h *Handler) List(c *echo.Context) error {
	var rows []model.Record
	err := h.Database.WithContext(c.Request().Context()).Order("recorded_at DESC, id DESC").Find(&rows).Error
	if err != nil {
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	items := make([]recordResponse, len(rows))
	for i, row := range rows {
		items[i] = recordResponse{
			Record:     row,
			ID:         row.ID,
			RecordedAt: row.RecordedAt,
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

	record, valid := prepareRecord(input)
	if !valid {
		return util.ErrorResponse(c, http.StatusBadRequest)
	}

	recordedAt := time.Now().In(h.Location)
	record.RecordedAt = recordedAt.UnixMilli()
	ctx := c.Request().Context()

	var err error
	if record.Kind == model.RecordWeight {
		err = h.SetlineService.RecordService.SaveWeight(ctx, record, recordedAt)
	} else {
		err = h.Database.WithContext(ctx).Create(&record).Error
	}

	if err != nil {
		return util.ErrorResponse(c, http.StatusInternalServerError)
	}

	return util.SuccessResponse(c, nil)
}

func prepareRecord(input model.Record) (model.Record, bool) {
	switch input.Kind {
	case model.RecordWeight:
		return model.Record{
			Kind:      input.Kind,
			Kilograms: input.Kilograms,
		}, input.Kilograms > 0 && !math.IsInf(input.Kilograms, 1)
	case model.RecordTraining:
		validLoad := input.LoadKilograms == nil || *input.LoadKilograms >= 0
		valid := strings.TrimSpace(input.Exercise) != "" && input.SetCount > 0 && input.RepetitionsPerSet > 0 && validLoad
		return model.Record{
			Kind:              input.Kind,
			Exercise:          input.Exercise,
			SetCount:          input.SetCount,
			RepetitionsPerSet: input.RepetitionsPerSet,
			LoadKilograms:     input.LoadKilograms,
		}, valid
	case model.RecordNutrition:
		valid := strings.TrimSpace(input.Description) != "" && input.Meal >= model.MealBreakfast && input.Meal <= model.MealSnack
		return model.Record{
			Kind:        input.Kind,
			Meal:        input.Meal,
			Description: input.Description,
		}, valid
	default:
		return model.Record{}, false
	}
}
