package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool opens a connection pool to Postgres at the given URL. A "pool" is a
// set of live database connections kept open and reused across requests —
// opening a fresh connection for every query would be far too slow.
//
// The returned pool is safe for many goroutines (concurrent requests) to use at
// once, and should be created once at startup and closed on shutdown.
func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err // Bad URL or immediate setup failure.
	}
	// pgxpool.New is lazy: it doesn't actually talk to the DB until first use.
	// Ping forces a real connection now so a wrong URL/credentials/unreachable
	// database fails fast at startup instead of on the first user request.
	if err := pool.Ping(ctx); err != nil {
		pool.Close() // Don't leak the pool we just created.
		return nil, err
	}
	return pool, nil
}
