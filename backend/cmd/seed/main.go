// Command seed fills an empty database with realistic demo data (employees,
// leave, payroll, etc.) so the app is usable for development and demos. Run it
// once after setting up the database with `go run ./cmd/seed`.
//
// Its startup mirrors the server (config -> migrate -> pool -> timezone) but,
// instead of listening for requests, it runs seed.Run and exits.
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
	// Make sure the tables exist before we try to insert demo rows into them.
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	// The timezone is passed through because seeded attendance/leave dates are
	// generated relative to "today" in the app's zone.
	tz, err := time.LoadLocation(cfg.AppTZ)
	if err != nil {
		log.Fatalf("invalid APP_TZ %q: %v", cfg.AppTZ, err)
	}
	if err := seed.Run(ctx, pool, tz); err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Println("seed complete")
}
