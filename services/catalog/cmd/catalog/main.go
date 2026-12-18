package main

import (
	"context"
	"log/slog"
	"os"

	catalogv1 "github.com/desper1do/go-crutch/gen/go/catalog/v1"
	"github.com/desper1do/go-crutch/internal/platform/runtime"
	"github.com/desper1do/go-crutch/services/catalog/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if err := runtime.Run(context.Background(), cfg, func(app runtime.Service) {
		catalogv1.RegisterCatalogServiceServer(app.GRPC, &catalogv1.UnimplementedCatalogServiceServer{})
	}); err != nil {
		slog.Error("run service", "error", err)
		os.Exit(1)
	}
}
