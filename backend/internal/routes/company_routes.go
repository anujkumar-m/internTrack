package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterCompanyRoutes registers public-to-authenticated and admin company endpoints.
func RegisterCompanyRoutes(v1 *gin.RouterGroup, companyHandler *handlers.CompanyHandler, authMiddleware gin.HandlerFunc) {
	companies := v1.Group("/companies", authMiddleware)
	{
		companies.GET("/active", companyHandler.ListActive)
	}

	adminCompanies := v1.Group("/admin/companies", authMiddleware, middleware.RoleMiddleware(models.RoleAdmin))
	{
		adminCompanies.GET("", companyHandler.AdminList)
		adminCompanies.GET("/:id", companyHandler.AdminGet)
		adminCompanies.POST("", companyHandler.AdminCreate)
		adminCompanies.PUT("/:id", companyHandler.AdminUpdate)
		adminCompanies.PATCH("/:id/status", companyHandler.AdminToggleStatus)
	}
}
