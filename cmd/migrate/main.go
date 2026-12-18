package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/desper1do/go-crutch/internal/platform/migrate"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	schema := os.Getenv("SCHEMA")
	err := migrate.Up(ctx, "", schema, os.DirFS("/migrations"))
	cancel()
	if err != nil {
		slog.Error("migration failed", "schema", schema, "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied", "schema", schema)
}
