package config

import (
	"fmt"

	platform "github.com/desper1do/go-crutch/internal/platform/config"
)

func Load() (platform.Config, error) {
	cfg, err := platform.Load("CATALOG", platform.Defaults{HTTPAddr: ":8081", GRPCAddr: ":50051"})
	if err == nil && cfg.ServiceName != "catalog" {
		return platform.Config{}, fmt.Errorf("invalid catalog service name")
	}
	return cfg, err
}
