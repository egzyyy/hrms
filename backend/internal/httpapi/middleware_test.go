package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/auth"
	"hrms/backend/internal/httpapi"
)

func protected(secret string, roles ...string) http.Handler {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := httpapi.CallerFrom(r.Context())
		httpapi.JSON(w, http.StatusOK, map[string]string{"employeeId": c.EmployeeID})
	})
	return httpapi.RequireAuth(secret)(httpapi.RequireRole(roles...)(h))
}

func TestRequireAuth_NoToken(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	protected("s", "admin").ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRequireRole_WrongRole(t *testing.T) {
	tok, _ := auth.IssueToken("s", "u1", "employee", "e3", "Chloe", "e@x", time.Hour)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	protected("s", "admin").ServeHTTP(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestRequireRole_Allowed(t *testing.T) {
	tok, _ := auth.IssueToken("s", "u1", "admin", "e1", "Aisha", "a@x", time.Hour)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	protected("s", "admin").ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "e1")
}
