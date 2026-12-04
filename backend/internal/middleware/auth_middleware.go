package middleware

import (
	"errors"
	"net/http"
	"strings"

	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey   = "auth_user_id"
	ContextUserRoleKey = "auth_user_role"
)

// AuthMiddleware validates the Bearer JWT and stores the caller's identity in Gin context.
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication token is required", "UNAUTHORIZED")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid authorization header format", "UNAUTHORIZED")
			c.Abort()
			return
		}

		claims, err := utils.ValidateToken(strings.TrimSpace(parts[1]), jwtSecret)
		if err != nil {
			msg := "Invalid authentication token"
			if errors.Is(err, utils.ErrExpiredToken) {
				msg = "Authentication token has expired"
			}
			utils.ErrorResponse(c, http.StatusUnauthorized, msg, "UNAUTHORIZED")
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextUserRoleKey, claims.Role)
		c.Next()
	}
}

// GetAuthenticatedUserID extracts the authenticated user's ID from Gin context.
func GetAuthenticatedUserID(c *gin.Context) (uint64, bool) {
	val, exists := c.Get(ContextUserIDKey)
	if !exists {
		return 0, false
	}
	id, ok := val.(uint64)
	return id, ok && id > 0
}

// GetAuthenticatedUserRole extracts the authenticated user's role from Gin context.
func GetAuthenticatedUserRole(c *gin.Context) (string, bool) {
	val, exists := c.Get(ContextUserRoleKey)
	if !exists {
		return "", false
	}
	role, ok := val.(string)
	return role, ok && role != ""
}
