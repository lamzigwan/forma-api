package service

import (
	"net/http"
	"time"

	"gorm.io/gorm"

	"github.com/1440603524/forma-api/config"
)

type FormaService struct {
	AuthService   *AuthService
	RecordService *RecordService
	ChatService   *ChatService
}

type AuthService struct {
	database *gorm.DB
	secret   []byte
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

func Init(database *gorm.DB, location *time.Location, authSecret string, llm config.LLMConfig) *FormaService {
	authService := &AuthService{
		database: database,
		secret:   []byte(authSecret),
	}
	recordService := &RecordService{
		database: database,
	}
	chatService := &ChatService{
		database:      database,
		location:      location,
		recordService: recordService,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		llm: llm,
	}

	return &FormaService{
		AuthService:   authService,
		RecordService: recordService,
		ChatService:   chatService,
	}
}
