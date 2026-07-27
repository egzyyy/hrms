package main

import (
	"context"
	"log"
	"time"

	"hrms/backend/internal/config"
	"hrms/backend/internal/db"
	"hrms/backend/internal/seed"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	tz, err := time.LoadLocation(cfg.AppTZ)
	if err != nil {
		log.Fatalf("invalid APP_TZ %q: %v", cfg.AppTZ, err)
	}
	if err := seed.Run(ctx, pool, tz); err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Println("seed complete")
}
