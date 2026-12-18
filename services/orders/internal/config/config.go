package config

import (
	"fmt"

	platform "github.com/desper1do/go-crutch/internal/platform/config"
)

func Load() (platform.Config, error) {
	cfg, err := platform.Load("ORDERS", platform.Defaults{HTTPAddr: ":8083"})
	if err == nil && cfg.ServiceName != "orders" {
		return platform.Config{}, fmt.Errorf("invalid orders service name")
	}
	return cfg, err
}
