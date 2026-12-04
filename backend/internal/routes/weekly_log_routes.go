package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterWeeklyLogRoutes registers student/mentor/admin weekly log endpoints.
func RegisterWeeklyLogRoutes(v1 *gin.RouterGroup, logHandler *handlers.WeeklyLogHandler, authMiddleware gin.HandlerFunc) {
	internships := v1.Group("/internships", authMiddleware)
	{
		internships.POST("/:id/logs", middleware.RoleMiddleware(models.RoleStudent), logHandler.Submit)
		internships.GET("/:id/logs", middleware.RoleMiddleware(models.RoleStudent, models.RoleMentor, models.RoleAdmin), logHandler.ListByInternship)
	}

	logs := v1.Group("/logs", authMiddleware)
	{
		logs.PUT("/:id", middleware.RoleMiddleware(models.RoleStudent), logHandler.Resubmit)
	}
}
