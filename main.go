package main

import (
	"log"
	"net/http"

	"insurance-claims-api/config"
	"insurance-claims-api/routes"
)

func main() {
	cfg := config.LoadConfig()
	mux := routes.SetupRoutes()

	log.Printf("Starting %s on %s", cfg.AppName, cfg.Port)
	if err := http.ListenAndServe(cfg.Port, mux); err != nil {
		log.Fatal(err)
	}
}
