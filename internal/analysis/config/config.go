package config

import (
	"log"
	"os"
)

type Config struct {
	DBURL          string
	FileStorageURL string
	HTTPPort       string
}

func Load() Config {
	return Config{
		DBURL:          mustGetEnv("DATABASE_URL"),
		FileStorageURL: mustGetEnv("FILESTORAGE_BASE_URL"),
		HTTPPort:       getEnvWithDefault("ANALYSIS_HTTP_PORT", "8080"),
	}
}

func mustGetEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("environment variable %s is required", key)
	}
	return val
}

func getEnvWithDefault(key, def string) string {
	val := os.Getenv(key)
	if val == "" {
		return def
	}
	return val
}
