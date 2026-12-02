package main

import (
	"log"

	"github.com/1440603524/forma-api/app"
	"github.com/1440603524/forma-api/config"
)

func main() {
	if err := app.Run(config.Load()); err != nil {
		log.Fatal(err)
	}
}
