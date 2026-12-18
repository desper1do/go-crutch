package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Defaults struct {
	HTTPAddr string
	GRPCAddr string
}

type Config struct {
	ServiceName    string
	HTTPAddr       string
	GRPCAddr       string
	DatabaseURL    string
	DatabaseSchema string
}

func Load(prefix string, defaults Defaults) (Config, error) {
	get := func(name, fallback string) string {
		if value := os.Getenv(prefix + "_" + name); value != "" {
			return value
		}
		return fallback
	}
	cfg := Config{
		ServiceName: get("SERVICE_NAME", ""),
		HTTPAddr:    get("HTTP_ADDR", defaults.HTTPAddr),
		DatabaseURL: get("DATABASE_URL", ""),
	}
	if defaults.GRPCAddr != "" {
		cfg.GRPCAddr = get("GRPC_ADDR", defaults.GRPCAddr)
	}
	cfg.DatabaseSchema = get("DATABASE_SCHEMA", cfg.ServiceName)
	if strings.TrimSpace(cfg.ServiceName) == "" || cfg.DatabaseSchema != cfg.ServiceName {
		return Config{}, fmt.Errorf("invalid %s service name or schema", prefix)
	}
	u, err := url.Parse(cfg.DatabaseURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || len(u.Path) < 2 {
		return Config{}, fmt.Errorf("invalid %s_DATABASE_URL", prefix)
	}
	if !validAddress(cfg.HTTPAddr) || (cfg.GRPCAddr != "" && (!validAddress(cfg.GRPCAddr) || cfg.GRPCAddr == cfg.HTTPAddr)) {
		return Config{}, fmt.Errorf("invalid %s listen address", prefix)
	}
	return cfg, nil
}

func validAddress(addr string) bool {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n != 0
}
