package main

import (
	"log"
	"os"

	"github.com/1440603524/setline-api/app"
	"github.com/1440603524/setline-api/constant"
)

func main() {
	if err := app.Run(os.Getenv(constant.EnvPort), os.Getenv(constant.EnvDatabaseURL)); err != nil {
		log.Fatal(err)
	}
}
