package service

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/1440603524/setline-api/model"
)

func (s *RecordService) SaveWeight(ctx context.Context, record model.Record, recordedAt time.Time) error {
	year, month, day := recordedAt.Date()
	dayStart := time.Date(year, month, day, 0, 0, 0, 0, recordedAt.Location())
	nextDay := dayStart.AddDate(0, 0, 1)

	return s.database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('setline.records.weight'))").Error; err != nil {
			return err
		}

		var weight model.Record
		err := tx.Where("kind = ? AND recorded_at >= ? AND recorded_at < ?", model.RecordWeight, dayStart.UnixMilli(), nextDay.UnixMilli()).
			Take(&weight).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&record).Error
		}
		if err != nil {
			return err
		}

		return tx.Model(&weight).
			Where("recorded_at <= ?", record.RecordedAt).
			Updates(model.Record{
				Kilograms:  record.Kilograms,
				RecordedAt: record.RecordedAt,
			}).Error
	})
}
