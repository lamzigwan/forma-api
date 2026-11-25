package app

import (
	"net/http"
	"time"

	"github.com/1440603524/setline-api/api"
)

func NewServer(port string) *http.Server {
	addr := "127.0.0.1:8080"
	if port != "" {
		addr = ":" + port
	}

	return &http.Server{
		Addr:              addr,
		Handler:           api.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
	}
}
