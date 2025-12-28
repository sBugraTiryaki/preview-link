package config

import (
	"os"
	"strconv"
)

type Config struct {
	// Cloudflare
	CFToken string

	// Timer
	Hours int

	// Laravel
	AppPath    string
	AppKey     string
	DBDatabase string
	DBUsername string
	DBPassword string

	// Server
	Port int
}

func Load() *Config {
	hours, _ := strconv.Atoi(getEnv("HOURS", "2"))
	port, _ := strconv.Atoi(getEnv("PORT", "80"))

	return &Config{
		CFToken:    os.Getenv("CF_TOKEN"),
		Hours:      hours,
		AppPath:    getEnv("APP_PATH", "/app"),
		AppKey:     os.Getenv("APP_KEY"),
		DBDatabase: getEnv("DB_DATABASE", "laravel"),
		DBUsername: getEnv("DB_USERNAME", "laravel"),
		DBPassword: getEnv("DB_PASSWORD", "secret"),
		Port:       port,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
