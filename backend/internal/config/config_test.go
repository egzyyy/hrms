package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "s")
	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, "postgres://x", c.DatabaseURL)
	require.Equal(t, "s", c.JWTSecret)
	require.Equal(t, "8080", c.Port)
	require.Equal(t, "Asia/Kuala_Lumpur", c.AppTZ)
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "s")
	_, err := Load()
	require.Error(t, err)
}

func TestLoad_OverridesPortAndTZ(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "s")
	t.Setenv("PORT", "9090")
	t.Setenv("APP_TZ", "UTC")
	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, "9090", c.Port)
	require.Equal(t, "UTC", c.AppTZ)
}
