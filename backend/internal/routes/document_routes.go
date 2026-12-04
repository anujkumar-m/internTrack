package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterDocumentRoutes registers private internship document upload and download endpoints.
func RegisterDocumentRoutes(v1 *gin.RouterGroup, docHandler *handlers.DocumentHandler, authMiddleware gin.HandlerFunc) {
	internships := v1.Group("/internships", authMiddleware)
	{
		internships.POST("/:id/offer-document", middleware.RoleMiddleware(models.RoleStudent), docHandler.UploadOffer)
		internships.POST("/:id/completion-document", middleware.RoleMiddleware(models.RoleStudent), docHandler.UploadCompletion)
		internships.GET("/:id/documents", middleware.RoleMiddleware(models.RoleStudent, models.RoleMentor, models.RoleAdmin), docHandler.List)
		internships.GET("/:id/documents/:documentId", middleware.RoleMiddleware(models.RoleStudent, models.RoleMentor, models.RoleAdmin), docHandler.Download)
	}
}
