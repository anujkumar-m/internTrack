package routes

import (
	"interntrack-backend/internal/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterAuthRoutes registers public and protected authentication routes under /api/v1/auth.
func RegisterAuthRoutes(v1 *gin.RouterGroup, authHandler *handlers.AuthHandler, authMiddleware gin.HandlerFunc) {
	auth := v1.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.GET("/me", authMiddleware, authHandler.Me)
		auth.POST("/logout", authMiddleware, authHandler.Logout)
	}
}
