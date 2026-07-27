package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIssueAndParseToken(t *testing.T) {
	tok, err := IssueToken("secret", "u1", "admin", "e1", "Aisha", "admin@hrms.demo", time.Hour)
	require.NoError(t, err)

	claims, err := ParseToken("secret", tok)
	require.NoError(t, err)
	require.Equal(t, "u1", claims.Subject)
	require.Equal(t, "admin", claims.Role)
	require.Equal(t, "e1", claims.EmployeeID)
	require.Equal(t, "Aisha", claims.Name)
}

func TestParseToken_WrongSecret(t *testing.T) {
	tok, err := IssueToken("secret", "u1", "admin", "e1", "Aisha", "a@b.c", time.Hour)
	require.NoError(t, err)
	_, err = ParseToken("other-secret", tok)
	require.Error(t, err)
}

func TestParseToken_Expired(t *testing.T) {
	tok, err := IssueToken("secret", "u1", "admin", "e1", "Aisha", "a@b.c", -time.Hour)
	require.NoError(t, err)
	_, err = ParseToken("secret", tok)
	require.Error(t, err)
}
