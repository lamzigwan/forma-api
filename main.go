package main

import (
	"log"
	"os"

	"github.com/1440603524/setline-api/app"
)

func main() {
	server := app.NewServer(os.Getenv("PORT"))
	log.Printf("Setline API listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
