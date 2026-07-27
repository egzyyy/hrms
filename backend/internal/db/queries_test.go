package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/testsupport"
)

func TestCreateAndListEmployees(t *testing.T) {
	ctx := context.Background()
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))

	pool, err := db.NewPool(ctx, url)
	require.NoError(t, err)
	defer pool.Close()

	q := db.New(pool)
	created, err := q.CreateEmployee(ctx, db.CreateEmployeeParams{
		Name:           "Test Person",
		Email:          "test@hrms.demo",
		Phone:          "011-0000",
		Department:     "Engineering",
		Title:          "Engineer",
		ManagerID:      nil,
		StartDate:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		BaseSalary:     6000,
		Role:           "employee",
		AttendanceRate: 96,
	})
	require.NoError(t, err)
	require.NotEqual(t, "00000000-0000-0000-0000-000000000000", created.ID.String())

	list, err := q.ListEmployees(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "Test Person", list[0].Name)

	got, err := q.GetEmployee(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "test@hrms.demo", got.Email)
}
