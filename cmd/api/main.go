package main

import (
	"log"
	"net/http"

	"github.com/divyasree67/contact-import-api/api/config"
	devserver "github.com/divyasree67/contact-import-api/api/serverless/dev"
)

func main() {
	cfg := config.FromEnv()

	log.Printf("contact import API listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, devserver.NewRouter(cfg)); err != nil {
		log.Fatal(err)
	}
}
