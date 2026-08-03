package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/seed"
	"hrms/backend/internal/server"
	"hrms/backend/internal/testsupport"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	ctx := context.Background()
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))
	pool, err := db.NewPool(ctx, url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	require.NoError(t, seed.Run(ctx, pool, time.UTC))

	// AI assistant key is empty in tests: /ai/ask returns 503, the rest is unaffected.
	srv := httptest.NewServer(server.NewRouter(pool, "test-secret", time.UTC, ""))
	t.Cleanup(srv.Close)
	return srv
}

func TestLogin_Success(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Post(srv.URL+"/api/auth/login", "application/json",
		strings.NewReader(`{"email":"admin@hrms.demo","password":"admin123"}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, decodeJSON(resp, &body))
	require.NotEmpty(t, body["token"])
	require.Equal(t, "admin", body["role"])
	require.Equal(t, "Aisha Rahman", body["name"])
}

func TestLogin_WrongPassword(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Post(srv.URL+"/api/auth/login", "application/json",
		strings.NewReader(`{"email":"admin@hrms.demo","password":"nope"}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}
