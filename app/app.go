package app

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/1440603524/forma-api/api"
	"github.com/1440603524/forma-api/api/auth"
	"github.com/1440603524/forma-api/api/chat"
	"github.com/1440603524/forma-api/api/records"
	"github.com/1440603524/forma-api/config"
	"github.com/1440603524/forma-api/constant"
	"github.com/1440603524/forma-api/db"
	"github.com/1440603524/forma-api/service"
)

func Run(cfg config.Config) error {
	if cfg.AuthSecret == "" {
		return errors.New("AUTH_SECRET 未配置")
	}

	database, closeDatabase, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer closeDatabase()

	location := time.FixedZone(constant.TimeZoneName, constant.TimeZoneOffsetSeconds)
	formaService := service.Init(database, location, cfg.AuthSecret, cfg.LLM)

	authHandler := &auth.Handler{
		FormaService: formaService,
	}
	recordHandler := &records.Handler{
		Database:     database,
		Location:     location,
		FormaService: formaService,
	}
	chatHandler := &chat.Handler{
		Database:     database,
		FormaService: formaService,
	}

	router := echo.New()
	router.IPExtractor = echo.ExtractIPFromRealIPHeader()
	router.Use(middleware.Recover())
	api.RegisterRoutes(router, formaService.AuthService, authHandler, recordHandler, chatHandler)

	addr := "127.0.0.1:8080"
	if cfg.Port != "" {
		addr = ":" + cfg.Port
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Forma API starting on %s", server.Addr)
	return server.ListenAndServe()
}
