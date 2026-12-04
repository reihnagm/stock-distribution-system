package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort               string
	DBHost                string
	DBPort                string
	DBUser                string
	DBPassword            string
	DBName                string
	DBSSLMode             string
	JWTSecret             string
	AccessTokenTTLMinutes int
	RefreshTokenTTLDays   int
	RedisAddr             string
	PawoonWebhookSecret   string
	OTLPEndpoint          string
	OTelServiceName       string
	SlowQueryMS           int
}

func Load() Config {
	return Config{
		AppPort:               env("APP_PORT", "8080"),
		DBHost:                env("DB_HOST", "localhost"),
		DBPort:                env("DB_PORT", "5432"),
		DBUser:                env("DB_USER", "postgres"),
		DBPassword:            env("DB_PASSWORD", "postgres"),
		DBName:                env("DB_NAME", "stock_distribution"),
		DBSSLMode:             env("DB_SSLMODE", "disable"),
		JWTSecret:             env("JWT_SECRET", "dev-secret"),
		AccessTokenTTLMinutes: envInt("ACCESS_TOKEN_TTL_MINUTES", 30),
		RefreshTokenTTLDays:   envInt("REFRESH_TOKEN_TTL_DAYS", 14),
		RedisAddr:             env("REDIS_ADDR", "localhost:6379"),
		PawoonWebhookSecret:   env("PAWOON_WEBHOOK_SECRET", ""),
		OTLPEndpoint:          env("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
		OTelServiceName:       env("OTEL_SERVICE_NAME", "stock-distribution-api"),
		SlowQueryMS:           envInt("SLOW_QUERY_MS", 200),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
