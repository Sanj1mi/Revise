// Package config ... Im Ayanami Rei, Who u are?
package config

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPServer HTTPServerCfg
	Postgres   PostgresCfg
	JWT        JWTCfg
}

type PostgresCfg struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type JWTCfg struct {
	Secret string
	TTL    time.Duration
}

type HTTPServerCfg struct {
	Port string
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil {
		slog.Error(".env not found")
	}

	return &Config{
		HTTPServer: HTTPServerCfg{
			Port: getEnv("HTTP_PORT", "8080"),
		},
		Postgres: PostgresCfg{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "postgres"),
		},
		JWT: JWTCfg{
			Secret: getEnv("JWT_SECRET", ""),
			TTL:    parseDuration(getEnv("JWT_TTL", "15m")),
		},
	}
}

func (c *Config) PostgresDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.Postgres.Host, c.Postgres.Port, c.Postgres.User, c.Postgres.Password, c.Postgres.DBName)
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		slog.Error("Invalid duration")
		return 15 * time.Minute
	}
	return d
}
