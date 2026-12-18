package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/desper1do/go-crutch/internal/platform/runtime"
	"github.com/desper1do/go-crutch/services/orders/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if err := runtime.Run(context.Background(), cfg, nil); err != nil {
		slog.Error("run service", "error", err)
		os.Exit(1)
	}
}
