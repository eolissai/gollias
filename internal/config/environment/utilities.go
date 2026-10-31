package environment

import (
	"fmt"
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

func normalizeServerPort(port string) (string, error) {
	if value, err := strconv.Atoi(strings.TrimPrefix(port, ":")); err != nil {
		return "", fmt.Errorf("Invalid port value: %v", value)
	}

	if strings.HasPrefix(port, ":") {
		return port, nil
	}

	return ":" + port, nil
}
