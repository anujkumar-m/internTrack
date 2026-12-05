package handlers

import (
	"errors"
	"net/http"

	"interntrack-backend/internal/middleware"
	"interntrack-backend/internal/repositories"
	"interntrack-backend/internal/services"
	"interntrack-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// WeeklyLogHandler handles weekly progress log submission, listing, and resubmission.
type WeeklyLogHandler struct {
	logService services.WeeklyLogService
}

// NewWeeklyLogHandler creates a WeeklyLogHandler with the given WeeklyLogService.
func NewWeeklyLogHandler(logService services.WeeklyLogService) *WeeklyLogHandler {
	return &WeeklyLogHandler{logService: logService}
}

// Submit handles POST /api/v1/internships/:id/logs.
func (h *WeeklyLogHandler) Submit(c *gin.Context) {
	internshipID, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	studentID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.WeeklyLogInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid weekly log payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	log, err := h.logService.SubmitLog(internshipID, studentID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to submit logs for this internship", "FORBIDDEN")
		case errors.Is(err, repositories.ErrDuplicateWeeklyLog):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInternshipNotJoined),
			errors.Is(err, services.ErrInvalidWeekNumber),
			errors.Is(err, services.ErrWorkSummaryRequired),
			errors.Is(err, services.ErrWeekOutOfRange),
			errors.Is(err, services.ErrWeekNotStarted),
			errors.Is(err, services.ErrWeekDeadlinePassed),
			errors.Is(err, services.ErrWeekdayNotAllowed):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to submit weekly log", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Weekly log submitted successfully", log)
}

// ListByInternship handles GET /api/v1/internships/:id/logs.
func (h *WeeklyLogHandler) ListByInternship(c *gin.Context) {
	internshipID, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	callerID, okID := middleware.GetAuthenticatedUserID(c)
	callerRole, okRole := middleware.GetAuthenticatedUserRole(c)
	if !okID || !okRole {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	logs, err := h.logService.ListInternshipLogs(internshipID, callerID, callerRole)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to view weekly logs for this internship", "FORBIDDEN")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve weekly logs", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Weekly logs retrieved", logs)
}

// Resubmit handles PUT /api/v1/logs/:id for rejected weekly logs.
func (h *WeeklyLogHandler) Resubmit(c *gin.Context) {
	logID, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	studentID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.WeeklyLogResubmitInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid weekly log payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	log, err := h.logService.ResubmitLog(logID, studentID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrWeeklyLogNotFound),
			errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Weekly log not found", "NOT_FOUND")
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not authorized to resubmit this weekly log", "FORBIDDEN")
		case errors.Is(err, services.ErrLogNotResubmittable),
			errors.Is(err, services.ErrInternshipNotJoined),
			errors.Is(err, services.ErrWorkSummaryRequired):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to resubmit weekly log", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Weekly log resubmitted successfully", log)
}

// GrantExtension handles POST /api/v1/admin/log-extensions.
func (h *WeeklyLogHandler) GrantExtension(c *gin.Context) {
	adminID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.WeeklyLogExtensionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid extension payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	ext, err := h.logService.GrantExtension(adminID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrInternshipNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Internship not found", "NOT_FOUND")
		case errors.Is(err, services.ErrWeekOutOfRange),
			errors.Is(err, services.ErrInvalidDateFormat),
			errors.Is(err, services.ErrInvalidExtensionDate):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to grant weekly log extension", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Weekly log extension granted", ext)
}

// ListExtensions handles GET /api/v1/admin/log-extensions.
func (h *WeeklyLogHandler) ListExtensions(c *gin.Context) {
	items, err := h.logService.ListExtensions()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve weekly log extensions", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Weekly log extensions retrieved", items)
}
