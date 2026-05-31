package main

import (
	"context"
	"log"
	"net/http"

	"pv-design/services/api/internal/api"
	"pv-design/services/api/internal/config"
	"pv-design/services/api/internal/repository/db"
	"pv-design/services/api/internal/store"
)

func main() {
	cfg := config.Load()
	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	router := api.NewRouter(cfg, store.NewPostgresStore(pool))

	log.Printf("pv-design api listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("api server stopped: %v", err)
	}
}
