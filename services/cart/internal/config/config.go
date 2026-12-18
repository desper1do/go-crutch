package config

import (
	"fmt"

	platform "github.com/desper1do/go-crutch/internal/platform/config"
)

func Load() (platform.Config, error) {
	cfg, err := platform.Load("CART", platform.Defaults{HTTPAddr: ":8082", GRPCAddr: ":50052"})
	if err == nil && cfg.ServiceName != "cart" {
		return platform.Config{}, fmt.Errorf("invalid cart service name")
	}
	return cfg, err
}
