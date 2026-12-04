package handlers

import (
	"errors"
	"net/http"

	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// LoginRequest represents the expected JSON payload for POST /api/v1/auth/login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthHandler handles authentication HTTP endpoints.
type AuthHandler struct {
	authService services.AuthService
}

// NewAuthHandler creates an AuthHandler with the given AuthService.
func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Login authenticates a user and returns a signed JWT and safe user summary.
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Valid email and password are required", "VALIDATION_ERROR")
		return
	}

	result, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid email or password", "UNAUTHORIZED")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to process login", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", result)
}

// Me returns the currently authenticated user's profile derived from the JWT context.
func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	user, err := h.authService.GetCurrentUser(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) || errors.Is(err, services.ErrAccountInactive) {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Authenticated user is unavailable or inactive", "UNAUTHORIZED")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve user profile", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Authenticated user retrieved", user)
}

// Logout acknowledges client logout under a stateless JWT strategy.
// Tokens remain valid until expiry unless removed from client storage.
func (h *AuthHandler) Logout(c *gin.Context) {
	utils.SuccessResponse(c, http.StatusOK, "Logout successful. Remove the token from client storage.", nil)
}
