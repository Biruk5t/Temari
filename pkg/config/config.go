// Package config loads runtime configuration from environment variables,
// 12-factor style (Technical Documentation §12.6). Nothing here is ever
// committed to source control with real values - see .env.example.
package config

import (
	"fmt"
	"os"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	HTTPAddr   string
	JWTSecret  []byte
}

func Load() (*Config, error) {
	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBName:     getEnv("DB_NAME", "temarilink_db"),
		DBUser:     getEnv("DB_USER", "app_user"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		HTTPAddr:   getEnv("HTTP_ADDR", ":8080"),
		JWTSecret:  []byte(os.Getenv("JWT_SECRET")),
	}
	if cfg.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required (set via environment, never hardcoded)")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET is required and must be at least 32 bytes (set via environment, never hardcoded)")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		c.DBHost, c.DBPort, c.DBName, c.DBUser, c.DBPassword)
}
