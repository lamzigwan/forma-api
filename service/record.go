package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/1440603524/forma-api/model"
)

func (s *RecordService) PrepareRecord(input model.Record) (model.Record, bool) {
	switch input.Kind {
	case model.RecordWeight:
		return model.Record{
			Kind:      input.Kind,
			Kilograms: input.Kilograms,
		}, input.Kilograms > 0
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

func (s *RecordService) SaveWeight(ctx context.Context, record model.Record, recordedAt time.Time) error {
	year, month, day := recordedAt.Date()
	dayStart := time.Date(year, month, day, 0, 0, 0, 0, recordedAt.Location())
	nextDay := dayStart.AddDate(0, 0, 1)

	return s.database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('forma.records.weight:' || ?::text))", record.UserID).Error; err != nil {
			return err
		}

		var weight model.Record
		err := tx.Where(
			"user_id = ? AND kind = ? AND recorded_at >= ? AND recorded_at < ?",
			record.UserID,
			model.RecordWeight,
			dayStart.UnixMilli(),
			nextDay.UnixMilli(),
		).Take(&weight).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&record).Error
		}
		if err != nil {
			return err
		}

		return tx.Model(&weight).Updates(model.Record{
			Kilograms:  record.Kilograms,
			RecordedAt: record.RecordedAt,
		}).Error
	})
}
