package config

import (
	"os"
)

type MainConfig struct {
	ServerPort string
}

func LoadMainConfig() *MainConfig {
	return &MainConfig{
		ServerPort: getEnv("SERVER_PORT", ":8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

type RepositoryConfig struct {
	DBDriver      string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	MigrationPath string
}

func LoadRepositoryConfig() *RepositoryConfig {
	return &RepositoryConfig{
		DBDriver:      getEnv("DB_DRIVER", "postgres"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPassword:    getEnv("DB_PASSWORD", "123"),
		DBName:        getEnv("DB_NAME", "testdb"),
		MigrationPath: getEnv("DB_MIGRATIONPATH", "file://internal/migration"),
	}
}
