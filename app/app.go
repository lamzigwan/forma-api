package app

import (
	"log"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/1440603524/setline-api/api"
	"github.com/1440603524/setline-api/api/records"
	"github.com/1440603524/setline-api/constant"
	"github.com/1440603524/setline-api/db"
	"github.com/1440603524/setline-api/service"
)

func Run(port, databaseURL string) error {
	database, closeDatabase, err := db.Open(databaseURL)
	if err != nil {
		return err
	}
	defer closeDatabase()

	setlineService := service.Init(database)
	recordHandler := &records.Handler{
		Database:       database,
		Location:       time.FixedZone(constant.TimeZoneName, constant.TimeZoneOffsetSeconds),
		SetlineService: setlineService,
	}

	router := echo.New()
	router.Use(middleware.Recover())
	api.RegisterRoutes(router, recordHandler)

	addr := "127.0.0.1:8080"
	if port != "" {
		addr = ":" + port
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Setline API starting on %s", server.Addr)
	return server.ListenAndServe()
}
