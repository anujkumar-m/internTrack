package routes

import (
	"interntrack-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterAuthRoutes registers public and protected authentication routes under /api/v1/auth.
func RegisterAuthRoutes(v1 *gin.RouterGroup, authHandler *handlers.AuthHandler, authMiddleware gin.HandlerFunc) {
	auth := v1.Group("/auth")
	{
		auth.GET("/config", authHandler.AuthConfig)
		auth.POST("/login", authHandler.Login)
		auth.POST("/google", authHandler.GoogleLogin)
		auth.GET("/me", authMiddleware, authHandler.Me)
		auth.POST("/logout", authMiddleware, authHandler.Logout)
	}
}
