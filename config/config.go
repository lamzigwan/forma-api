package config

import (
	"os"
	"strings"
)

type Config struct {
	Port        string
	DatabaseURL string
	LLM         LLMConfig
}

type LLMConfig struct {
	BaseURL string
	APIKey  string
	Model   string
}

func Load() Config {
	return Config{
		Port:        strings.TrimSpace(os.Getenv("PORT")),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		LLM: LLMConfig{
			BaseURL: strings.TrimRight(strings.TrimSpace(os.Getenv("LLM_BASE_URL")), "/"),
			APIKey:  strings.TrimSpace(os.Getenv("LLM_API_KEY")),
			Model:   strings.TrimSpace(os.Getenv("LLM_MODEL")),
		},
	}
}
