package httpapi

import (
	"context"
	"net/http"
	"strings"

	"hrms/backend/internal/auth"
)

type Caller struct {
	UserID     string
	Role       string
	EmployeeID string
	Name       string
	Email      string
}

type ctxKey int

const callerKey ctxKey = 0

func RequireAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				Error(w, http.StatusUnauthorized, "missing bearer token")
				return
			}
			claims, err := auth.ParseToken(secret, token)
			if err != nil {
				Error(w, http.StatusUnauthorized, "invalid token")
				return
			}
			c := Caller{
				UserID: claims.Subject, Role: claims.Role, EmployeeID: claims.EmployeeID,
				Name: claims.Name, Email: claims.Email,
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callerKey, c)))
		})
	}
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := CallerFrom(r.Context())
			if !ok {
				Error(w, http.StatusUnauthorized, "not authenticated")
				return
			}
			for _, role := range roles {
				if c.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			Error(w, http.StatusForbidden, "forbidden")
		})
	}
}

func CallerFrom(ctx context.Context) (Caller, bool) {
	c, ok := ctx.Value(callerKey).(Caller)
	return c, ok
}
