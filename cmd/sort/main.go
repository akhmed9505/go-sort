package main

import (
	"log"

	"go-sort/internal/app"
	"go-sort/internal/config"
)

func main() {
	cfg, err := config.ParseFlags()
	if err != nil {
		log.Fatal(err)
	}

	err = app.Run(cfg)
	if err != nil {
		log.Fatal(err)
	}
}
