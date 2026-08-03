package db

import (
	"errors"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"hrms/backend/migrations"
)

// Migrate brings the database schema up to the latest version by applying every
// "up" migration in the migrations folder that hasn't run yet. Migrations are
// the versioned SQL files that create and alter tables; running them keeps the
// database's shape in sync with what the code expects.
//
// It is safe to call on every startup: golang-migrate records which migrations
// have already run, so completed ones are skipped and "no change" is not an
// error.
func Migrate(databaseURL string) error {
	// Load the migration SQL files that were embedded into the binary at build
	// time (see migrations/embed.go). Embedding means we don't need the .sql
	// files on disk in production — they travel inside the executable.
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}
	// golang-migrate's pgx/v5 driver expects the "pgx5://" URL scheme, so
	// rewrite the standard "postgres://"/"postgresql://" prefix to match.
	dbURL := "pgx5://" + strings.TrimPrefix(strings.TrimPrefix(databaseURL, "postgres://"), "postgresql://")
	m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
	if err != nil {
		return err
	}
	defer m.Close()
	// Up applies all pending migrations. ErrNoChange just means "already up to
	// date", which is a normal, successful outcome — so we ignore it and treat
	// everything else as a real failure.
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
