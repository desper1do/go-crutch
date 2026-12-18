package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, url, schema string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open pool: %w", err)
	}
	if err = Check(ctx, pool, schema); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func Check(ctx context.Context, pool *pgxpool.Pool, schema string) error {
	var ok bool
	err := pool.QueryRow(ctx, "SELECT current_user = $1 AND current_schema() IS NOT DISTINCT FROM $2::name", schema+"_app", schema).Scan(&ok)
	if err != nil {
		return fmt.Errorf("check database: %w", err)
	}
	if !ok {
		return fmt.Errorf("unexpected database role or schema for %s", schema)
	}
	return nil
}
