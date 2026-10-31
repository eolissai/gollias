package environment

import "log/slog"

type Env struct {
	SERVER_PORT string
	LOG_LEVEL   slog.Level
}

func Load() (Env, error) {
	envValues := &Env{}
	port, err := normalizeServerPort(envOrDefault("SERVER_PORT", ":8080"))
	if err != nil {
		return *envValues, err
	}

	level, err := parseLogLevel(envOrDefault("LOG_LEVEL", "info"))
	if err != nil {
		return *envValues, err
	}

	envValues.SERVER_PORT = port
	envValues.LOG_LEVEL = level

	return *envValues, nil
}
