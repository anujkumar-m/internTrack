package handlers

import (
	"net/http"
	"strconv"

	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// AnalyticsHandler handles dashboard statistics and reporting endpoints.
type AnalyticsHandler struct {
	analyticsService services.AnalyticsService
}

// NewAnalyticsHandler creates an AnalyticsHandler with the given AnalyticsService.
func NewAnalyticsHandler(analyticsService services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: analyticsService}
}

// AdminDashboard handles GET /api/v1/admin/dashboard.
func (h *AnalyticsHandler) AdminDashboard(c *gin.Context) {
	stats, err := h.analyticsService.GetAdminDashboard()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve admin dashboard", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Admin dashboard retrieved", stats)
}

// StudentDashboard handles GET /api/v1/student/dashboard.
func (h *AnalyticsHandler) StudentDashboard(c *gin.Context) {
	studentID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	stats, err := h.analyticsService.GetStudentDashboard(studentID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve student dashboard", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Student dashboard retrieved", stats)
}

// MentorDashboard handles GET /api/v1/mentor/dashboard.
func (h *AnalyticsHandler) MentorDashboard(c *gin.Context) {
	mentorID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	stats, err := h.analyticsService.GetMentorDashboard(mentorID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve mentor dashboard", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Mentor dashboard retrieved", stats)
}

// AdminReports handles GET /api/v1/admin/reports.
func (h *AnalyticsHandler) AdminReports(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	reports, err := h.analyticsService.GetAdminReports(page, pageSize)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve admin reports", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Admin reports retrieved", reports)
}

// ExportReportsCSV handles GET /api/v1/admin/reports/export.
func (h *AnalyticsHandler) ExportReportsCSV(c *gin.Context) {
	data, err := h.analyticsService.ExportInternshipsCSV()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to export CSV report", "INTERNAL_ERROR")
		return
	}

	c.Header("Content-Disposition", "attachment; filename=interntrack-internships-report.csv")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}
