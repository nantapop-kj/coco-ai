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
	Queue    QueueConfig
}

type QueueConfig struct {
	MaxConcurrency int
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

	ConnectTimeout time.Duration
}

func Load() *Config {
	for _, f := range []string{".env", "../.env"} {
		_ = godotenv.Load(f)
	}

	appEnv := enums.AppEnv(GetEnv("APP_ENV", string(enums.EnvDev)))

	return &Config{
		AppName:     GetEnv("APP_NAME", ""),
		AppEnv:      appEnv,
		ServerPort:  GetEnv("SERVER_PORT", ""),
		CorsOrigins: GetEnvList("CORS_ORIGINS"),

		Ollama: OllamaConfig{
			URL:            strings.TrimRight(GetEnv("OLLAMA_URL", ""), "/"),
			DefaultModel:   GetEnv("DEFAULT_MODEL", ""),
			RequestTimeout: time.Duration(GetEnvInt("REQUEST_TIMEOUT", 300)) * time.Second,
		},

		Queue: QueueConfig{
			MaxConcurrency: GetEnvInt("MAX_CONCURRENCY", 2),
		},

		Postgres: PostgresConfig{
			Host:           GetEnv("PG_HOST", "localhost"),
			Port:           GetEnv("PG_PORT", "5432"),
			User:           GetEnv("PG_USER", ""),
			Password:       GetEnv("PG_PASSWORD", ""),
			Database:       GetEnv("PG_DATABASE", ""),
			Schema:         GetEnv("PG_SCHEMA", "public"),
			SSLMode:        GetEnv("PG_SSL_MODE", "disable"),
			ConnectTimeout: time.Duration(GetEnvInt("PG_CONNECT_TIMEOUT", 60)) * time.Second,
		},
	}
}
