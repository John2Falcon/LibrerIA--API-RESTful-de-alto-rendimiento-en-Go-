package config

import (
	"os"
)

type Config struct {
	Port      string
	IndexPath string
	Env       string
}

func Load() *Config {
	return &Config{
		Port:      getEnv("PORT", "8080"),
		IndexPath: getEnv("INDEX_PATH", "./data/books.bleve"),
		Env:       getEnv("ENV", "development"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
