package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterInternshipRoutes registers student, mentor, and admin internship endpoints.
func RegisterInternshipRoutes(v1 *gin.RouterGroup, internshipHandler *handlers.InternshipHandler, authMiddleware gin.HandlerFunc) {
	internships := v1.Group("/internships", authMiddleware)
	{
		internships.GET("", middleware.RoleMiddleware(models.RoleAdmin), internshipHandler.ListAll)
		internships.POST("", middleware.RoleMiddleware(models.RoleStudent), internshipHandler.Create)
		internships.GET("/mine", middleware.RoleMiddleware(models.RoleStudent), internshipHandler.ListMine)
		internships.GET("/:id", middleware.RoleMiddleware(models.RoleStudent, models.RoleMentor, models.RoleAdmin), internshipHandler.GetByID)
		internships.PUT("/:id", middleware.RoleMiddleware(models.RoleStudent), internshipHandler.Update)
		internships.POST("/:id/transition", middleware.RoleMiddleware(models.RoleStudent, models.RoleMentor, models.RoleAdmin), internshipHandler.Transition)
		internships.DELETE("/:id", middleware.RoleMiddleware(models.RoleStudent, models.RoleAdmin), internshipHandler.Delete)
	}
}
