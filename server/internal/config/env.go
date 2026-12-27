package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/nantapop-kj/coco-ai/server/internal/logger"
)

func GetEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func GetEnvInt(key string, fallback int) int {
	v := GetEnv(key, "")
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		logger.Failed("invalid config value, using default", fmt.Errorf("%s: %w", key, err))
		return fallback
	}
	return n
}

func GetEnvFloat(key string, fallback float64) float64 {
	v := GetEnv(key, "")
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		logger.Failed("invalid config value, using default", fmt.Errorf("%s: %w", key, err))
		return fallback
	}
	return f
}

func GetEnvBool(key string, fallback bool) bool {
	v := GetEnv(key, "")
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		logger.Failed("invalid config value, using default", fmt.Errorf("%s: %w", key, err))
		return fallback
	}
	return b
}

func GetEnvList(key string) []string {
	var out []string
	for s := range strings.SplitSeq(GetEnv(key, ""), ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
