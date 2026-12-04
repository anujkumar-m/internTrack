package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// MentorHandler handles mentor monitoring and weekly log review endpoints.
type MentorHandler struct {
	mentorService services.MentorService
}

// NewMentorHandler creates a MentorHandler with the given MentorService.
func NewMentorHandler(mentorService services.MentorService) *MentorHandler {
	return &MentorHandler{mentorService: mentorService}
}

// ListAssignedStudents handles GET /api/v1/mentor/students.
func (h *MentorHandler) ListAssignedStudents(c *gin.Context) {
	mentorID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	students, total, err := h.mentorService.ListAssignedStudents(mentorID, c.Query("search"), page, pageSize)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve assigned students", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Assigned students retrieved", gin.H{
		"items":     students,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetStudentInternships handles GET /api/v1/mentor/students/:studentId/internships.
func (h *MentorHandler) GetStudentInternships(c *gin.Context) {
	studentID, ok := utils.ParsePositiveID(c, "studentId")
	if !ok {
		return
	}

	mentorID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	items, total, err := h.mentorService.GetAssignedStudentInternships(mentorID, studentID, repositories.InternshipFilter{
		Search:          c.Query("search"),
		LifecycleStatus: c.Query("status"),
		SortBy:          c.DefaultQuery("sort_by", "updated_at"),
		SortOrder:       c.DefaultQuery("sort_order", "desc"),
		Page:            page,
		PageSize:        pageSize,
	})
	if err != nil {
		if errors.Is(err, services.ErrForbiddenAccess) {
			utils.ErrorResponse(c, http.StatusForbidden, "You are not assigned to this student", "FORBIDDEN")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve student internships", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Student internships retrieved", gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ListPendingLogs handles GET /api/v1/internships/mentor/pending-logs.
func (h *MentorHandler) ListPendingLogs(c *gin.Context) {
	mentorID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	logs, err := h.mentorService.ListPendingLogs(mentorID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve pending weekly logs", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Pending weekly logs retrieved", logs)
}

// ReviewLog handles POST /api/v1/internships/logs/:logId/review.
func (h *MentorHandler) ReviewLog(c *gin.Context) {
	logID, ok := utils.ParsePositiveID(c, "logId")
	if !ok {
		return
	}

	callerID, okID := middleware.GetAuthenticatedUserID(c)
	callerRole, okRole := middleware.GetAuthenticatedUserRole(c)
	if !okID || !okRole {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.ReviewLogInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid review payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	updated, err := h.mentorService.ReviewWeeklyLog(logID, callerID, callerRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrWeeklyLogNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Weekly log not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to review this weekly log", "FORBIDDEN")
		case errors.Is(err, repositories.ErrLogAlreadyReviewed):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInvalidReviewAction),
			errors.Is(err, services.ErrRejectionRemarkRequired):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to review weekly log", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Weekly log reviewed successfully", updated)
}
