// Command server is the main entry point of the HRMS backend: it boots the API
// that the browser front-end talks to. Running `go run ./cmd/server` starts it.
//
// Startup happens in a fixed order because each step depends on the previous
// one: load settings -> ensure the DB schema is up to date -> open a DB
// connection pool -> load the timezone -> build the router -> start listening.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"hrms/backend/internal/config"
	"hrms/backend/internal/db"
	"hrms/backend/internal/server"
)

func main() {
	// ctx is the background context for startup work (the DB pool ties its
	// lifetime to it). We never cancel it here — the process runs until killed.
	ctx := context.Background()

	// 1. Read configuration from environment variables (DB URL, JWT secret,
	//    port, timezone). Load returns an error if anything required is missing.
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err) // log.Fatal prints the error and exits with status 1.
	}

	// 2. Apply any pending database migrations so the schema matches the code
	//    before we serve a single request. Safe to run every boot: already-
	//    applied migrations are skipped.
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// 3. Open a pool of reusable Postgres connections. Opening one connection
	//    per request would be far too slow, so we share this pool everywhere.
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close() // Cleanly close all connections when main() returns.

	// 4. Load the app timezone. Attendance/leave dates are interpreted in this
	//    zone, so a bad value must stop the server rather than silently drift.
	tz, err := time.LoadLocation(cfg.AppTZ)
	if err != nil {
		log.Fatalf("invalid APP_TZ %q: %v", cfg.AppTZ, err)
	}

	// 5. Build the router (all routes + middleware wired up) and start serving.
	//    ListenAndServe blocks forever; it only returns if the server crashes.
	r := server.NewRouter(pool, cfg.JWTSecret, tz, cfg.AnthropicKey)
	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatal(err)
	}
}
