package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort     string
	DatabaseURL string
	JWTSecret   string
	HMACSecret  string
	PGPKey      string
	SMTPHost    string
	SMTPPort    int
	SMTPUser    string
	SMTPPass    string
	SMTPFrom    string
	LogLevel    string
}

func Load() Config {
	return Config{
		AppPort:     getEnv("APP_PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/bank_api?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "dev_jwt_secret_change_me"),
		HMACSecret:  getEnv("HMAC_SECRET", "dev_hmac_secret_change_me"),
		PGPKey:      getEnv("PGP_SYMMETRIC_KEY", "dev_pgp_key_change_me"),
		SMTPHost:    getEnv("SMTP_HOST", "smtp.example.com"),
		SMTPPort:    getEnvInt("SMTP_PORT", 587),
		SMTPUser:    getEnv("SMTP_USER", "noreply@example.com"),
		SMTPPass:    getEnv("SMTP_PASS", "password"),
		SMTPFrom:    getEnv("SMTP_FROM", "noreply@example.com"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func getEnvInt(key string, fallback int) int {
	v, err := strconv.Atoi(getEnv(key, ""))
	if err != nil {
		return fallback
	}
	return v
}
