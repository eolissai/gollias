package database

import (
	"context"
	"log/slog"
)

func Migrate(ctx context.Context,models... any) error {
	db, err := GetDatabase()
	if err != nil {
		return err
	}

	slog.Info("running auto-migrate", "models", len(models))
	return db.WithContext(ctx).AutoMigrate(models...)
}
