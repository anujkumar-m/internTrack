package routes

import (
	"interntrack-backend/config"
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter configures the Gin engine, middleware, health endpoint, and /api/v1 routes.
func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	if cfg != nil && cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	healthHandler := handlers.NewHealthHandler(db)
	router.GET("/health", healthHandler.Check)

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)

		if db != nil && cfg != nil {
			userRepo := repositories.NewUserRepository(db)
			authService := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry)
			authHandler := handlers.NewAuthHandler(authService)
			authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)

			RegisterAuthRoutes(v1, authHandler, authMiddleware)
		}
	}

	return router
}
