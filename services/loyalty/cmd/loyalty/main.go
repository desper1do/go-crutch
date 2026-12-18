package main

import (
	"context"
	"log/slog"
	"os"

	loyaltyv1 "github.com/desper1do/go-crutch/gen/go/loyalty/v1"
	"github.com/desper1do/go-crutch/internal/platform/runtime"
	"github.com/desper1do/go-crutch/services/loyalty/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if err := runtime.Run(context.Background(), cfg, func(app runtime.Service) {
		loyaltyv1.RegisterLoyaltyServiceServer(app.GRPC, &loyaltyv1.UnimplementedLoyaltyServiceServer{})
	}); err != nil {
		slog.Error("run service", "error", err)
		os.Exit(1)
	}
}
