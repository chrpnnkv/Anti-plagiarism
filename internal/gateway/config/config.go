package config

import (
	"log"
	"os"
)

type Config struct {
	AnalysisURL       string
	FileStorageURL    string
	GatewayListenPort string
}

func Load() Config {
	return Config{
		AnalysisURL:       mustGetEnv("ANALYSIS_BASE_URL"),
		FileStorageURL:    mustGetEnv("FILESTORAGE_BASE_URL"),
		GatewayListenPort: getEnvWithDefault("GATEWAY_HTTP_PORT", "8082"),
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
