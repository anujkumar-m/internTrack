package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/routes"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

const testJWTSecret = "unit-test-jwt-secret-key-at-least-32-chars"

type mockUserRepository struct {
	users map[string]*models.User
}

func newMockUserRepository(t *testing.T) *mockUserRepository {
	t.Helper()

	hash, err := utils.HashPassword("Password123!")
	if err != nil {
		t.Fatalf("failed to hash test password: %v", err)
	}

	return &mockUserRepository{
		users: map[string]*models.User{
			"student@example.com": {
				ID:           1,
				Name:         "Student One",
				Email:        "student@example.com",
				PasswordHash: hash,
				Role:         models.RoleStudent,
				IsActive:     true,
				Status:       models.RecordStatusActive,
			},
			"mentor@example.com": {
				ID:           2,
				Name:         "Mentor One",
				Email:        "mentor@example.com",
				PasswordHash: hash,
				Role:         models.RoleMentor,
				IsActive:     true,
				Status:       models.RecordStatusActive,
			},
			"admin@example.com": {
				ID:           3,
				Name:         "Admin One",
				Email:        "admin@example.com",
				PasswordHash: hash,
				Role:         models.RoleAdmin,
				IsActive:     true,
				Status:       models.RecordStatusActive,
			},
			"inactive@example.com": {
				ID:           4,
				Name:         "Inactive User",
				Email:        "inactive@example.com",
				PasswordHash: hash,
				Role:         models.RoleStudent,
				IsActive:     false,
				Status:       models.RecordStatusActive,
			},
			"deleted@example.com": {
				ID:           5,
				Name:         "Deleted User",
				Email:        "deleted@example.com",
				PasswordHash: hash,
				Role:         models.RoleStudent,
				IsActive:     true,
				Status:       models.RecordStatusDeleted,
			},
		},
	}
}

func (m *mockUserRepository) FindByEmail(email string) (*models.User, error) {
	u, ok := m.users[strings.ToLower(email)]
	if !ok || u.Status != models.RecordStatusActive {
		return nil, repositories.ErrUserNotFound
	}
	return u, nil
}

func (m *mockUserRepository) FindByID(id uint64) (*models.User, error) {
	for _, u := range m.users {
		if u.ID == id && u.Status == models.RecordStatusActive {
			return u, nil
		}
	}
	return nil, repositories.ErrUserNotFound
}

func setupAuthTestRouter(t *testing.T) (*gin.Engine, *mockUserRepository) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	repo := newMockUserRepository(t)
	authService := services.NewAuthService(repo, testJWTSecret, time.Hour)
	authHandler := handlers.NewAuthHandler(authService)
	authMW := middleware.AuthMiddleware(testJWTSecret)

	r := gin.New()
	v1 := r.Group("/api/v1")
	routes.RegisterAuthRoutes(v1, authHandler, authMW)

	// Role-restricted test routes for authorization verification
	v1.GET("/test/admin-only", authMW, middleware.RoleMiddleware(models.RoleAdmin), func(c *gin.Context) {
		utils.SuccessResponse(c, http.StatusOK, "admin access granted", nil)
	})
	v1.GET("/test/student-only", authMW, middleware.RoleMiddleware(models.RoleStudent), func(c *gin.Context) {
		utils.SuccessResponse(c, http.StatusOK, "student access granted", nil)
	})

	return r, repo
}

func performJSONRequest(r *gin.Engine, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestAuthLoginSuccessAndNeverExposesHash(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	rec := performJSONRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "student@example.com",
		"password": "Password123!",
	}, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Fatalf("response must never contain password_hash")
	}

	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			Token string             `json:"token"`
			User  models.UserSummary `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if !resp.Success || resp.Data.Token == "" || resp.Data.User.ID != 1 || resp.Data.User.Role != models.RoleStudent {
		t.Fatalf("unexpected login response: %+v", resp)
	}
}

func TestAuthLoginInvalidInput(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	rec := performJSONRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email": "not-an-email",
	}, "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid input, got %d", rec.Code)
	}
}

func TestAuthLoginIncorrectPassword(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	rec := performJSONRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "student@example.com",
		"password": "WrongPassword!",
	}, "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for incorrect password, got %d", rec.Code)
	}
}

func TestAuthLoginInactiveAndSoftDeletedAccounts(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	for _, email := range []string{"inactive@example.com", "deleted@example.com"} {
		rec := performJSONRequest(r, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    email,
			"password": "Password123!",
		}, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for %s, got %d", email, rec.Code)
		}
	}
}

func TestProtectedRouteTokenValidation(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	// Missing token
	rec := performJSONRequest(r, http.MethodGet, "/api/v1/auth/me", nil, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Invalid token
	rec = performJSONRequest(r, http.MethodGet, "/api/v1/auth/me", nil, "not.a.valid.jwt")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", rec.Code)
	}

	// Expired token
	expiredToken, err := utils.GenerateToken(1, models.RoleStudent, testJWTSecret, -1*time.Minute)
	if err == nil {
		t.Fatalf("expected error or negative expiry handling; testing manual expired token")
	}
	_ = expiredToken
}

func TestProtectedRouteExpiredToken(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	// Generate token with 1 nanosecond expiry so it expires immediately
	token, err := utils.GenerateToken(1, models.RoleStudent, testJWTSecret, time.Nanosecond)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	time.Sleep(5 * time.Millisecond)

	rec := performJSONRequest(r, http.MethodGet, "/api/v1/auth/me", nil, token)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for expired token, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestProtectedRouteValidTokenMeAndLogout(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	token, err := utils.GenerateToken(1, models.RoleStudent, testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	rec := performJSONRequest(r, http.MethodGet, "/api/v1/auth/me", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /auth/me, got %d: %s", rec.Code, rec.Body.String())
	}

	recLogout := performJSONRequest(r, http.MethodPost, "/api/v1/auth/logout", nil, token)
	if recLogout.Code != http.StatusOK {
		t.Fatalf("expected 200 on /auth/logout, got %d", recLogout.Code)
	}
}

func TestRoleAuthorization(t *testing.T) {
	r, _ := setupAuthTestRouter(t)

	studentToken, err := utils.GenerateToken(1, models.RoleStudent, testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate student token: %v", err)
	}
	mentorToken, err := utils.GenerateToken(2, models.RoleMentor, testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate mentor token: %v", err)
	}
	adminToken, err := utils.GenerateToken(3, models.RoleAdmin, testJWTSecret, time.Hour)
	if err != nil {
		t.Fatalf("failed to generate admin token: %v", err)
	}

	// Student accessing admin-only endpoint -> 403
	rec := performJSONRequest(r, http.MethodGet, "/api/v1/test/admin-only", nil, studentToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for student on admin route, got %d", rec.Code)
	}

	// Mentor accessing student-only endpoint -> 403
	rec = performJSONRequest(r, http.MethodGet, "/api/v1/test/student-only", nil, mentorToken)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for mentor on student route, got %d", rec.Code)
	}

	// Admin accessing admin-only endpoint -> 200
	rec = performJSONRequest(r, http.MethodGet, "/api/v1/test/admin-only", nil, adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin on admin route, got %d", rec.Code)
	}
}
