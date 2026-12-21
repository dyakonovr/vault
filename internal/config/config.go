package config

import (
	"fmt"
	"os"
	"strconv"
	"vault/pkg/logger"

	"github.com/joho/godotenv"
)

type Config struct {
	HttpServerPort int
	Database       DatabaseConfig
}

type DatabaseConfig struct {
	PostgresUser         string
	PostgresPassword     string
	PostgresHost         string
	PostgresPort         int
	PostgresDatabaseName string
}

func Parse() Config {
	if err := godotenv.Load(); err != nil {
		logger.Warnf("No .env file found, using environment variables: %s", err.Error())
	}

	return Config{
		HttpServerPort: parseIntValue("HTTP_SERVER_PORT", 8080),

		Database: DatabaseConfig{
			PostgresUser:         parseValue("POSTGRES_USERNAME", "postgres"),
			PostgresPassword:     parseValue("POSTGRES_PASSWORD", "postgres"),
			PostgresHost:         parseValue("POSTGRES_HOST", "localhost"),
			PostgresPort:         parseIntValue("POSTGRES_PORT", 5432),
			PostgresDatabaseName: parseValue("POSTGRES_DATABASE_NAME", "taskflow"),
		},
	}
}

func parseValue(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseIntValue(key string, defaultVal int) int {
	str := parseValue(key, "")
	if str == "" {
		return defaultVal
	}

	val, err := strconv.Atoi(str)
	if err != nil {
		logger.Fatalf("Invalid integer value for %s: %q", key, str)
	}
	return val
}

func (d *DatabaseConfig) GetDatabaseURL() string {
	// "postgres://username:password@localhost:5432/database_name"
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s", d.PostgresUser, d.PostgresPassword, d.PostgresHost, d.PostgresPort, d.PostgresDatabaseName)
}
