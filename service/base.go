package service

import (
	"net/http"
	"time"

	"gorm.io/gorm"

	"github.com/1440603524/forma-api/config"
)

type FormaService struct {
	RecordService *RecordService
	ChatService   *ChatService
}

type RecordService struct {
	database *gorm.DB
}

type ChatService struct {
	database      *gorm.DB
	location      *time.Location
	recordService *RecordService
	httpClient    *http.Client
	llm           config.LLMConfig
}

func Init(database *gorm.DB, location *time.Location, llm config.LLMConfig) *FormaService {
	recordService := &RecordService{
		database: database,
	}
	chatService := &ChatService{
		database:      database,
		location:      location,
		recordService: recordService,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
		llm: llm,
	}

	return &FormaService{
		RecordService: recordService,
		ChatService:   chatService,
	}
}
