package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadUsesEnvironmentAndRejectsMissingName(t *testing.T) {
	t.Setenv("TEST_SERVICE_NAME", "catalog")
	t.Setenv("TEST_HTTP_ADDR", ":8181")
	t.Setenv("TEST_DATABASE_URL", "postgres://catalog:secret@localhost/db")
	t.Setenv("TEST_DATABASE_SCHEMA", "catalog")

	got, err := Load("TEST", Defaults{})
	require.NoError(t, err)
	require.Equal(t, "catalog", got.ServiceName)
	require.Equal(t, ":8181", got.HTTPAddr)
	require.Equal(t, "catalog", got.DatabaseSchema)

	t.Setenv("TEST_SERVICE_NAME", "")
	_, err = Load("TEST", Defaults{})
	require.Error(t, err)
}

func TestInvalidEnvironment(t *testing.T) {
	t.Setenv("TEST_SERVICE_NAME", "catalog")
	t.Setenv("TEST_DATABASE_URL", "postgres://catalog_app:test@localhost/db")
	for key, value := range map[string]string{
		"HTTP_ADDR": ":65536", "GRPC_ADDR": "bad", "DATABASE_URL": "invalid", "DATABASE_SCHEMA": "cart", "SERVICE_NAME": " ",
	} {
		t.Run(key, func(t *testing.T) {
			t.Setenv("TEST_"+key, value)
			_, err := Load("TEST", Defaults{HTTPAddr: ":8081", GRPCAddr: ":50051"})
			require.Error(t, err)
		})
	}
}
