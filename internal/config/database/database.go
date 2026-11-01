package database

import (
	"fmt"
	"sync"

	"github.com/eolissai/gollias/internal/config/environment"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var databaseOnce = sync.OnceValues(getDatabase)

func getDatabase() (*gorm.DB, error) {
	env, err := environment.Load()
	if err != nil {
		return nil, err
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		env.DB_HOST, env.DB_USER, env.DB_PASSWORD, env.DB_NAME,
		env.DB_PORT, env.DB_SSLMODE, env.DB_TIMEZONE,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func GetDatabase() (*gorm.DB, error) {
	return databaseOnce()
}
