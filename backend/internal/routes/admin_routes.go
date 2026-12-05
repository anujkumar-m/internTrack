package routes

import (
	"interntrack-backend/internal/handlers"
	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/models"

	"github.com/gin-gonic/gin"
)

// RegisterAdminAndDashboardRoutes registers admin user management, reports, and role dashboards.
func RegisterAdminAndDashboardRoutes(
	v1 *gin.RouterGroup,
	adminUserHandler *handlers.AdminUserHandler,
	analyticsHandler *handlers.AnalyticsHandler,
	logHandler *handlers.WeeklyLogHandler,
	internshipHandler *handlers.InternshipHandler,
	authMiddleware gin.HandlerFunc,
) {
	admin := v1.Group("/admin", authMiddleware, middleware.RoleMiddleware(models.RoleAdmin))
	{
		admin.GET("/users", adminUserHandler.List)
		admin.GET("/users/:id", adminUserHandler.Get)
		admin.POST("/users", adminUserHandler.Create)
		admin.PUT("/users/:id", adminUserHandler.Update)
		admin.PATCH("/users/:id/status", adminUserHandler.ToggleStatus)

		admin.POST("/internships/:id/offer-review", internshipHandler.AdminReviewOffer)

		admin.GET("/log-extensions", logHandler.ListExtensions)
		admin.POST("/log-extensions", logHandler.GrantExtension)

		admin.GET("/dashboard", analyticsHandler.AdminDashboard)
		admin.GET("/reports", analyticsHandler.AdminReports)
		admin.GET("/reports/export", analyticsHandler.ExportReportsCSV)
	}

	v1.GET("/student/dashboard", authMiddleware, middleware.RoleMiddleware(models.RoleStudent), analyticsHandler.StudentDashboard)
	v1.GET("/mentor/dashboard", authMiddleware, middleware.RoleMiddleware(models.RoleMentor), analyticsHandler.MentorDashboard)
}
