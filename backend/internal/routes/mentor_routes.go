package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterMentorRoutes registers mentor monitoring and weekly log review endpoints.
func RegisterMentorRoutes(v1 *gin.RouterGroup, mentorHandler *handlers.MentorHandler, authMiddleware gin.HandlerFunc) {
	mentor := v1.Group("/mentor", authMiddleware, middleware.RoleMiddleware(models.RoleMentor))
	{
		mentor.GET("/students", mentorHandler.ListAssignedStudents)
		mentor.GET("/students/:studentId/internships", mentorHandler.GetStudentInternships)
	}

	internships := v1.Group("/internships", authMiddleware)
	{
		internships.GET("/mentor/pending-logs", middleware.RoleMiddleware(models.RoleMentor), mentorHandler.ListPendingLogs)
		internships.POST("/logs/:logId/review", middleware.RoleMiddleware(models.RoleMentor, models.RoleAdmin), mentorHandler.ReviewLog)
	}
}
