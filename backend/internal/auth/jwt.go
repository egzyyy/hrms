// Package auth handles login security: creating the signed tokens a user
// carries to prove who they are (JWTs), and hashing passwords for safe storage.
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is the data we pack inside a login token. When a user logs in we put
// their identity here; on every later request we read it back out to know who
// is calling. Because the token is *signed*, these values cannot be tampered
// with by the client — but they are NOT encrypted, so never store secrets here.
//
// Embedding jwt.RegisteredClaims adds the standard fields (Subject, IssuedAt,
// ExpiresAt, ...) that the JWT library manages for us.
type Claims struct {
	Role       string `json:"role"`       // "admin", "manager", or "employee" — drives access control.
	EmployeeID string `json:"employeeId"` // Which employee row this login maps to.
	Name       string `json:"name"`
	Email      string `json:"email"`
	jwt.RegisteredClaims
}

// IssueToken creates a new signed token for a user who just logged in. The token
// expires after ttl, after which the user must log in again. secret is the
// server's private signing key — anyone who knows it can forge tokens, so it
// must stay secret. The returned string is what the client sends back on every
// request in the "Authorization: Bearer <token>" header.
func IssueToken(secret, userID, role, employeeID, name, email string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		Role:       role,
		EmployeeID: employeeID,
		Name:       name,
		Email:      email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,                          // Standard "who" field: the user account ID.
			IssuedAt:  jwt.NewNumericDate(now),          // When the token was created.
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)), // When it stops being valid.
		},
	}
	// HS256 signs the token using our secret. SignedString produces the final
	// compact token string.
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseToken verifies a token string and, if valid, returns the Claims inside.
// It fails if the token is expired, was signed with a different secret, or has
// been altered — so a successful return means "this identity is trustworthy".
func ParseToken(secret, tokenStr string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		// Security check: only accept HMAC-signed tokens. Without this, an
		// attacker could switch the algorithm (e.g. to "none") to bypass the
		// signature check — a well-known JWT vulnerability.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil // The key used to verify the signature.
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
