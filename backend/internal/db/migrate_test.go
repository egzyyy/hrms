package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/testsupport"
)

func TestMigrate_CreatesTables(t *testing.T) {
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))

	conn, err := pgx.Connect(context.Background(), url)
	require.NoError(t, err)
	defer conn.Close(context.Background())

	for _, table := range []string{"employees", "users"} {
		var exists bool
		err := conn.QueryRow(context.Background(),
			`SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)`, table,
		).Scan(&exists)
		require.NoError(t, err)
		require.True(t, exists, "table %s should exist", table)
	}
}
