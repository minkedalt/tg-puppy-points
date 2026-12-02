package migrate

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func AutoMigrate(ctx context.Context, db *sql.DB) error {
	pr, err := goose.NewProvider(
		goose.DialectSQLite3,
		db,
		migrationFs,
		goose.WithVerbose(true),
	)

	if err != nil {
		return err
	}

	_, err = pr.Up(ctx)
	if err != nil {
		return err
	}

	return nil
}
