package config

import "os"

type Config struct {
	AppEnv       string
	Port         string
	DatabaseURL  string
	DXFExportDir string
}

func Load() Config {
	return Config{
		AppEnv:       env("APP_ENV", "development"),
		Port:         env("API_PORT", "8080"),
		DatabaseURL:  env("DATABASE_URL", "postgres://pv_design:pv_design@localhost:5432/pv_design?sslmode=disable"),
		DXFExportDir: env("DXF_EXPORT_DIR", "storage/exports"),
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
