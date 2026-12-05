package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterMentorMappingRoutes registers admin-only mentor assignment endpoints.
func RegisterMentorMappingRoutes(v1 *gin.RouterGroup, mappingHandler *handlers.MentorMappingHandler, authMiddleware gin.HandlerFunc) {
	adminMappings := v1.Group("/admin/mentor-mappings", authMiddleware, middleware.RoleMiddleware(models.RoleAdmin))
	{
		adminMappings.GET("", mappingHandler.List)
		adminMappings.GET("/unassigned-offered", mappingHandler.ListOfferedUnassigned)
		adminMappings.POST("", mappingHandler.Create)
		adminMappings.PUT("/:id", mappingHandler.Update)
		adminMappings.DELETE("/:id", mappingHandler.Delete)
	}
}
