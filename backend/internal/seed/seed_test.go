package seed_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/seed"
	"hrms/backend/internal/testsupport"
)

func TestSeed_PopulatesRoster(t *testing.T) {
	ctx := context.Background()
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))
	pool, err := db.NewPool(ctx, url)
	require.NoError(t, err)
	defer pool.Close()

	require.NoError(t, seed.Run(ctx, pool))

	q := db.New(pool)
	employees, err := q.ListEmployees(ctx)
	require.NoError(t, err)
	require.Len(t, employees, 48)

	authRow, err := q.GetAuthByEmail(ctx, "admin@hrms.demo")
	require.NoError(t, err)
	require.Equal(t, "admin", authRow.Role)
	require.Equal(t, "Aisha Rahman", authRow.EmployeeName)

	// Idempotent: a second run still yields 48, not 96.
	require.NoError(t, seed.Run(ctx, pool))
	again, err := q.ListEmployees(ctx)
	require.NoError(t, err)
	require.Len(t, again, 48)
}
