package environment

import (
	"log/slog"
	"sync"
)

type Env struct {
	SERVER_PORT string
	LOG_LEVEL   slog.Level

	DB_HOST     string
	DB_PORT     string
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string
	DB_SSLMODE  string
	DB_TIMEZONE string
}

func load () (Env, error) {
	envValues := &Env{}
	port, err := normalizeServerPort(envOrDefault("SERVER_PORT", ":8080"))
	if err != nil {
		return *envValues, err
	}

	level, err := parseLogLevel(envOrDefault("LOG_LEVEL", "info"))
	if err != nil {
		return *envValues, err
	}

	dbPort, err := parsePort("DB_PORT", envOrDefault("DB_PORT", "5432"))
	if err != nil {
		return *envValues, err
	}

	envValues.SERVER_PORT = port
	envValues.LOG_LEVEL = level
	envValues.DB_HOST = envOrDefault("DB_HOST", "localhost")
	envValues.DB_PORT = dbPort
	envValues.DB_USER = envOrDefault("DB_USER", "postgres")
	envValues.DB_PASSWORD = envOrDefault("DB_PASSWORD", "")
	envValues.DB_NAME = envOrDefault("DB_NAME", "postgres")
	envValues.DB_SSLMODE = envOrDefault("DB_SSLMODE", "disable")
	envValues.DB_TIMEZONE = envOrDefault("DB_TIMEZONE", "UTC")

	return *envValues, nil
}


var loadOnce = sync.OnceValues(load)

func Load() (Env, error) {
	return loadOnce()
}
