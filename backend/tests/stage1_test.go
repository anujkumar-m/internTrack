package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"interntrack-backend/config"
	"interntrack-backend/internal/routes"
	"interntrack-backend/internal/utils"
)

func TestConfigLoadMissingEnv(t *testing.T) {
	t.Setenv("APP_PORT", "")
	t.Setenv("DB_HOST", "")

	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error when required environment variables are missing, got nil")
	}
}

func TestConfigLoadValidEnv(t *testing.T) {
	t.Setenv("APP_PORT", "8080")
	t.Setenv("APP_ENV", "test")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "3306")
	t.Setenv("DB_USER", "root")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "interntrack")
	t.Setenv("JWT_SECRET", "test-secret-key")
	t.Setenv("JWT_EXPIRY", "24h")
	t.Setenv("UPLOAD_DIR", "./uploads")
	t.Setenv("MAX_UPLOAD_SIZE", "5242880")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error loading valid config: %v", err)
	}
	if cfg.AppPort != "8080" || cfg.DBName != "interntrack" {
		t.Fatalf("unexpected config values: %+v", cfg)
	}
}

func TestHealthEndpoint(t *testing.T) {
	router := routes.SetupRouter(nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp utils.APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success=true, got false")
	}
}
