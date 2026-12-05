package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterTemporaryMentorRoutes registers mentor and admin temporary mentor endpoints.
func RegisterTemporaryMentorRoutes(v1 *gin.RouterGroup, handler *handlers.TemporaryMentorHandler, authMiddleware gin.HandlerFunc) {
	mentor := v1.Group("/mentor/temporary-requests", authMiddleware, middleware.RoleMiddleware(models.RoleMentor))
	{
		mentor.POST("", handler.CreateMentorRequest)
		mentor.GET("", handler.ListMentorRequests)
	}

	admin := v1.Group("/admin/temporary-mentor-requests", authMiddleware, middleware.RoleMiddleware(models.RoleAdmin))
	{
		admin.GET("", handler.AdminList)
		admin.POST("", handler.AdminDirectAssign)
		admin.POST("/:id/review", handler.AdminReview)
		admin.DELETE("/:id", handler.AdminRevoke)
	}
}
