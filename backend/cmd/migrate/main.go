// Command migrate applies the database schema migrations and then exits. The
// server also migrates on startup, but this standalone tool is handy in CI or
// deploy scripts where you want to run migrations as a separate, explicit step.
// Run it with `go run ./cmd/migrate`.
package main

import (
	"log"

	"hrms/backend/internal/config"
	"hrms/backend/internal/db"
)

func main() {
	// Load config just to get the DATABASE_URL (migrations need nothing else).
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	// Bring the schema up to the latest version. Already-applied steps are
	// skipped, so re-running this is safe.
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrations applied")
}
