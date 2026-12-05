package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all validated runtime configuration loaded from environment variables.
type Config struct {
	AppPort                string
	AppEnv                 string
	DBHost                 string
	DBPort                 string
	DBUser                 string
	DBPassword             string
	DBName                 string
	JWTSecret              string
	JWTExpiry              time.Duration
	MaxUploadSize          int64
	SupabaseURL            string
	SupabaseServiceRoleKey string
	SupabaseStorageBucket  string
	CORSOrigin             string
}

// Load reads environment variables (loading .env if present) and validates required values.
func Load() (*Config, error) {
	// Load .env if it exists; ignore missing file so production env vars still work.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	required := []string{
		"APP_PORT",
		"APP_ENV",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"JWT_SECRET",
		"JWT_EXPIRY",
		"MAX_UPLOAD_SIZE",
		"SUPABASE_URL",
		"SUPABASE_SERVICE_ROLE_KEY",
		"SUPABASE_STORAGE_BUCKET",
	}

	var missing []string
	for _, key := range required {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	portNum, err := strconv.Atoi(os.Getenv("APP_PORT"))
	if err != nil || portNum <= 0 || portNum > 65535 {
		return nil, fmt.Errorf("invalid APP_PORT: %q", os.Getenv("APP_PORT"))
	}

	dbPortNum, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil || dbPortNum <= 0 || dbPortNum > 65535 {
		return nil, fmt.Errorf("invalid DB_PORT: %q", os.Getenv("DB_PORT"))
	}

	jwtExpiry, err := time.ParseDuration(strings.TrimSpace(os.Getenv("JWT_EXPIRY")))
	if err != nil || jwtExpiry <= 0 {
		return nil, fmt.Errorf("invalid JWT_EXPIRY: %q", os.Getenv("JWT_EXPIRY"))
	}

	maxUploadSize, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("MAX_UPLOAD_SIZE")), 10, 64)
	if err != nil || maxUploadSize <= 0 {
		return nil, fmt.Errorf("invalid MAX_UPLOAD_SIZE: %q", os.Getenv("MAX_UPLOAD_SIZE"))
	}

	corsOrigin := strings.TrimSpace(os.Getenv("CORS_ORIGIN"))
	if corsOrigin == "" {
		corsOrigin = "http://localhost:3000"
	}

	return &Config{
		AppPort:                strings.TrimSpace(os.Getenv("APP_PORT")),
		AppEnv:                 strings.TrimSpace(os.Getenv("APP_ENV")),
		DBHost:                 strings.TrimSpace(os.Getenv("DB_HOST")),
		DBPort:                 strings.TrimSpace(os.Getenv("DB_PORT")),
		DBUser:                 strings.TrimSpace(os.Getenv("DB_USER")),
		DBPassword:             os.Getenv("DB_PASSWORD"),
		DBName:                 strings.TrimSpace(os.Getenv("DB_NAME")),
		JWTSecret:              os.Getenv("JWT_SECRET"),
		JWTExpiry:              jwtExpiry,
		MaxUploadSize:          maxUploadSize,
		SupabaseURL:            strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/"),
		SupabaseServiceRoleKey: strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY")),
		SupabaseStorageBucket:  strings.TrimSpace(os.Getenv("SUPABASE_STORAGE_BUCKET")),
		CORSOrigin:             corsOrigin,
	}, nil
}

// DSN builds the MySQL connection string without logging credentials.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}
