package routes

import (
	"net/http"

	"interntrack-backend/config"
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRouter configures the Gin engine, middleware, health endpoint, and /api/v1 routes.
func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	if cfg != nil && cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	corsOrigin := "http://localhost:3000"
	if cfg != nil && cfg.CORSOrigin != "" {
		corsOrigin = cfg.CORSOrigin
	}
	router.Use(gin.Logger(), gin.Recovery(), middleware.SecurityAndCORSMiddleware(corsOrigin))

	healthHandler := handlers.NewHealthHandler(db)
	router.GET("/", func(c *gin.Context) {
		utils.SuccessResponse(c, http.StatusOK, "InternTrack API is running", gin.H{
			"health": "/health",
			"api":    "/api/v1",
		})
	})
	router.GET("/health", healthHandler.Check)

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", healthHandler.Check)

		if db != nil && cfg != nil {
			userRepo := repositories.NewUserRepository(db)
			companyRepo := repositories.NewCompanyRepository(db)
			internshipRepo := repositories.NewInternshipRepository(db)
			mappingRepo := repositories.NewMentorMappingRepository(db)
			docRepo := repositories.NewDocumentRepository(db)
			logRepo := repositories.NewWeeklyLogRepository(db)
			extRepo := repositories.NewWeeklyLogExtensionRepository(db)
			tempRepo := repositories.NewTemporaryMentorRepository(db)
			analyticsRepo := repositories.NewAnalyticsRepository(db)

			storage := utils.NewSupabaseStorage(cfg.SupabaseURL, cfg.SupabaseServiceRoleKey, cfg.SupabaseStorageBucket, cfg.MaxUploadSize)

			authService := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiry, cfg.GoogleClientID)
			companyService := services.NewCompanyService(companyRepo)
			internshipService := services.NewInternshipService(internshipRepo, companyRepo, mappingRepo)
			lifecycleService := services.NewLifecycleService(internshipRepo, logRepo, docRepo, mappingRepo, storage)
			docService := services.NewDocumentService(docRepo, internshipRepo, mappingRepo, storage)
			logService := services.NewWeeklyLogService(logRepo, internshipRepo, mappingRepo, extRepo)
			mappingService := services.NewMentorMappingService(mappingRepo, userRepo, internshipRepo)
			mentorService := services.NewMentorService(mappingRepo, internshipRepo, logRepo)
			tempService := services.NewTemporaryMentorService(tempRepo, mappingRepo, userRepo)
			adminUserService := services.NewAdminUserService(userRepo)
			analyticsService := services.NewAnalyticsService(analyticsRepo, internshipRepo)

			authHandler := handlers.NewAuthHandler(authService)
			companyHandler := handlers.NewCompanyHandler(companyService)
			internshipHandler := handlers.NewInternshipHandler(internshipService, lifecycleService)
			docHandler := handlers.NewDocumentHandler(docService)
			logHandler := handlers.NewWeeklyLogHandler(logService)
			mappingHandler := handlers.NewMentorMappingHandler(mappingService)
			mentorHandler := handlers.NewMentorHandler(mentorService)
			tempHandler := handlers.NewTemporaryMentorHandler(tempService)
			adminUserHandler := handlers.NewAdminUserHandler(adminUserService)
			analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)

			authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)

			RegisterAuthRoutes(v1, authHandler, authMiddleware)
			RegisterCompanyRoutes(v1, companyHandler, authMiddleware)
			RegisterInternshipRoutes(v1, internshipHandler, authMiddleware)
			RegisterDocumentRoutes(v1, docHandler, authMiddleware)
			RegisterWeeklyLogRoutes(v1, logHandler, authMiddleware)
			RegisterMentorMappingRoutes(v1, mappingHandler, authMiddleware)
			RegisterMentorRoutes(v1, mentorHandler, authMiddleware)
			RegisterTemporaryMentorRoutes(v1, tempHandler, authMiddleware)
			RegisterAdminAndDashboardRoutes(v1, adminUserHandler, analyticsHandler, logHandler, internshipHandler, authMiddleware)
		}
	}

	return router
}
