package httpapi

import (
	"context"
	"net/http"
	"strings"

	"hrms/backend/internal/auth"
)

// Caller is the identity of whoever is making the current request, unpacked from
// their login token by RequireAuth. Handlers read it (via CallerFrom) to know
// "who is asking" so they can enforce per-user rules — e.g. an employee may see
// only their own record. Think of it as the verified name badge on the request.
type Caller struct {
	UserID     string // The user account ID (used as the token's Subject).
	Role       string // "admin", "manager", or "employee".
	EmployeeID string // The employee row this user maps to.
	Name       string
	Email      string
}

// ctxKey is a private type used only as a lookup key for stashing the Caller in
// the request context. Using our own unexported type (instead of a plain
// string) guarantees no other package can accidentally collide with our key.
type ctxKey int

const callerKey ctxKey = 0

// RequireAuth is middleware that guards routes behind login. "Middleware" is a
// wrapper that runs BEFORE the real handler: it can inspect the request and
// either reject it or let it through. This one checks the request carries a
// valid login token; if so it attaches the Caller and calls the next handler,
// otherwise it stops with 401 Unauthorized.
//
// The nested-function shape (a function returning a function returning a
// handler) is the standard Go middleware pattern: the outer call captures the
// `secret`, and `next` is whatever handler comes after this guard in the chain.
func RequireAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Tokens arrive in the "Authorization: Bearer <token>" header. Strip
			// the "Bearer " prefix; if it isn't there, no token was sent.
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				Error(w, http.StatusUnauthorized, "missing bearer token")
				return
			}
			// Verify the token's signature and expiry. A failure here means the
			// token is forged, altered, or expired — reject it.
			claims, err := auth.ParseToken(secret, token)
			if err != nil {
				Error(w, http.StatusUnauthorized, "invalid token")
				return
			}
			// Token is valid: build the Caller from its claims...
			c := Caller{
				UserID: claims.Subject, Role: claims.Role, EmployeeID: claims.EmployeeID,
				Name: claims.Name, Email: claims.Email,
			}
			// ...store it in the request context and hand off to the next
			// handler. r.WithContext returns a copy of the request carrying the
			// Caller, which downstream handlers retrieve with CallerFrom.
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callerKey, c)))
		})
	}
}

// RequireRole is middleware that allows the request through only if the caller's
// role is one of the listed roles. It MUST sit after RequireAuth in the chain,
// because it relies on the Caller that RequireAuth put into the context.
//
// Example: RequireRole("admin") blocks everyone but admins; RequireRole(
// "manager", "admin") allows either. Rejections return 403 Forbidden — the
// caller is logged in but not permitted, which is different from 401.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := CallerFrom(r.Context())
			if !ok {
				// No Caller in context means RequireAuth didn't run first — a
				// wiring bug, but treat it as unauthenticated to be safe.
				Error(w, http.StatusUnauthorized, "not authenticated")
				return
			}
			// Let the request through as soon as the role matches any allowed one.
			for _, role := range roles {
				if c.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			// No role matched: allowed to be here (logged in) but not for this.
			Error(w, http.StatusForbidden, "forbidden")
		})
	}
}

// CallerFrom pulls the Caller back out of the request context. The bool is false
// when no Caller is present (i.e. the route wasn't behind RequireAuth), so
// callers should check it before trusting the returned identity.
func CallerFrom(ctx context.Context) (Caller, bool) {
	c, ok := ctx.Value(callerKey).(Caller)
	return c, ok
}
