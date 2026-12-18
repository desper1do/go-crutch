package migrate

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

func Up(ctx context.Context, dsn, schema string, files fs.FS) (err error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return errors.New("invalid migration configuration")
	}
	db := stdlib.OpenDB(*cfg)
	defer func() { err = errors.Join(err, db.Close()) }()
	var current, role string
	if err = db.QueryRowContext(ctx, "SELECT current_schema(), current_user").Scan(&current, &role); err != nil {
		return err
	}
	if current != schema || role != schema+"_migrator" {
		return fmt.Errorf("unexpected migration role or schema for %s", schema)
	}
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockID(int64(crc32.ChecksumIEEE([]byte(schema)))), lock.WithLockTimeout(1, 60))
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
