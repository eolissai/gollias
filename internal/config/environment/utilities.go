package environment

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

func envOrDefault(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if ok {
		return value
	}
	return fallback
}

func parsePort(key, value string) (string, error) {
	if _, err := strconv.Atoi(value); err != nil {
		return "", fmt.Errorf("invalid %s %q: %w", key, value, err)
	}
	return value, nil
}

func normalizeServerPort(port string) (string, error) {
	trimmed := strings.TrimPrefix(port, ":")
	if _, err := parsePort("SERVER_PORT", trimmed); err != nil {
		return "", err
	}

	if strings.HasPrefix(port, ":") {
		return port, nil
	}

	return ":" + port, nil
}

func parseLogLevel(value string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(value)); err != nil {
		return 0, fmt.Errorf("invalid LOG_LEVEL %q: %w", value, err)
	}
	return level, nil
}
