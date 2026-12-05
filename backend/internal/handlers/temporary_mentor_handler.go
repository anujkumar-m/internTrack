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

// TemporaryMentorHandler handles mentor-requested and admin-allocated temporary mentor endpoints.
type TemporaryMentorHandler struct {
	tempService services.TemporaryMentorService
}

// NewTemporaryMentorHandler creates a TemporaryMentorHandler.
func NewTemporaryMentorHandler(tempService services.TemporaryMentorService) *TemporaryMentorHandler {
	return &TemporaryMentorHandler{tempService: tempService}
}

// CreateMentorRequest handles POST /api/v1/mentor/temporary-requests.
func (h *TemporaryMentorHandler) CreateMentorRequest(c *gin.Context) {
	mentorID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.TempMentorRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	req, err := h.tempService.CreateMentorRequest(mentorID, input)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrForbiddenAccess):
			utils.ErrorResponse(c, http.StatusForbidden, "You are not assigned to this student", "FORBIDDEN")
		case errors.Is(err, services.ErrTempReasonRequired),
			errors.Is(err, services.ErrInvalidDateFormat),
			errors.Is(err, services.ErrInvalidDateRange):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to submit temporary mentor request", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Temporary mentor request submitted", req)
}

// ListMentorRequests handles GET /api/v1/mentor/temporary-requests.
func (h *TemporaryMentorHandler) ListMentorRequests(c *gin.Context) {
	mentorID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	items, err := h.tempService.ListMentorRequests(mentorID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve temporary mentor requests", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Temporary mentor requests retrieved", items)
}

// AdminList handles GET /api/v1/admin/temporary-mentor-requests.
func (h *TemporaryMentorHandler) AdminList(c *gin.Context) {
	items, err := h.tempService.AdminListRequests(c.Query("status"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve temporary mentor requests", "INTERNAL_ERROR")
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Temporary mentor requests retrieved", items)
}

// AdminDirectAssign handles POST /api/v1/admin/temporary-mentor-requests.
func (h *TemporaryMentorHandler) AdminDirectAssign(c *gin.Context) {
	adminID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.AdminDirectTempMentorInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid temporary mentor payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	req, err := h.tempService.AdminDirectAssign(adminID, input)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidStudentAccount),
			errors.Is(err, services.ErrInvalidMentorAccount),
			errors.Is(err, services.ErrTempReasonRequired),
			errors.Is(err, services.ErrInvalidDateFormat),
			errors.Is(err, services.ErrInvalidDateRange):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to assign temporary mentor", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Temporary mentor assigned successfully", req)
}

// AdminReview handles POST /api/v1/admin/temporary-mentor-requests/:id/review.
func (h *TemporaryMentorHandler) AdminReview(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	adminID, ok := middleware.GetAuthenticatedUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", "UNAUTHORIZED")
		return
	}

	var input services.TempMentorReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid review payload: "+err.Error(), "VALIDATION_ERROR")
		return
	}

	updated, err := h.tempService.AdminReviewRequest(id, adminID, input)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrTempRequestNotFound):
			utils.ErrorResponse(c, http.StatusNotFound, "Temporary mentor request not found", "NOT_FOUND")
		case errors.Is(err, services.ErrTempRequestAlreadyReviewed):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT")
		case errors.Is(err, services.ErrInvalidReviewAction),
			errors.Is(err, services.ErrRejectionRemarkRequired),
			errors.Is(err, services.ErrTempMentorRequired),
			errors.Is(err, services.ErrSameMentorNotAllowed),
			errors.Is(err, services.ErrInvalidMentorAccount):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), "BAD_REQUEST")
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to review temporary mentor request", "INTERNAL_ERROR")
		}
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Temporary mentor request reviewed", updated)
}

// AdminRevoke handles DELETE /api/v1/admin/temporary-mentor-requests/:id.
func (h *TemporaryMentorHandler) AdminRevoke(c *gin.Context) {
	id, ok := utils.ParsePositiveID(c, "id")
	if !ok {
		return
	}

	if err := h.tempService.AdminRevoke(id); err != nil {
		if errors.Is(err, repositories.ErrTempRequestNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Temporary mentor request not found", "NOT_FOUND")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to revoke temporary mentor assignment", "INTERNAL_ERROR")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Temporary mentor assignment revoked", nil)
}
