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
	DBTLS                  string
	JWTSecret              string
	JWTExpiry              time.Duration
	MaxUploadSize          int64
	SupabaseURL            string
	SupabaseServiceRoleKey string
	SupabaseStorageBucket  string
	CORSOrigin             string
	GoogleClientID         string
}

// Load reads environment variables (loading .env files if present) and validates required values.
func Load() (*Config, error) {
	// Load environment files if they exist; ignore missing files so Render/cloud env vars still work.
	envFiles := []string{".env.local", ".env"}
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") || strings.EqualFold(os.Getenv("RENDER"), "true") {
		envFiles = []string{".env.production", ".env"}
	}
	for _, file := range envFiles {
		if err := godotenv.Load(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to load %s file: %w", file, err)
		}
	}

	required := []string{
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"JWT_SECRET",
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

	appPort := strings.TrimSpace(os.Getenv("APP_PORT"))
	if appPort == "" {
		appPort = strings.TrimSpace(os.Getenv("PORT"))
	}
	if appPort == "" {
		appPort = "8080"
	}
	portNum, err := strconv.Atoi(appPort)
	if err != nil || portNum <= 0 || portNum > 65535 {
		return nil, fmt.Errorf("invalid APP_PORT/PORT: %q", appPort)
	}

	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		if strings.EqualFold(os.Getenv("RENDER"), "true") {
			appEnv = "production"
		} else {
			appEnv = "development"
		}
	}

	dbPortNum, err := strconv.Atoi(os.Getenv("DB_PORT"))
	if err != nil || dbPortNum <= 0 || dbPortNum > 65535 {
		return nil, fmt.Errorf("invalid DB_PORT: %q", os.Getenv("DB_PORT"))
	}

	rawJWTExpiry := strings.TrimSpace(os.Getenv("JWT_EXPIRY"))
	if rawJWTExpiry == "" {
		rawJWTExpiry = "24h"
	}
	jwtExpiry, err := time.ParseDuration(rawJWTExpiry)
	if err != nil || jwtExpiry <= 0 {
		return nil, fmt.Errorf("invalid JWT_EXPIRY: %q", rawJWTExpiry)
	}

	rawMaxUpload := strings.TrimSpace(os.Getenv("MAX_UPLOAD_SIZE"))
	if rawMaxUpload == "" {
		rawMaxUpload = "5242880"
	}
	maxUploadSize, err := strconv.ParseInt(rawMaxUpload, 10, 64)
	if err != nil || maxUploadSize <= 0 {
		return nil, fmt.Errorf("invalid MAX_UPLOAD_SIZE: %q", rawMaxUpload)
	}

	corsOrigin := strings.TrimSpace(os.Getenv("CORS_ORIGIN"))
	if corsOrigin == "" {
		corsOrigin = "http://localhost:3000"
	}

	dbHost := strings.TrimSpace(os.Getenv("DB_HOST"))
	dbTLS := strings.TrimSpace(os.Getenv("DB_TLS"))
	if dbTLS == "" && strings.Contains(strings.ToLower(dbHost), "tidbcloud.com") {
		dbTLS = "true"
	}

	return &Config{
		AppPort:                appPort,
		AppEnv:                 appEnv,
		DBHost:                 dbHost,
		DBPort:                 strings.TrimSpace(os.Getenv("DB_PORT")),
		DBUser:                 strings.TrimSpace(os.Getenv("DB_USER")),
		DBPassword:             os.Getenv("DB_PASSWORD"),
		DBName:                 strings.TrimSpace(os.Getenv("DB_NAME")),
		DBTLS:                  dbTLS,
		JWTSecret:              os.Getenv("JWT_SECRET"),
		JWTExpiry:              jwtExpiry,
		MaxUploadSize:          maxUploadSize,
		SupabaseURL:            strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/"),
		SupabaseServiceRoleKey: strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY")),
		SupabaseStorageBucket:  strings.TrimSpace(os.Getenv("SUPABASE_STORAGE_BUCKET")),
		CORSOrigin:             corsOrigin,
		GoogleClientID:         strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
	}, nil
}

// DSN builds the MySQL/TiDB Cloud connection string without logging credentials.
func (c *Config) DSN() string {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
	if c.DBTLS != "" && !strings.EqualFold(c.DBTLS, "false") {
		dsn += "&tls=" + c.DBTLS
	}
	return dsn
}
