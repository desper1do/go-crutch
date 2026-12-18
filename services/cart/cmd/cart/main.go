package main

import (
	"context"
	"log/slog"
	"os"

	cartv1 "github.com/desper1do/go-crutch/gen/go/cart/v1"
	"github.com/desper1do/go-crutch/internal/platform/runtime"
	"github.com/desper1do/go-crutch/services/cart/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}
	if err := runtime.Run(context.Background(), cfg, func(app runtime.Service) {
		cartv1.RegisterCartServiceServer(app.GRPC, &cartv1.UnimplementedCartServiceServer{})
	}); err != nil {
		slog.Error("run service", "error", err)
		os.Exit(1)
	}
}
