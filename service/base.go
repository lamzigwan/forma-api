package service

import "gorm.io/gorm"

type SetlineService struct {
	RecordService *RecordService
}

type RecordService struct {
	database *gorm.DB
}

func Init(database *gorm.DB) *SetlineService {
	return &SetlineService{
		RecordService: &RecordService{database: database},
	}
}
