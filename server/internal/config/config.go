package config

import (
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/nantapop-kj/coco-ai/server/internal/enums"
)

type Config struct {
	AppName     string
	AppEnv      enums.AppEnv
	ServerPort  string
	CorsOrigins []string

	Ollama   OllamaConfig
	Postgres PostgresConfig
}

type OllamaConfig struct {
	URL            string
	DefaultModel   string
	RequestTimeout time.Duration
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Schema   string
	SSLMode  string
}

func Load() *Config {
	_ = godotenv.Load()

	appEnv := enums.AppEnv(GetEnv("APP_ENV", string(enums.EnvDev)))

	return &Config{
		AppName:     GetEnv("APP_NAME", "coco-ai"),
		AppEnv:      appEnv,
		ServerPort:  GetEnv("SERVER_PORT", "3001"),
		CorsOrigins: GetEnvList("CORS_ORIGINS"),

		Ollama: OllamaConfig{
			URL:            strings.TrimRight(GetEnv("OLLAMA_URL", "http://localhost:11434"), "/"),
			DefaultModel:   GetEnv("DEFAULT_MODEL", "gemma3:4b"),
			RequestTimeout: time.Duration(GetEnvInt("REQUEST_TIMEOUT", 300)) * time.Second,
		},

		Postgres: PostgresConfig{
			Host:     GetEnv("PG_HOST", "localhost"),
			Port:     GetEnv("PG_PORT", "5432"),
			User:     GetEnv("PG_USER", ""),
			Password: GetEnv("PG_PASSWORD", ""),
			Database: GetEnv("PG_DATABASE", ""),
			Schema:   GetEnv("PG_SCHEMA", "public"),
			SSLMode:  GetEnv("PG_SSL_MODE", "disable"),
		},
	}
}
