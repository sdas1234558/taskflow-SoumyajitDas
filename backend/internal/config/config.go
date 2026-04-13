package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	AppPort     string
	DatabaseURL string
	JWTSecret   string
	JWTIssuer   string

	RunMigrations bool
	MigrationsDir string
	RunSeed       bool
	SeedFile      string
}

func Load() (Config, error) {
	cfg := Config{
		AppPort:     getEnv("APP_PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		JWTIssuer:   getEnv("JWT_ISSUER", "taskflow-api"),

		RunMigrations: getEnvBool("RUN_MIGRATIONS", true),
		MigrationsDir: getEnv("MIGRATIONS_DIR", "./migrations"),
		RunSeed:       getEnvBool("RUN_SEED", false),
		SeedFile:      getEnv("SEED_FILE", "./seed/seed.sql"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	return cfg, nil
}

func getEnv(key string, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}

	return v
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}

	return parsed
}
