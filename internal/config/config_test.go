package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const path = "../../config/."

func TestLoadConfig(t *testing.T) {
	cfg, err := LoadConfig(path)
	require.NoError(t, err)
	require.NotEmpty(t, &cfg)
	require.Equal(t, "sqlite3", cfg.DBDriver)
	require.Equal(t, "sqlite3://storage/data.db", cfg.DBSource)
	require.Equal(t, "localhost", cfg.Server)
	require.Equal(t, 8001, cfg.Port)
}
