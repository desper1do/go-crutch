package config

import (
	"fmt"

	platform "github.com/desper1do/go-crutch/internal/platform/config"
)

func Load() (platform.Config, error) {
	cfg, err := platform.Load("LOYALTY", platform.Defaults{HTTPAddr: ":8084", GRPCAddr: ":50054"})
	if err == nil && cfg.ServiceName != "loyalty" {
		return platform.Config{}, fmt.Errorf("invalid loyalty service name")
	}
	return cfg, err
}
