package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds all configuration for the application
type Config struct {
	// Server configuration
	ServerHost string
	ServerPort string
	Mode       string

	// Database configuration
	DATABASE_URL string

	// Security configuration
	JWTSecret        string
	JWTExpiration    time.Duration
	RefreshTokenTTL  time.Duration

	// External services
	TraefikEnabled bool

	// Business configuration
	DefaultCurrency     string
	DefaultTimezone     string
	MaxImageSizeMB      int
	AllowedImageFormats []string
}

// Load loads configuration from environment variables
func Load() *Config {
	cfg := &Config{}

	// Server configuration
	cfg.ServerHost = getEnv("SERVER_HOST", "0.0.0.0")
	cfg.ServerPort = getEnv("SERVER_PORT", "3000")
	cfg.Mode = getEnv("NODE_ENV", "production")

	// Database configuration
	databaseURL := getEnv("DATABASE_URL", "")
	if databaseURL == "" {
		// Construir URL de base de datos desde variables individuales
		dbHost := getEnv("DB_HOST", "db")
		dbPort := getEnv("DB_PORT", "5432")
		dbUser := getEnv("DB_USER", "kaja_user")
		dbPassword := getEnv("DB_PASSWORD", "secure_password")
		dbName := getEnv("DB_NAME", "kaja_db")
		sslMode := getEnv("DB_SSL_MODE", "disable")
		
		cfg.DATABASE_URL = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			dbUser, dbPassword, dbHost, dbPort, dbName, sslMode,
		)
	} else {
		cfg.DATABASE_URL = databaseURL
	}

	// Security configuration
	cfg.JWTSecret = getEnv("JWT_SECRET", "change-this-very-secure-secret-key-minimum-32-chars")
	cfg.JWTExpiration = time.Duration(getEnvAsInt("JWT_EXPIRATION_HOURS", 24)) * time.Hour
	cfg.RefreshTokenTTL = time.Duration(getEnvAsInt("REFRESH_TOKEN_TTL_DAYS", 30)) * 24 * time.Hour

	// Business configuration
	cfg.DefaultCurrency = getEnv("DEFAULT_CURRENCY", "USD")
	cfg.DefaultTimezone = getEnv("DEFAULT_TIMEZONE", "UTC")
	cfg.MaxImageSizeMB = getEnvAsInt("MAX_IMAGE_SIZE_MB", 10)
	cfg.AllowedImageFormats = strings.Split(getEnv("ALLOWED_IMAGE_FORMATS", "jpg,jpeg,png"), ",")

	return cfg
}

// getEnv obtiene una variable de entorno o devuelve un valor por defecto
func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// getEnvAsInt obtiene una variable de entorno como entero
func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		var intValue int
		fmt.Sscanf(value, "%d", &intValue)
		return intValue
	}
	return defaultValue
}